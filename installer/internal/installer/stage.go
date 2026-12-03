package installer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"syscall"
)

const (
	FileTypes    = "files,symlinks"
	ProfileTypes = FileTypes + ",dirs"
	SystemUnits  = "/usr/lib/systemd/user"
	ShellUnit    = "minimal-desktop-quickshell.service"
	TrayUnit     = "nndsk-tray.service" // iconos de X11 (Wine) en la barra
	Wants        = ".config/systemd/user/graphical-session.target.wants"
)

// Unidades de paquetes que habilita la sesión y unidades propias del perfil,
// que chezmoi instala en ~/.config/systemd/user.
var (
	SessionUnits = []string{"hyprpolkitagent.service", "hyprpaper.service", "hypridle.service"}
	ProfileUnits = []string{ShellUnit, "nndsk-clipboard.service", TrayUnit}
)

// Installer reúne dónde está el perfil, a dónde se aplica y dónde se escribe.
type Installer struct {
	Repo        string    // raíz del repositorio (contiene chezmoi/ y packages/)
	Home        string    // directorio personal, resuelto
	Destination string    // destino, resuelto
	StateDir    string    // respaldos y bloqueos
	Command     string    // cómo se invoca, para los mensajes de vuelta atrás
	Progress    *Progress // progreso de los pasos largos, para la interfaz (puede ser nil)
	Out, Err    io.Writer // salida normal y de errores

	transaction transaction // la escritura en curso
}

func (in *Installer) live() bool { return in.Destination == in.Home }

func (in *Installer) Chezmoi(destination string, args ...string) ([]byte, error) {
	command := exec.Command("chezmoi", append([]string{"--source", filepath.Join(in.Repo, "chezmoi"),
		"--destination", destination, "--no-pager", "--color=false"}, args...)...)
	var stdout bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = in.Err
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("chezmoi %s: %w", strings.Join(args, " "), err)
	}
	return stdout.Bytes(), nil
}

func (in *Installer) managed(types string) ([]string, error) {
	output, err := in.Chezmoi(in.Destination, "managed", "--include="+types, "--path-style=relative", "-0")
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, name := range bytes.Split(output, []byte{0}) {
		if len(name) == 0 {
			continue
		}
		if err := ValidateRelative(string(name)); err != nil {
			return nil, err
		}
		paths = append(paths, string(name))
	}
	return paths, nil
}

// TextChange y LinkChange son ediciones planificadas fuera de chezmoi.
type TextChange struct {
	Path    string
	Current *string
	Desired string
	Remove  bool // retirar el archivo (obsoleto); el respaldo lo conserva
}

type LinkChange struct {
	Path    string
	Current *string
	Target  string
}

// Stage son los cambios de una etapa: "profile" (archivos de chezmoi,
// ediciones y dconf) o "session" (enlaces de unidades).
type Stage struct {
	Name        string
	Diff        []byte
	Texts       []TextChange
	Links       []LinkChange
	Preferences []SettingChange
	settings    *Settings
}

func (in *Installer) SessionLinks() []LinkChange {
	var links []LinkChange
	for _, unit := range SessionUnits {
		links = append(links, LinkChange{Path: Wants + "/" + unit, Target: SystemUnits + "/" + unit})
	}
	for _, unit := range ProfileUnits {
		links = append(links, LinkChange{Path: Wants + "/" + unit,
			Target: filepath.Join(in.Destination, ".config/systemd/user", unit)})
	}
	return links
}

func (in *Installer) PlanStage(name string) (*Stage, error) {
	stage := &Stage{Name: name, settings: NewSettings(in.Destination, in.Home)}
	if name == "session" {
		for _, link := range in.SessionLinks() {
			path := filepath.Join(in.Destination, link.Path)
			info, err := os.Lstat(path)
			var current *string
			switch {
			case errors.Is(err, fs.ErrNotExist):
			case err != nil:
				return nil, err
			case info.Mode()&fs.ModeSymlink == 0:
				return nil, fmt.Errorf("El perfil esperaba un enlace de unidad: %s", path)
			default:
				target, err := os.Readlink(path)
				if err != nil {
					return nil, err
				}
				current = &target
			}
			if current == nil || *current != link.Target {
				stage.Links = append(stage.Links, LinkChange{Path: link.Path, Current: current, Target: link.Target})
			}
		}
		return stage, nil
	}

	diff, err := in.Chezmoi(in.Destination, "diff", "--include="+ProfileTypes)
	if err != nil {
		return nil, err
	}
	stage.Diff = diff
	var monitors []Monitor
	if in.live() {
		monitors = DetectedMonitors()
	}
	for _, integration := range ProfileIntegrations(monitors, in.Destination) {
		current, err := ReadUserText(filepath.Join(in.Destination, integration.Path))
		if err != nil {
			return nil, err
		}
		desired := integration.Integrate(current)
		if current == nil || *current != desired {
			stage.Texts = append(stage.Texts, TextChange{Path: integration.Path, Current: current, Desired: desired})
		}
	}
	// Restos de la plantilla de CachyOS y de Noctalia que el perfil ya no carga.
	for _, path := range ObsoleteFiles {
		current, err := ReadUserText(filepath.Join(in.Destination, path))
		if err != nil {
			return nil, err
		}
		if current != nil {
			stage.Texts = append(stage.Texts, TextChange{Path: path, Current: current, Remove: true})
		}
	}
	if stage.Preferences, err = stage.settings.Plan(); err != nil {
		return nil, err
	}
	return stage, nil
}

func (s *Stage) Empty() bool {
	return len(s.Diff) == 0 && len(s.Texts) == 0 && len(s.Links) == 0 && len(s.Preferences) == 0
}

// Show escribe el plan como texto: diff de chezmoi, ediciones, enlaces y dconf.
func (s *Stage) Show(out io.Writer) {
	out.Write(s.Diff)
	for _, change := range s.Texts {
		if change.Remove {
			fmt.Fprintf(out, "retirar %s (ya no se usa; queda en el respaldo)\n", change.Path)
			continue
		}
		from := "/dev/null"
		if change.Current != nil {
			from = "a/" + change.Path
		}
		fmt.Fprint(out, UnifiedDiff(text(change.Current), change.Desired, from, "b/"+change.Path))
	}
	for _, link := range s.Links {
		current := "(no existe)"
		if link.Current != nil {
			current = *link.Current
		}
		fmt.Fprintf(out, "enlace %s: %s -> %s\n", link.Path, current, link.Target)
	}
	for _, change := range s.Preferences {
		before := "(sin definir)"
		if change.Before != nil {
			before = *change.Before
		}
		fmt.Fprintf(out, "dconf %s: %s -> %s\n", change.Key, before, *change.After)
	}
}

// Manifest es el manifest.json de un respaldo. Su formato es estable entre versiones
// (incluidos los respaldos del primer instalador, en Python): todos se pueden restaurar.
type Manifest struct {
	Stage       string                   `json:"stage"`
	Destination string                   `json:"destination"`
	Original    map[string]*Snapshot     `json:"original"`
	CreatedDirs []string                 `json:"created_dirs"`
	Settings    map[string]SettingChange `json:"settings"`
	Applied     *map[string]*Snapshot    `json:"applied,omitempty"`
	RolledBack  bool                     `json:"rolled_back,omitempty"` // falló y se deshizo
}

func (m *Manifest) write(path string) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return WriteText(path, string(data)+"\n")
}

func ReadManifestFile(backup string) (*Manifest, error) {
	data, err := os.ReadFile(filepath.Join(backup, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	if manifest.Stage == "" {
		manifest.Stage = "profile"
	}
	for key, change := range manifest.Settings {
		change.Key = key
		manifest.Settings[key] = change
	}
	return &manifest, nil
}

func (m *Manifest) settingChanges() []SettingChange {
	keys := make([]string, 0, len(m.Settings))
	for key := range m.Settings {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	changes := make([]SettingChange, 0, len(keys))
	for _, key := range keys {
		changes = append(changes, m.Settings[key])
	}
	return changes
}

func (in *Installer) restoreFiles(backup string, original map[string]*Snapshot, createdDirs []string) error {
	files := filepath.Join(backup, "files")
	names := make([]string, 0, len(original))
	for name := range original {
		names = append(names, name)
	}
	sort.Strings(names)
	if err := VerifyParents(files, names); err != nil {
		return err
	}
	for _, name := range names {
		expected := original[name]
		if expected == nil {
			continue
		}
		saved, err := TakeSnapshot(filepath.Join(files, name))
		if err != nil || !saved.Equal(expected) {
			return fmt.Errorf("El respaldo está incompleto o cambió: %s", name)
		}
	}
	for _, name := range names {
		target := filepath.Join(in.Destination, name)
		previous := original[name]
		if previous == nil {
			if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			continue
		}
		current, err := TakeSnapshot(target)
		if err != nil {
			return err
		}
		if !current.Equal(previous) {
			if err := CopyEntry(filepath.Join(files, name), target); err != nil {
				return err
			}
		}
	}
	for _, name := range createdDirs {
		path := filepath.Join(in.Destination, name)
		if entries, err := os.ReadDir(path); err == nil && len(entries) == 0 {
			os.Remove(path)
		}
	}
	return nil
}

func (in *Installer) missingDirs(paths []string) []string {
	seen := map[string]bool{}
	var missing []string
	for _, path := range paths {
		for parent := filepath.Dir(path); parent != "." && parent != "/"; parent = filepath.Dir(parent) {
			if seen[parent] {
				continue
			}
			seen[parent] = true
			if _, err := os.Lstat(filepath.Join(in.Destination, parent)); errors.Is(err, fs.ErrNotExist) {
				missing = append(missing, parent)
			}
		}
	}
	return missing
}

// VerifyHyprland: antes de tocar nada, Hyprland revisa la configuración
// completa ya renderizada en una carpeta temporal.
func (in *Installer) VerifyHyprland(stage *Stage) error {
	hyprland, err := exec.LookPath("Hyprland")
	if err != nil {
		return nil
	}
	changes := bytes.Contains(stage.Diff, []byte(".config/hypr/"))
	for _, change := range stage.Texts {
		changes = changes || strings.HasPrefix(change.Path, ".config/hypr/")
	}
	if !changes {
		return nil
	}
	render, err := os.MkdirTemp("", "nndsk-verify-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(render)
	if _, err := in.Chezmoi(render, "apply", "--include="+ProfileTypes, "--force", "--no-tty"); err != nil {
		return err
	}
	for _, change := range stage.Texts {
		if strings.HasPrefix(change.Path, ".config/hypr/") && !change.Remove {
			if err := WriteText(filepath.Join(render, change.Path), change.Desired); err != nil {
				return err
			}
		}
	}
	// Los archivos del usuario también se cargan: un error suyo debe verse aquí.
	for _, name := range []string{"local.lua", "user.lua"} {
		own := filepath.Join(in.Destination, ".config/hypr/config", name)
		target := filepath.Join(render, ".config/hypr/config", name)
		if _, err := os.Stat(target); errors.Is(err, fs.ErrNotExist) {
			if info, err := os.Stat(own); err == nil && info.Mode().IsRegular() {
				if err := CopyEntry(own, target); err != nil {
					return err
				}
			}
		}
	}
	output, err := exec.Command(hyprland, "--verify-config", "--config",
		filepath.Join(render, ".config/hypr/hyprland.lua")).CombinedOutput()
	if err != nil || !bytes.Contains(output, []byte("config ok")) {
		tail := string(output)
		if len(tail) > 2000 {
			tail = tail[len(tail)-2000:]
		}
		return fmt.Errorf("Hyprland rechazó la configuración del perfil; no se aplicó nada:\n%s", tail)
	}
	return nil
}

// touched son los archivos y carpetas que escribe la etapa. Se niega si chezmoi y
// nndsk gestionan el mismo archivo o si una carpeta de la ruta es un enlace.
func (in *Installer) touched(stage *Stage) (paths, directories []string, err error) {
	if len(stage.Diff) > 0 {
		if paths, err = in.managed(FileTypes); err != nil {
			return nil, nil, err
		}
		if directories, err = in.managed("dirs"); err != nil {
			return nil, nil, err
		}
	}
	managed := map[string]bool{}
	for _, path := range paths {
		managed[path] = true
	}
	var own, overlap []string
	for _, change := range stage.Texts {
		own = append(own, change.Path)
	}
	for _, link := range stage.Links {
		own = append(own, link.Path)
	}
	for _, path := range own {
		if managed[path] {
			overlap = append(overlap, path)
		}
	}
	if len(overlap) > 0 {
		sort.Strings(overlap)
		return nil, nil, fmt.Errorf("Chezmoi y nndsk no pueden gestionar el mismo archivo: %s", strings.Join(overlap, ", "))
	}
	paths = append(paths, own...)
	return paths, directories, VerifyParents(in.Destination, slices.Concat(paths, directories))
}

// snapshots es el estado actual de cada archivo del destino.
func (in *Installer) snapshots(paths []string) (map[string]*Snapshot, error) {
	found := map[string]*Snapshot{}
	for _, path := range paths {
		snapshot, err := TakeSnapshot(filepath.Join(in.Destination, path))
		if err != nil {
			return nil, err
		}
		found[path] = snapshot
	}
	return found, nil
}

// newDirectories son las carpetas que creará la etapa, las más profundas
// primero, para poder borrarlas vacías al restaurar.
func (in *Installer) newDirectories(paths, directories []string) []string {
	missing := append([]string{}, in.missingDirs(paths)...)
	for _, directory := range directories {
		if _, err := os.Lstat(filepath.Join(in.Destination, directory)); errors.Is(err, fs.ErrNotExist) {
			missing = append(missing, directory)
		}
	}
	slices.Sort(missing)
	missing = slices.Compact(missing)
	slices.SortStableFunc(missing, func(a, b string) int {
		return strings.Count(b, "/") - strings.Count(a, "/")
	})
	return missing
}

// backUp copia lo que la etapa va a cambiar y escribe el manifiesto sin confirmar.
func (in *Installer) backUp(stage *Stage, paths, directories []string) (string, *Manifest, error) {
	original, err := in.snapshots(paths)
	if err != nil {
		return "", nil, err
	}
	manifest := &Manifest{Stage: stage.Name, Destination: in.Destination, Original: original,
		CreatedDirs: in.newDirectories(paths, directories), Settings: map[string]SettingChange{}}
	for _, change := range stage.Preferences {
		manifest.Settings[change.Key] = change
	}
	backup, err := os.MkdirTemp(in.StateDir, "respaldo-"+stage.Name+"-")
	if err != nil {
		return "", nil, err
	}
	for path, previous := range original {
		if previous != nil {
			if err := CopyEntry(filepath.Join(in.Destination, path), filepath.Join(backup, "files", path)); err != nil {
				return "", nil, err
			}
		}
	}
	return backup, manifest, manifest.write(filepath.Join(backup, "manifest.json"))
}

// writeStage escribe la etapa en el destino. Se detiene entre escrituras si se
// pidió cortar; deshacer lo escrito es cosa de ApplyStage.
func (in *Installer) writeStage(ctx context.Context, stage *Stage) error {
	// Primero los archivos que cargan las entradas editadas, después las entradas.
	if len(stage.Diff) > 0 {
		if _, err := in.Chezmoi(in.Destination, "apply", "--include="+ProfileTypes, "--force", "--no-tty"); err != nil {
			return err
		}
	}
	for _, link := range stage.Links {
		if ctx.Err() != nil {
			return ErrInterrupted
		}
		if err := WriteLink(filepath.Join(in.Destination, link.Path), link.Target); err != nil {
			return err
		}
	}
	for _, change := range stage.Texts {
		if ctx.Err() != nil {
			return ErrInterrupted
		}
		path := filepath.Join(in.Destination, change.Path)
		if change.Remove {
			if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			continue
		}
		if err := WriteText(path, change.Desired); err != nil {
			return err
		}
	}
	for _, change := range stage.Preferences {
		if ctx.Err() != nil {
			return ErrInterrupted
		}
		if err := stage.settings.Write(change.Key, change.After); err != nil {
			return err
		}
	}
	return nil
}

// ApplyStage aplica una etapa con respaldo; ante cualquier fallo, restaura.
// Devuelve la ruta del respaldo ("" si no había nada que aplicar).
func (in *Installer) ApplyStage(stage *Stage) (_ string, failure error) {
	if stage.Empty() {
		fmt.Fprintln(in.Out, "El destino ya coincide con esta etapa del perfil.")
		return "", nil
	}
	stage.Show(in.Out)
	if stage.Name == "profile" {
		if err := in.VerifyHyprland(stage); err != nil {
			return "", err
		}
	}

	paths, directories, err := in.touched(stage)
	if err != nil {
		return "", err
	}
	backup, manifest, err := in.backUp(stage, paths, directories)
	if err != nil {
		return "", err
	}
	fmt.Fprintf(in.Out, "Respaldo: %s\n", backup)

	ctx, end, err := in.transaction.begin()
	if err != nil {
		return "", err
	}
	defer func() { end(failure) }()
	held := in.holdQuickshell(paths)
	apply := func() error {
		if err := in.writeStage(ctx, stage); err != nil {
			return err
		}
		applied, err := in.snapshots(paths)
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ErrInterrupted
		}
		// Desde aquí la etapa está confirmada: un corte ya no la deshace.
		manifest.Applied = &applied
		if err := manifest.write(filepath.Join(backup, "manifest.json")); err != nil {
			return err
		}
		if err := in.reloadUserUnits(stage.Name); err != nil {
			return err
		}
		in.reloadQuickshell(manifest.Original, applied, held)
		in.reloadHyprland(manifest.Original, applied)
		return nil
	}
	if err := apply(); err != nil {
		undone := in.rollback(backup, manifest, stage.settings, stage.Preferences)
		if held {
			in.shellIPC("reload")
		}
		return "", errors.Join(err, undone)
	}
	if stage.Name == "profile" {
		fmt.Fprintln(in.Out, "Archivos y preferencias del perfil aplicados.")
	} else {
		fmt.Fprintln(in.Out, "Sesión del perfil activada. Toma efecto al iniciar la próxima sesión.")
		fmt.Fprintf(in.Out, "Para volver atrás: %s --restore %s\n", in.Command, backup)
	}
	return backup, nil
}

// Restore recupera el estado de un respaldo; se niega si hubo cambios después.
// Si la aplicación se cortó de golpe no hay con qué comparar los archivos: se
// restauran igual y lo que reemplaza queda en el respaldo.
func (in *Installer) Restore(backup string, manifest *Manifest) (failure error) {
	original := manifest.Original
	// Si este respaldo es de antes de que existieran las unidades del perfil,
	// restaurarlo las borraría y dejaría rotos los enlaces de la sesión activa.
	if manifest.Stage == "profile" {
		for _, unit := range ProfileUnits {
			snapshot, known := original[".config/systemd/user/"+unit]
			if info, err := os.Lstat(filepath.Join(in.Destination, Wants, unit)); err == nil &&
				info.Mode()&fs.ModeSymlink != 0 && known && snapshot == nil {
				return errors.New("La sesión del perfil está activa: restaura primero el respaldo de --activate.")
			}
		}
	}
	if manifest.RolledBack {
		return errors.New("Esa aplicación falló y ya se deshizo: no hay nada que restaurar.")
	}
	interrupted := manifest.Interrupted()
	var applied map[string]*Snapshot
	if !interrupted {
		applied = *manifest.Applied
	}
	names := make([]string, 0, len(original))
	for name := range original {
		if _, ok := applied[name]; !ok && !interrupted {
			return fmt.Errorf("El respaldo está incompleto: %s", name)
		}
		names = append(names, name)
	}
	sort.Strings(names)
	if err := VerifyParents(in.Destination, append(append([]string{}, names...), manifest.CreatedDirs...)); err != nil {
		return err
	}
	var changed []string
	for _, name := range names {
		current, err := TakeSnapshot(filepath.Join(in.Destination, name))
		if err != nil {
			return err
		}
		if !interrupted && !current.Equal(applied[name]) && !current.Equal(original[name]) {
			changed = append(changed, name)
		}
	}
	settings := NewSettings(in.Destination, in.Home)
	preferences := manifest.settingChanges()
	for _, change := range preferences {
		current, err := settings.Read(change.Key)
		if err != nil {
			return err
		}
		if !eqString(current, change.After) && !eqString(current, change.Before) {
			changed = append(changed, change.Key)
		}
	}
	if len(changed) > 0 {
		return fmt.Errorf("Hay cambios posteriores en: %s", strings.Join(changed, ", "))
	}
	// Una restauración no se deja a medias: salir espera a que termine.
	_, end, err := in.transaction.begin()
	if err != nil {
		return err
	}
	defer func() { end(failure) }()
	if interrupted {
		if err := in.keepReplaced(backup, original); err != nil {
			return err
		}
		fmt.Fprintln(in.Out, "La aplicación se había cortado. Lo que se reemplaza queda en "+filepath.Join(backup, "reemplazados"))
	}
	held := in.holdQuickshell(names)
	err = in.restoreFiles(backup, original, manifest.CreatedDirs)
	if held {
		in.shellIPC("reload")
	}
	if err != nil {
		return err
	}
	if err := settings.Restore(preferences); err != nil {
		return err
	}
	if err := in.reloadUserUnits(manifest.Stage); err != nil {
		return err
	}
	fmt.Fprintf(in.Out, "Archivos y preferencias restaurados en %s.\n", in.Destination)
	return nil
}

// CheckSessionReady: la sesión no se activa sin el perfil aplicado y, en el
// directorio personal, sin las unidades de los paquetes y un Quickshell válido.
func (in *Installer) CheckSessionReady() error {
	profile, err := in.PlanStage("profile")
	if err != nil {
		return err
	}
	if !profile.Empty() {
		return errors.New("Ejecuta primero --apply: el perfil de archivos y preferencias no está completo.")
	}
	if !in.live() {
		return nil
	}
	var missing []string
	for _, unit := range SessionUnits {
		if _, err := os.Stat(filepath.Join(SystemUnits, unit)); err != nil {
			missing = append(missing, unit)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("Faltan unidades de paquetes del perfil: %s", strings.Join(missing, ", "))
	}
	if status := CheckStatus(in.Repo, in.Home); !status.QuickshellOK {
		return errors.New("Quickshell no está instalado o no coincide con el Qt del sistema.")
	}
	return nil
}

// Lock impide que dos instaladores trabajen a la vez sobre el mismo destino.
func (in *Installer) Lock() (func(), error) {
	if err := os.MkdirAll(in.StateDir, 0o700); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("%x.lock", sha256Bytes([]byte(in.Destination)))
	file, err := os.OpenFile(filepath.Join(in.StateDir, name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); err != nil {
		file.Close()
		return nil, err
	}
	return func() { file.Close() }, nil
}
