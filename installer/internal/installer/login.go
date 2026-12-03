package installer

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// GreeterDir es donde vive el login del perfil: el usuario greeter no puede
// leer la carpeta personal, así que el login usa copias en esta carpeta.
const GreeterDir = "/var/lib/nndsk-greeter"

// SyncUnit es la pareja de unidades del sistema que mantiene el login al día:
// el .path vigila el fondo, el avatar, los monitores y el shell del usuario, y
// el .service ejecuta "nndsk greeter-sync" como root.
const SyncUnit = "nndsk-greeter-sync"

// SystemCommand es el único nndsk que el servicio de root ejecuta: el del
// paquete, de root. Nunca un binario que el usuario pueda modificar.
const SystemCommand = "/usr/bin/nndsk"

var (
	wallpaperPath = regexp.MustCompile(`(?m)^\s*path\s*=\s*(.+?)\s*$`)
	validUser     = regexp.MustCompile(`^[a-z_][a-z0-9_-]*\$?$`)
)

// Límites del paquete que el usuario entrega a root.
const (
	maxGreeterFile  = 32 << 20
	maxGreeterTotal = 96 << 20
	maxGreeterFiles = 512
)

// greeterSources dice, para un directorio personal, qué archivos del usuario
// lleva el login: la ruta dentro del paquete y su origen.
func greeterSources(home string) map[string]string {
	sources := map[string]string{
		"face":         filepath.Join(home, ".face"),
		"monitors.lua": filepath.Join(home, ".config/hypr/config/local.lua"),
	}
	// Fondo elegido en hyprpaper.conf; si no, el fondo por defecto del perfil.
	sources["wallpaper"] = filepath.Join(home, DefaultWallpaper)
	if data, err := os.ReadFile(filepath.Join(home, ".config/hypr/hyprpaper.conf")); err == nil {
		if match := wallpaperPath.FindSubmatch(data); match != nil {
			sources["wallpaper"] = string(match[1])
		}
	}
	return sources
}

// WriteGreeterArchive empaqueta en tar, con los permisos del usuario, lo que el
// login necesita de su cuenta: el shell generado, el fondo, el avatar y los
// monitores. Lo ejecuta "nndsk greeter-archive" en nombre de root. Avisa en
// warnings de lo que omite por tamaño.
func WriteGreeterArchive(home string, out, warnings io.Writer) error {
	shell := filepath.Join(home, ".config/quickshell/minimal-desktop")
	if _, err := os.Stat(filepath.Join(shell, "greeter.qml")); err != nil {
		return errors.New("Aplica primero el perfil: falta el shell generado con greeter.qml.")
	}
	archive := tar.NewWriter(out)
	add := func(name, source string) error {
		data, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		if err := archive.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: name, Mode: 0o644, Size: int64(len(data))}); err != nil {
			return err
		}
		_, err = archive.Write(data)
		return err
	}
	err := filepath.WalkDir(shell, func(source string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(shell, source)
		if relative != "." && strings.HasPrefix(entry.Name(), ".") {
			// Archivos ocultos (cachés del editor, temporales): no van al login.
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if info, err := os.Stat(source); err != nil || !info.Mode().IsRegular() {
			return nil
		}
		return add(path.Join("shell", filepath.ToSlash(relative)), source)
	})
	if err != nil {
		return err
	}
	for _, name := range []string{"face", "monitors.lua", "wallpaper"} {
		source := greeterSources(home)[name]
		info, err := os.Stat(source)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if info.Size() > maxGreeterFile {
			fmt.Fprintf(warnings, "%s pasa de %d MiB: el login se actualiza sin ese archivo.\n", source, maxGreeterFile>>20)
			continue
		}
		if err := add(name, source); err != nil {
			return err
		}
	}
	return archive.Close()
}

// readGreeterArchive valida el paquete del usuario: solo archivos normales,
// bajo shell/ o con los nombres esperados, sin rutas raras y con tamaño acotado.
func readGreeterArchive(in io.Reader) (map[string][]byte, error) {
	files := map[string][]byte{}
	total := 0
	archive := tar.NewReader(in)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		name := header.Name
		clean := path.Clean(name)
		allowed := name == "face" || name == "monitors.lua" || name == "wallpaper" ||
			(strings.HasPrefix(name, "shell/") && clean == name && !strings.Contains(name, "/."))
		if header.Typeflag != tar.TypeReg || !allowed {
			return nil, fmt.Errorf("el paquete del login trae una entrada no permitida: %q", name)
		}
		if header.Size > maxGreeterFile || len(files) >= maxGreeterFiles {
			return nil, fmt.Errorf("el paquete del login es demasiado grande (%s)", name)
		}
		data, err := io.ReadAll(io.LimitReader(archive, maxGreeterFile+1))
		if err != nil {
			return nil, err
		}
		if total += len(data); total > maxGreeterTotal || len(data) > maxGreeterFile {
			return nil, errors.New("el paquete del login es demasiado grande")
		}
		files[name] = data
	}
	if _, ok := files["shell/greeter.qml"]; !ok {
		return nil, errors.New("el paquete del login no trae shell/greeter.qml")
	}
	return files, nil
}

// writeAtomic escribe un archivo con un nombre temporal y lo renombra.
func writeAtomic(target string, data []byte, mode os.FileMode) error {
	temporary, err := os.CreateTemp(filepath.Dir(target), ".nndsk-")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Chmod(mode); err != nil {
		temporary.Close()
		return err
	}
	// En disco antes de renombrar: un apagón no deja el archivo vacío.
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), target)
}

// InstallGreeterFiles deja en dir el login: los archivos del paquete del
// usuario, la sesión y el Hyprland del login (de repo, de root) y un
// greeter.env que escribe root. El shell se reemplaza de una vez.
func InstallGreeterFiles(dir, repo, name string, files map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		return err
	}
	fresh, err := os.MkdirTemp(dir, ".shell-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(fresh)
	for entry, data := range files {
		if !strings.HasPrefix(entry, "shell/") {
			continue
		}
		target := filepath.Join(fresh, filepath.FromSlash(strings.TrimPrefix(entry, "shell/")))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
	}
	filepath.WalkDir(fresh, func(entry string, info fs.DirEntry, err error) error {
		if err == nil && info.IsDir() {
			os.Chmod(entry, 0o755)
		}
		return nil
	})
	// Intercambio atómico: el login nunca se queda sin shell. El anterior queda
	// en fresh y se borra al salir.
	shell := filepath.Join(dir, "shell")
	if _, err := os.Lstat(shell); errors.Is(err, fs.ErrNotExist) {
		if err := os.Rename(fresh, shell); err != nil {
			return err
		}
	} else if err := unix.Renameat2(unix.AT_FDCWD, fresh, unix.AT_FDCWD, shell, unix.RENAME_EXCHANGE); err != nil {
		return fmt.Errorf("no se pudo reemplazar %s: %w", shell, err)
	}

	env := []string{"export NNDSK_GREETER_USER=" + name}
	for _, entry := range []struct{ file, variable string }{
		{"wallpaper", "NNDSK_GREETER_WALLPAPER"}, {"face", "NNDSK_GREETER_AVATAR"}, {"monitors.lua", ""},
	} {
		target := filepath.Join(dir, entry.file)
		data, ok := files[entry.file]
		if !ok {
			if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			continue
		}
		if err := writeAtomic(target, data, 0o644); err != nil {
			return err
		}
		if entry.variable != "" {
			env = append(env, fmt.Sprintf(`export %s="$NNDSK_GREETER_DIR/%s"`, entry.variable, entry.file))
		}
	}
	if err := writeAtomic(filepath.Join(dir, "greeter.env"), []byte(strings.Join(env, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	for _, entry := range []struct {
		file string
		mode os.FileMode
	}{{"hyprland.lua", 0o644}, {"session", 0o755}} {
		data, err := os.ReadFile(filepath.Join(repo, "system/nndsk-greeter", entry.file))
		if err != nil {
			return err
		}
		if err := writeAtomic(filepath.Join(dir, entry.file), data, entry.mode); err != nil {
			return err
		}
	}
	return nil
}

// SyncUnits devuelve el contenido de las unidades que mantienen el login al día.
func SyncUnits(name, home string) (pathUnit, serviceUnit string) {
	pathUnit = fmt.Sprintf(`# Generado por nndsk --setup-login: vigila lo que muestra el login de %[1]s.
[Unit]
Description=Vigila el fondo, el avatar y el tema del login de nndsk (%[1]s)

[Path]
PathChanged=%[2]s/.config/hypr/hyprpaper.conf
PathChanged=%[2]s/.face
PathChanged=%[2]s/.config/hypr/config/local.lua
PathChanged=%[2]s/.config/quickshell/minimal-desktop

[Install]
WantedBy=multi-user.target
`, name, home)
	serviceUnit = fmt.Sprintf(`# Generado por nndsk --setup-login.
[Unit]
Description=Actualiza el login de nndsk con el fondo y el tema de %[1]s

[Service]
Type=oneshot
# Espera a que terminen de escribirse los cambios (chezmoi escribe varios archivos).
ExecStartPre=/usr/bin/sleep 3
ExecStart=%[2]s greeter-sync --user %[1]s
ProtectSystem=strict
ReadWritePaths=%[3]s
PrivateTmp=true
`, name, SystemCommand, GreeterDir)
	return pathUnit, serviceUnit
}

// GreeterSync, como root: pide al usuario su paquete del login (ejecutando
// "greeter-archive" con su identidad), lo valida y lo instala en GreeterDir.
// Con setup, además activa el login en greetd y el vigilante.
func GreeterSync(repo, name string, setup bool, out io.Writer) error {
	if os.Geteuid() != 0 {
		return errors.New("greeter-sync se ejecuta como root (lo usa nndsk --setup-login)")
	}
	if !validUser.MatchString(name) {
		return fmt.Errorf("usuario no válido: %q", name)
	}
	account, err := user.Lookup(name)
	if err != nil {
		return err
	}
	if account.Uid == "0" {
		return errors.New("el login del perfil es para una cuenta de usuario, no para root")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	// Con la identidad del usuario (sin PAM: no es un inicio de sesión): lee
	// su carpeta con sus permisos, no con los de root.
	credential, err := credentialFor(account)
	if err != nil {
		return err
	}
	var archive, stderr bytes.Buffer
	command := exec.Command(self, "greeter-archive")
	command.SysProcAttr = &syscall.SysProcAttr{Credential: credential}
	command.Dir = "/"
	command.Env = []string{"HOME=" + account.HomeDir, "USER=" + name, "PATH=/usr/bin:/bin"}
	command.Stdout, command.Stderr = &archive, &stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s: %w", strings.TrimSpace(stderr.String()), err)
	}
	out.Write(stderr.Bytes()) // avisos: archivos que no caben
	files, err := readGreeterArchive(&archive)
	if err != nil {
		return err
	}
	if err := InstallGreeterFiles(GreeterDir, repo, name, files); err != nil {
		return err
	}
	if !setup {
		return nil
	}

	if err := activateGreetd("/etc/greetd/config.toml", filepath.Join(repo, "system/etc/greetd/config.toml")); err != nil {
		return err
	}
	if output, err := exec.Command("systemctl", "enable", "greetd.service").CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}

	// El vigilante solo con el nndsk del paquete: el servicio de root no
	// ejecuta binarios que el usuario pueda modificar.
	if info, err := os.Stat(SystemCommand); err != nil || !ownedByRoot(info) {
		fmt.Fprintln(out, "Sin el paquete nndsk instalado, el login no se actualizará solo: repite --setup-login tras cambiar el fondo o el tema.")
		return nil
	}
	pathUnit, serviceUnit := SyncUnits(name, account.HomeDir)
	if err := writeAtomic("/etc/systemd/system/"+SyncUnit+".path", []byte(pathUnit), 0o644); err != nil {
		return err
	}
	if err := writeAtomic("/etc/systemd/system/"+SyncUnit+".service", []byte(serviceUnit), 0o644); err != nil {
		return err
	}
	for _, args := range [][]string{{"daemon-reload"}, {"enable", "--now", SyncUnit + ".path"}} {
		if output, err := exec.Command("systemctl", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
		}
	}
	return nil
}

// activateGreetd guarda una vez la configuración previa de greetd y pone la del perfil.
func activateGreetd(config, profile string) error {
	if _, err := os.Stat(config + ".antes-de-nndsk"); errors.Is(err, fs.ErrNotExist) {
		data, err := os.ReadFile(config)
		if err == nil {
			err = writeAtomic(config+".antes-de-nndsk", data, 0o644)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("no se pudo guardar la configuración previa de greetd: %w", err)
		}
	}
	wanted, err := os.ReadFile(profile)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		return err
	}
	return writeAtomic(config, wanted, 0o644)
}

// credentialFor da el UID, el GID y los grupos de una cuenta.
func credentialFor(account *user.User) (*syscall.Credential, error) {
	uid, err := strconv.ParseUint(account.Uid, 10, 32)
	if err != nil {
		return nil, err
	}
	gid, err := strconv.ParseUint(account.Gid, 10, 32)
	if err != nil {
		return nil, err
	}
	credential := &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid)}
	groups, err := account.GroupIds()
	if err != nil {
		return nil, err
	}
	for _, group := range groups {
		if id, err := strconv.ParseUint(group, 10, 32); err == nil {
			credential.Groups = append(credential.Groups, uint32(id))
		}
	}
	return credential, nil
}

// ownedByRoot dice si un archivo es de root y solo root puede modificarlo.
func ownedByRoot(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == 0 && info.Mode().Perm()&0o022 == 0
}

// LoginCommand devuelve la orden sudo que instala el login y su vigilante.
func (in *Installer) LoginCommand(nonInteractive bool) *exec.Cmd {
	name := os.Getenv("USER")
	if name == "" {
		name = filepath.Base(in.Home)
	}
	args := []string{in.Command, "greeter-sync", "--setup", "--user", name}
	if nonInteractive {
		args = append([]string{"-n"}, args...)
	}
	command := exec.Command("sudo", args...)
	if in.Repo != "" {
		// sudo limpia el entorno: el repositorio se pasa explícitamente.
		command.Args = append(command.Args, "--repo", in.Repo)
	}
	return command
}

// SetupLogin instala el login, pidiendo la contraseña en la terminal.
func (in *Installer) SetupLogin() error {
	if err := WriteGreeterArchive(in.Destination, io.Discard, io.Discard); err != nil {
		return err
	}
	fmt.Fprintln(in.Out, "Instalando el login del perfil en "+GreeterDir+" (pide la contraseña de administrador).")
	command := in.LoginCommand(false)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, in.Out, in.Err
	if err := command.Run(); err != nil {
		return fmt.Errorf("no se pudo instalar el login: %w", err)
	}
	fmt.Fprintln(in.Out, "Login del perfil listo. Se verá al reiniciar: greetd lee su configuración solo al arrancar.")
	fmt.Fprintln(in.Out, "Se actualiza solo al cambiar el fondo, el avatar, los monitores o el tema.")
	fmt.Fprintln(in.Out, "Para volver al login anterior: "+in.Command+" --restore-login")
	return nil
}

// restoreLoginScript recibe el repositorio, la unidad y la raíz del sistema
// (vacía, salvo en las pruebas).
const restoreLoginScript = `set -eu
config="$3/etc/greetd/config.toml"
if [ -e "$config.antes-de-nndsk" ]; then
  # Se mueve: el próximo --setup-login guardará la que haya entonces.
  mv -f "$config.antes-de-nndsk" "$config"
elif [ -e "$config" ] && ! grep -q /var/lib/nndsk-greeter/ "$config"; then
  : # Ya no es la del perfil: no se toca.
elif [ -x "$3/usr/bin/noctalia-greeter-session" ]; then
  install -m644 "$1/system/etc/greetd/config-noctalia.toml" "$config"
else
  # El login de texto que trae greetd.
  printf '[terminal]\nvt = 1\n\n[default_session]\ncommand = "agreety --cmd /bin/sh"\nuser = "greeter"\n' > "$config"
fi
systemctl disable --now "$2.path" 2>/dev/null || true
rm -f "$3/etc/systemd/system/$2.path" "$3/etc/systemd/system/$2.service"
systemctl daemon-reload`

// RestoreLogin vuelve al login anterior de greetd (el respaldo, Noctalia Greeter
// o el agreety de greetd, en ese orden) y retira
// el vigilante.
func (in *Installer) RestoreLogin() error {
	command := exec.Command("sudo", "sh", "-c", restoreLoginScript, "nndsk-login", in.Repo, SyncUnit, "")
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, in.Out, in.Err
	if err := command.Run(); err != nil {
		return fmt.Errorf("no se pudo restaurar el login: %w", err)
	}
	fmt.Fprintln(in.Out, "Login anterior restaurado. Se verá al reiniciar.")
	return nil
}
