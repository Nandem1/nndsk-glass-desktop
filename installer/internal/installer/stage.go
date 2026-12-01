package installer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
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

// Manifest es el manifest.json de un respaldo, igual que el del instalador en Python.
type Manifest struct {
	Stage       string                   `json:"stage"`
	Destination string                   `json:"destination"`
	Original    map[string]*Snapshot     `json:"original"`
	CreatedDirs []string                 `json:"created_dirs"`
	Settings    map[string]SettingChange `json:"settings"`
	Applied     *map[string]*Snapshot    `json:"applied,omitempty"`
}

func (m *Manifest) write(path string) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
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

// ApplyStage aplica una etapa con respaldo; ante cualquier fallo, restaura.
// Devuelve la ruta del respaldo ("" si no había nada que aplicar).
func (in *Installer) ApplyStage(stage *Stage) (string, error) {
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

	var paths, directories []string
	var err error
	if len(stage.Diff) > 0 {
		if paths, err = in.managed(FileTypes); err != nil {
			return "", err
		}
		if directories, err = in.managed("dirs"); err != nil {
			return "", err
		}
	}
	managedSet := map[string]bool{}
	for _, path := range paths {
		managedSet[path] = true
	}
	var overlap []string
	for _, change := range stage.Texts {
		if managedSet[change.Path] {
			overlap = append(overlap, change.Path)
		}
		paths = append(paths, change.Path)
	}
	for _, link := range stage.Links {
		if managedSet[link.Path] {
			overlap = append(overlap, link.Path)
		}
		paths = append(paths, link.Path)
	}
	if len(overlap) > 0 {
		sort.Strings(overlap)
		return "", fmt.Errorf("Chezmoi y nndsk no pueden gestionar el mismo archivo: %s", strings.Join(overlap, ", "))
	}
	if err := VerifyParents(in.Destination, append(append([]string{}, paths...), directories...)); err != nil {
		return "", err
	}
	original := map[string]*Snapshot{}
	for _, path := range paths {
		if original[path], err = TakeSnapshot(filepath.Join(in.Destination, path)); err != nil {
			return "", err
		}
	}
	newDirs := map[string]bool{}
	for _, directory := range directories {
		if _, err := os.Lstat(filepath.Join(in.Destination, directory)); errors.Is(err, fs.ErrNotExist) {
			newDirs[directory] = true
		}
	}
	for _, directory := range in.missingDirs(paths) {
		newDirs[directory] = true
	}
	createdDirs := make([]string, 0, len(newDirs))
	for directory := range newDirs {
		createdDirs = append(createdDirs, directory)
	}
	// Las más profundas primero, para poder borrarlas vacías al restaurar.
	sort.Slice(createdDirs, func(i, j int) bool {
		di, dj := strings.Count(createdDirs[i], "/"), strings.Count(createdDirs[j], "/")
		if di != dj {
			return di > dj
		}
		return createdDirs[i] < createdDirs[j]
	})

	backup, err := os.MkdirTemp(in.StateDir, "respaldo-"+stage.Name+"-")
	if err != nil {
		return "", err
	}
	for path, previous := range original {
		if previous != nil {
			if err := CopyEntry(filepath.Join(in.Destination, path), filepath.Join(backup, "files", path)); err != nil {
				return "", err
			}
		}
	}
	settings := map[string]SettingChange{}
	for _, change := range stage.Preferences {
		settings[change.Key] = change
	}
	manifest := &Manifest{Stage: stage.Name, Destination: in.Destination, Original: original,
		CreatedDirs: createdDirs, Settings: settings}
	manifestPath := filepath.Join(backup, "manifest.json")
	if err := manifest.write(manifestPath); err != nil {
		return "", err
	}
	fmt.Fprintf(in.Out, "Respaldo: %s\n", backup)

	apply := func() error {
		// Primero los archivos que cargan las entradas editadas, después las entradas.
		if len(stage.Diff) > 0 {
			if _, err := in.Chezmoi(in.Destination, "apply", "--include="+ProfileTypes, "--force", "--no-tty"); err != nil {
				return err
			}
		}
		for _, link := range stage.Links {
			if err := WriteLink(filepath.Join(in.Destination, link.Path), link.Target); err != nil {
				return err
			}
		}
		for _, change := range stage.Texts {
			if change.Remove {
				if err := os.Remove(filepath.Join(in.Destination, change.Path)); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
				continue
			}
			if err := WriteText(filepath.Join(in.Destination, change.Path), change.Desired); err != nil {
				return err
			}
		}
		for _, change := range stage.Preferences {
			if err := stage.settings.Write(change.Key, change.After); err != nil {
				return err
			}
		}
		applied := map[string]*Snapshot{}
		for _, path := range paths {
			snapshot, err := TakeSnapshot(filepath.Join(in.Destination, path))
			if err != nil {
				return err
			}
			applied[path] = snapshot
		}
		manifest.Applied = &applied
		if err := manifest.write(manifestPath); err != nil {
			return err
		}
		if err := in.reloadUserUnits(stage.Name); err != nil {
			return err
		}
		in.reloadQuickshell(original, applied)
		in.reloadHyprland(original, applied)
		return nil
	}
	if err := apply(); err != nil {
		in.restoreFiles(backup, original, createdDirs)
		stage.settings.Restore(stage.Preferences)
		fmt.Fprintln(in.Err, "Se restauró el estado previo tras interrumpirse la aplicación.")
		return "", err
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
func (in *Installer) Restore(backup string, manifest *Manifest) error {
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
	if manifest.Applied == nil || len(*manifest.Applied) != len(original) {
		return errors.New("El respaldo corresponde a una aplicación sin confirmar.")
	}
	applied := *manifest.Applied
	names := make([]string, 0, len(original))
	for name := range original {
		if _, ok := applied[name]; !ok {
			return errors.New("El respaldo corresponde a una aplicación sin confirmar.")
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
		if !current.Equal(applied[name]) && !current.Equal(original[name]) {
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
	if err := in.restoreFiles(backup, original, manifest.CreatedDirs); err != nil {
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

func (in *Installer) reloadUserUnits(stage string) error {
	if stage == "session" && in.live() {
		if err := exec.Command("systemctl", "--user", "daemon-reload").Run(); err != nil {
			return err
		}
		in.startTray()
	}
	return nil
}

// restartStaleTray reinicia la bandeja de X11 si sigue corriendo con un nndsk
// que pacman ya reemplazó: un programa en marcha conserva su código viejo. Es
// seguro: Wine vuelve a acoplar sus iconos en la bandeja nueva.
func (in *Installer) restartStaleTray() {
	pid, _ := exec.Command("systemctl", "--user", "show", "-p", "MainPID", "--value", TrayUnit).Output()
	target, err := os.Readlink("/proc/" + strings.TrimSpace(string(pid)) + "/exe")
	if err != nil || !strings.HasSuffix(target, " (deleted)") {
		return
	}
	if exec.Command("systemctl", "--user", "restart", TrayUnit).Run() == nil {
		fmt.Fprintln(in.Out, "La bandeja de X11 se reinició con la versión nueva.")
	}
}

// startTray arranca la bandeja de X11 en la sesión en curso: no reemplaza
// nada que esté corriendo (si otra bandeja tiene X11, se aparta sola), así que
// no hace falta esperar al próximo inicio de sesión.
func (in *Installer) startTray() {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return
	}
	if _, err := os.Stat(SystemCommand); err != nil {
		return
	}
	if exec.Command("systemctl", "--user", "is-enabled", "--quiet", TrayUnit).Run() != nil {
		return
	}
	if exec.Command("systemctl", "--user", "is-active", "--quiet", TrayUnit).Run() == nil {
		in.restartStaleTray()
		return
	}
	if exec.Command("systemctl", "--user", "start", TrayUnit).Run() == nil {
		fmt.Fprintln(in.Out, "La bandeja de X11 está en marcha: abre de nuevo las apps de Wine para ver su icono en la barra.")
	}
}

func changedUnder(prefix string, original, applied map[string]*Snapshot) bool {
	for name, snapshot := range applied {
		if strings.HasPrefix(name, prefix) && !snapshot.Equal(original[name]) {
			return true
		}
	}
	return false
}

// reloadQuickshell: Quickshell recarga al cambiar cada archivo y chezmoi los
// escribe de uno en uno; una recarga a mitad puede quedarse con la
// configuración anterior. Se toca shell.qml al final y se confirma en el registro.
func (in *Installer) reloadQuickshell(original, applied map[string]*Snapshot) {
	const profile = ".config/quickshell/minimal-desktop/"
	// Si cambió el servicio del shell (su entorno, por ejemplo), recargar el QML
	// no basta: el proceso conserva el entorno viejo. Se reinicia el servicio;
	// las apps abiertas son unidades propias (uwsm app) y siguen abiertas.
	if in.live() && changedUnder(".config/systemd/user/"+ShellUnit, original, applied) &&
		exec.Command("systemctl", "--user", "is-active", "--quiet", ShellUnit).Run() == nil {
		exec.Command("systemctl", "--user", "daemon-reload").Run()
		if in.restartShell() {
			return
		}
		// Sin reinicio, al menos el QML nuevo: la recarga de siempre.
	}
	if !changedUnder(profile, original, applied) {
		return
	}
	entry := filepath.Join(in.Destination, profile, "shell.qml")
	if _, err := os.Stat(entry); err != nil {
		return
	}
	_, journal := exec.LookPath("journalctl")
	if !in.live() || journal != nil {
		// Sin registro que consultar: pedir la recarga y seguir.
		touch(entry)
		return
	}
	if exec.Command("systemctl", "--user", "is-active", "--quiet", ShellUnit).Run() != nil {
		return // El shell del perfil no está en marcha: nada que recargar.
	}
	// Quickshell se recarga solo al cambiar cada archivo. Basta con una recarga
	// que termine después del último archivo escrito; si no llega, se pide.
	written := time.Now().Add(-time.Second)
	loaded := func() bool {
		log, _ := exec.Command("journalctl", "--user", "-u", ShellUnit, "--since",
			fmt.Sprintf("@%d", written.Unix()), "-o", "cat", "--no-pager").Output()
		return bytes.Contains(log, []byte("Configuration Loaded"))
	}
	for attempt := 0; attempt < 4; attempt++ {
		time.Sleep(750 * time.Millisecond)
		if loaded() {
			fmt.Fprintln(in.Out, "Quickshell recargó la configuración.")
			return
		}
		if attempt == 1 {
			// IPC del shell (shell reload); los shells anteriores solo atienden
			// un cambio en shell.qml.
			written = time.Now().Add(-time.Second)
			if exec.Command("quickshell", "--path", filepath.Join(in.Destination, profile),
				"ipc", "call", "shell", "reload").Run() != nil {
				touch(entry)
			}
		}
	}
	fmt.Fprintln(in.Err, "AVISO: Quickshell no confirmó la recarga. Revisa: journalctl --user -u "+ShellUnit)
}

func touch(path string) {
	now := time.Now()
	os.Chtimes(path, now, now)
}

// restartShell reinicia el servicio del shell solo si systemd apunta a la
// pantalla de esta sesión, y comprueba que el shell vuelva: un reinicio que
// deja la sesión sin barra ni Dock es peor que no reiniciar.
func (in *Installer) restartShell() bool {
	wayland, display := os.Getenv("WAYLAND_DISPLAY"), os.Getenv("DISPLAY")
	signature := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	environment, _ := exec.Command("systemctl", "--user", "show-environment").Output()
	values := map[string]string{}
	for _, line := range strings.Split(string(environment), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			values[key] = value
		}
	}
	// La firma se compara entera: su comienzo (la versión de Hyprland) es el
	// mismo en todas las instancias.
	if (wayland != "" && values["WAYLAND_DISPLAY"] != wayland) ||
		(signature != "" && values["HYPRLAND_INSTANCE_SIGNATURE"] != signature) {
		fix := "systemctl --user set-environment WAYLAND_DISPLAY=" + wayland
		if display != "" {
			fix += " DISPLAY=" + display
		}
		if signature != "" {
			fix += " HYPRLAND_INSTANCE_SIGNATURE=" + signature
		}
		fmt.Fprintf(in.Err, "AVISO: systemd apunta a otra pantalla (%s, esta sesión usa %s); el shell no se reinició. "+
			"Para corregirlo: %s && systemctl --user restart %s\n", values["WAYLAND_DISPLAY"], wayland, fix, ShellUnit)
		return false
	}
	since := fmt.Sprintf("@%d", time.Now().Unix())
	if err := exec.Command("systemctl", "--user", "restart", ShellUnit).Run(); err != nil {
		fmt.Fprintln(in.Err, "AVISO: no se pudo reiniciar el shell: systemctl --user restart "+ShellUnit)
		return false
	}
	for wait := 0; wait < 16; wait++ {
		time.Sleep(500 * time.Millisecond)
		restarts, _ := exec.Command("systemctl", "--user", "show", "-p", "NRestarts", "--value", ShellUnit).Output()
		if strings.TrimSpace(string(restarts)) != "0" {
			break // falló y systemd lo está reintentando
		}
		log, _ := exec.Command("journalctl", "--user", "-u", ShellUnit, "--since", since, "-o", "cat", "--no-pager").Output()
		if bytes.Contains(log, []byte("Configuration Loaded")) &&
			exec.Command("systemctl", "--user", "is-active", "--quiet", ShellUnit).Run() == nil {
			fmt.Fprintln(in.Out, "Quickshell se reinició con su servicio actualizado.")
			return true
		}
	}
	fmt.Fprintln(in.Err, "AVISO: el shell no volvió tras reiniciarlo. Revisa: journalctl --user -u "+ShellUnit+
		" (y docs/RECOVERY.md, «La barra, el Dock o los paneles no aparecen»).")
	return true
}

// reloadHyprland pide a Hyprland que relea sus módulos, sin reconfigurar los monitores.
func (in *Installer) reloadHyprland(original, applied map[string]*Snapshot) {
	if !in.live() || os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return
	}
	if !changedUnder(".config/hypr/", original, applied) {
		return
	}
	output, err := exec.Command("hyprctl", "reload", "config-only").CombinedOutput()
	errorsText, _ := exec.Command("hyprctl", "configerrors").Output()
	if trimmed := strings.TrimSpace(string(errorsText)); err != nil || trimmed != "" {
		if trimmed == "" {
			trimmed = string(output)
		}
		fmt.Fprintln(in.Err, "AVISO: Hyprland informó errores al recargar:\n"+trimmed)
		return
	}
	fmt.Fprintln(in.Out, "Hyprland recargó la configuración.")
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
