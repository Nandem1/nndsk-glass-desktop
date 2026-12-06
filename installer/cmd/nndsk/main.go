// nndsk instala, revisa y restaura el perfil de escritorio nndsk sobre CachyOS.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"syscall"

	"minimal-desktop/installer/internal/exeicon"
	"minimal-desktop/installer/internal/installer"
	"minimal-desktop/installer/internal/tray"
	"minimal-desktop/installer/internal/tui"
)

// version la fija el paquete al compilar (-ldflags "-X main.version=…"). Si
// no, se toma del commit de git con que se compiló.
var version = ""

func currentVersion() string {
	if version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	revision, dirty := "", false
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			dirty = setting.Value == "true"
		}
	}
	if len(revision) > 7 {
		revision = revision[:7]
	}
	if revision == "" {
		return "dev"
	}
	if dirty {
		revision += "+cambios"
	}
	return "dev " + revision
}

func main() {
	if err := run(); err != nil {
		if !errors.Is(err, tui.ErrIncomplete) {
			fmt.Fprintln(os.Stderr, "nndsk:", err)
		}
		os.Exit(1)
	}
}

// findRepo busca la raíz del repositorio: junto al ejecutable o, si no, desde
// la carpeta actual hacia arriba. NNDSK_REPO la fija explícitamente.
func findRepo() (string, error) {
	if repo := os.Getenv("NNDSK_REPO"); repo != "" {
		return filepath.Abs(repo)
	}
	var starts []string
	if executable, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(executable); err == nil {
			starts = append(starts, filepath.Dir(resolved))
		}
	}
	if cwd, err := os.Getwd(); err == nil {
		starts = append(starts, cwd)
	}
	for _, start := range starts {
		for dir := start; ; dir = filepath.Dir(dir) {
			if _, err := os.Stat(filepath.Join(dir, "chezmoi/.chezmoidata.toml")); err == nil {
				return dir, nil
			}
			if dir == filepath.Dir(dir) {
				break
			}
		}
	}
	// Instalado como paquete: los datos del perfil están en /usr/share/nndsk.
	if _, err := os.Stat("/usr/share/nndsk/chezmoi/.chezmoidata.toml"); err == nil {
		return "/usr/share/nndsk", nil
	}
	return "", errors.New("no se encontró el perfil (instala el paquete nndsk o define NNDSK_REPO)")
}

// Subcomandos internos del login, que no pasan por la interfaz:
//
//	greeter-sync --user NOMBRE [--setup] [--repo RUTA]   como root (sudo o el
//	  servicio nndsk-greeter-sync): instala el login con el paquete del usuario.
//	greeter-archive   como el usuario: escribe ese paquete (tar) en la salida.
func runGreeter(args []string) error {
	switch args[0] {
	case "greeter-archive":
		if os.Getuid() == 0 {
			return errors.New("greeter-archive se ejecuta con la identidad del usuario")
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		return installer.WriteGreeterArchive(home, os.Stdout, os.Stderr)
	default:
		flags := flag.NewFlagSet("nndsk greeter-sync", flag.ContinueOnError)
		name := flags.String("user", "", "usuario cuyo fondo y tema muestra el login")
		setup := flags.Bool("setup", false, "activar además el login en greetd y el vigilante")
		repoFlag := flags.String("repo", "", "repositorio del perfil")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		repo := *repoFlag
		if repo == "" {
			var err error
			if repo, err = findRepo(); err != nil {
				return err
			}
		}
		return installer.GreeterSync(repo, *name, *setup, os.Stdout)
	}
}

// runUpdate instala la última versión publicada y, en una terminal, abre la
// interfaz del nndsk nuevo, que muestra qué cambia en el perfil.
func runUpdate() error {
	if os.Getuid() == 0 {
		return errors.New("Ejecuta nndsk update desde tu cuenta de usuario.")
	}
	updater := installer.NewUpdater(os.Stdout)
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		updated, err := updater.Update()
		if err == nil && updated {
			fmt.Println("Actualizado. Ejecuta nndsk para aplicar los cambios del perfil.")
		}
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	in := &installer.Installer{Home: home, Destination: home, StateDir: filepath.Join(installer.StateRoot(home), "nndsk-install"),
		Command: installer.SystemCommand, Out: os.Stdout, Err: os.Stderr}
	updated, current, err := tui.RunUpdate(in, updater)
	switch {
	case err != nil:
		return err
	case updated:
		// El nndsk nuevo muestra qué cambia en el perfil.
		return syscall.Exec(installer.SystemCommand, []string{"nndsk"}, append(os.Environ(), tui.SudoHandoffEnv+"=1"))
	case current:
		// Al día, pero puede quedar algo sin aplicar (por ejemplo, si se salió
		// del menú tras actualizar): solo entonces se abre el menú.
		return syscall.Exec(installer.SystemCommand, []string{"nndsk", "--if-pending"}, os.Environ())
	}
	return nil
}

// runWindowIcon: nndsk window-icon --address A (o --pid N). Busca el icono de la
// app de una ventana sin icono en el tema (juegos de Steam, de Wine, dentro de
// gamescope…) por su proceso y sus hijos, y escribe la ruta de la imagen; sale con
// error, sin escribir nada, si no lo encuentra. Con --address, el proceso se pide a
// Hyprland. Los iconos de los .exe van a ~/.cache/nndsk/exe-icons.
func runWindowIcon(args []string) error {
	flags := flag.NewFlagSet("window-icon", flag.ContinueOnError)
	pid := flags.Int("pid", 0, "proceso de la ventana")
	address := flags.String("address", "", "dirección de la ventana en Hyprland")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *address != "" {
		socket := filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "hypr", os.Getenv("HYPRLAND_INSTANCE_SIGNATURE"), ".socket.sock")
		found, err := exeicon.PidOfWindow(socket, *address)
		if err != nil {
			return err
		}
		*pid = found
	}
	if *pid <= 0 {
		return errors.New("uso: nndsk window-icon --address A | --pid N")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	xdg := func(name, fallback string) string {
		if value := os.Getenv(name); value != "" {
			return value
		}
		return fallback
	}
	dataDirs := []string{xdg("XDG_DATA_HOME", filepath.Join(home, ".local/share"))}
	dataDirs = append(dataDirs, filepath.SplitList(xdg("XDG_DATA_DIRS", "/usr/local/share:/usr/share"))...)
	path, err := exeicon.ForWindow(*pid, exeicon.Sources{
		Proc:     "/proc",
		DataDirs: dataDirs,
		SteamDirs: []string{
			filepath.Join(dataDirs[0], "Steam"),
			filepath.Join(home, ".steam/steam"),
			filepath.Join(home, ".var/app/com.valvesoftware.Steam/.local/share/Steam"),
		},
		Cache: filepath.Join(xdg("XDG_CACHE_HOME", filepath.Join(home, ".cache")), "nndsk/exe-icons"),
	})
	if err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

func run() error {
	args := os.Args[1:]
	command := ""
	if len(args) > 0 {
		command = args[0]
	}
	switch command {
	case "greeter-sync", "greeter-archive":
		return runGreeter(args)
	case "--version", "-version", "version":
		fmt.Println("nndsk", currentVersion())
		return nil
	case "update":
		return runUpdate()
	case "window-icon", "exe-icon":
		// Icono de una ventana sin icono en el tema (lo usa el shell): imprime su ruta.
		// exe-icon es el nombre anterior, para el shell que aún no se actualizó.
		return runWindowIcon(args[1:])
	case "tray":
		return runTray()
	}
	options, err := parseOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	return runProfile(options)
}

// runTray es la bandeja de X11 (Wine, apps antiguas) en la barra; la arranca el
// servicio de usuario nndsk-tray.
func runTray() error {
	err := tray.Run(os.Stdout)
	if errors.Is(err, tray.ErrTrayTaken) {
		fmt.Println(err.Error() + ": no se reemplaza.")
		return nil
	}
	return err
}

// options es lo que se pide en la línea de órdenes: como mucho una acción.
type options struct {
	doctor, preview, apply, previewSession, activate bool
	setupLogin, restoreLogin, ifPending              bool
	restore, destination                             string
	action                                           bool // se pidió alguna
}

func parseOptions(args []string) (options, error) {
	var o options
	if len(args) > 0 && args[0] == "doctor" {
		o.doctor, args = true, args[1:]
	}
	flags := flag.NewFlagSet("nndsk", flag.ContinueOnError)
	flags.BoolVar(&o.preview, "preview", false, "mostrar paquetes, diff y preferencias")
	flags.BoolVar(&o.apply, "apply", false, "aplicar archivos y preferencias del perfil")
	flags.BoolVar(&o.previewSession, "preview-session", false, "mostrar el cambio de sesión")
	flags.BoolVar(&o.activate, "activate", false, "habilitar las unidades de la sesión del perfil")
	flags.StringVar(&o.restore, "restore", "", "restaurar un respaldo de --apply o --activate")
	flags.StringVar(&o.destination, "destination", "", "aplicar sobre otro directorio")
	flags.BoolVar(&o.setupLogin, "setup-login", false, "instalar el login del perfil (pide sudo)")
	flags.BoolVar(&o.restoreLogin, "restore-login", false, "volver al login anterior de greetd (pide sudo)")
	flags.BoolVar(&o.ifPending, "if-pending", false, "abrir la interfaz solo si hay algo pendiente (lo usa nndsk update)")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	actions := 0
	for _, set := range []bool{o.preview, o.apply, o.previewSession, o.activate, o.restore != "", o.setupLogin, o.restoreLogin} {
		if set {
			actions++
		}
	}
	if actions > 1 {
		return o, errors.New("elige una sola acción")
	}
	o.action = actions == 1
	if o.doctor && o.action {
		return o, errors.New("doctor no admite otras acciones")
	}
	return o, nil
}

// readBackup lee el respaldo pedido con --restore (nil si no se pidió).
func readBackup(path string) (string, *installer.Manifest, error) {
	if path == "" {
		return "", nil, nil
	}
	backup, err := realPath(path)
	if err != nil {
		return "", nil, err
	}
	manifest, err := installer.ReadManifestFile(backup)
	return backup, manifest, err
}

func realPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(absolute)
}

// chooseDestination: el pedido, el del respaldo o la carpeta personal.
func chooseDestination(requested, home string, manifest *installer.Manifest) (string, error) {
	target := requested
	if target == "" && manifest != nil {
		target = manifest.Destination
	}
	if target == "" {
		target = home
	}
	destination, err := realPath(target)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(destination); err != nil || !info.IsDir() {
		return "", fmt.Errorf("El destino debe ser un directorio: %s", destination)
	}
	if manifest != nil && destination != manifest.Destination {
		return "", errors.New("El respaldo pertenece a otro destino.")
	}
	return destination, nil
}

// checkTools: en un equipo nuevo faltan chezmoi y dconf. La interfaz abre igual,
// porque "Instalar todo" los instala antes de aplicar el perfil.
func checkTools(repo, home string, interactive, restoring bool) error {
	for _, tool := range []string{"dconf", "dbus-run-session"} {
		if _, err := exec.LookPath(tool); err != nil && !interactive {
			return fmt.Errorf("Las preferencias del perfil requieren %s.", tool)
		}
	}
	if restoring {
		return nil
	}
	if _, err := exec.LookPath("pacman"); err != nil {
		return errors.New("El perfil requiere pacman para consultar los paquetes de CachyOS.")
	}
	if _, err := exec.LookPath("chezmoi"); err != nil && !interactive {
		installer.CheckStatus(repo, home).Print(os.Stdout)
		return errors.New("La revisión y aplicación de archivos requieren chezmoi.")
	}
	return nil
}

func runProfile(o options) error {
	if os.Getuid() == 0 {
		return errors.New("Ejecuta nndsk desde tu cuenta de usuario.")
	}
	repo, err := findRepo()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if home, err = filepath.EvalSymlinks(home); err != nil {
		return err
	}
	backup, manifest, err := readBackup(o.restore)
	if err != nil {
		return err
	}
	destination, err := chooseDestination(o.destination, home, manifest)
	if err != nil {
		return err
	}
	interactive := !o.action && !o.doctor && isTerminal(os.Stdin) && isTerminal(os.Stdout)
	if err := checkTools(repo, home, interactive, manifest != nil); err != nil {
		return err
	}
	command := "nndsk"
	if executable, err := os.Executable(); err == nil {
		command = executable
	}
	in := &installer.Installer{Repo: repo, Home: home, Destination: destination,
		StateDir: filepath.Join(installer.StateRoot(home), "nndsk-install"), Command: command, Out: os.Stdout, Err: os.Stderr}

	// Sin acción y en una terminal interactiva: la interfaz. Con una acción o sin
	// terminal (scripts, ensayos), el modo texto de siempre.
	switch {
	case o.setupLogin:
		return in.SetupLogin()
	case o.restoreLogin:
		return in.RestoreLogin()
	case o.doctor:
		if failed := tui.PrintDoctor(in.Out, in.Doctor()); failed > 0 {
			os.Exit(2)
		}
		return nil
	case interactive && o.ifPending:
		return tui.RunPending(in)
	case interactive:
		return tui.Run(in)
	case o.ifPending:
		return nil
	case o.previewSession:
		fmt.Fprintf(in.Out, "Cambio de sesión propuesto para %s\n", destination)
		return showStage(in, "session")
	case !o.apply && !o.activate && manifest == nil:
		installer.CheckStatus(repo, home).Print(in.Out)
		fmt.Fprintf(in.Out, "\nCambios propuestos para %s\n", destination)
		return showStage(in, "profile")
	}

	unlock, err := in.Lock()
	if err != nil {
		return err
	}
	defer unlock()
	switch {
	case manifest != nil:
		return in.Restore(backup, manifest)
	case o.activate:
		if err := in.CheckSessionReady(); err != nil {
			return err
		}
		return applyStage(in, "session")
	default:
		installer.CheckStatus(repo, home).Print(in.Out)
		return applyStage(in, "profile")
	}
}

func showStage(in *installer.Installer, name string) error {
	stage, err := in.PlanStage(name)
	if err != nil {
		return err
	}
	stage.Show(in.Out)
	return nil
}

func applyStage(in *installer.Installer, name string) error {
	stage, err := in.PlanStage(name)
	if err != nil {
		return err
	}
	_, err = in.ApplyStage(stage)
	return err
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
