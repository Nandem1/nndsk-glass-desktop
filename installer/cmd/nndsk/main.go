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
		return installer.WriteGreeterArchive(home, os.Stdout)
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
	stateRoot := os.Getenv("XDG_STATE_HOME")
	if stateRoot == "" {
		stateRoot = filepath.Join(home, ".local/state")
	}
	in := &installer.Installer{Home: home, Destination: home, StateDir: filepath.Join(stateRoot, "nndsk-install"),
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

// runExeIcon: nndsk exe-icon --pid N. Extrae el icono del .exe del proceso (un
// programa de Wine) a ~/.cache/nndsk/exe-icons y escribe la ruta del PNG; sale
// con error, sin escribir nada, si el programa no tiene icono.
func runExeIcon(args []string) error {
	flags := flag.NewFlagSet("exe-icon", flag.ContinueOnError)
	pid := flags.Int("pid", 0, "proceso del programa de Wine")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *pid <= 0 {
		return errors.New("uso: nndsk exe-icon --pid N")
	}
	cache := os.Getenv("XDG_CACHE_HOME")
	if cache == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		cache = filepath.Join(home, ".cache")
	}
	path, err := exeicon.ForProcess(*pid, filepath.Join(cache, "nndsk/exe-icons"))
	if err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

func run() error {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "greeter-sync" || args[0] == "greeter-archive") {
		return runGreeter(args)
	}
	if len(args) > 0 && (args[0] == "--version" || args[0] == "-version" || args[0] == "version") {
		fmt.Println("nndsk", currentVersion())
		return nil
	}
	if len(args) > 0 && args[0] == "update" {
		return runUpdate()
	}
	if len(args) > 0 && args[0] == "exe-icon" {
		// Icono de un programa de Wine (lo usa el Dock): imprime la ruta del PNG.
		return runExeIcon(args[1:])
	}
	if len(args) > 0 && args[0] == "tray" {
		// La bandeja de X11 (Wine, apps antiguas) en la barra; la arranca el
		// servicio de usuario nndsk-tray.
		err := tray.Run(os.Stdout)
		if errors.Is(err, tray.ErrTrayTaken) {
			fmt.Println(err.Error() + ": no se reemplaza.")
			return nil
		}
		return err
	}
	doctor := len(args) > 0 && args[0] == "doctor"
	if doctor {
		args = args[1:]
	}
	flags := flag.NewFlagSet("nndsk", flag.ContinueOnError)
	preview := flags.Bool("preview", false, "mostrar paquetes, diff y preferencias")
	apply := flags.Bool("apply", false, "aplicar archivos y preferencias del perfil")
	previewSession := flags.Bool("preview-session", false, "mostrar el cambio de sesión")
	activate := flags.Bool("activate", false, "habilitar las unidades de la sesión del perfil")
	restore := flags.String("restore", "", "restaurar un respaldo de --apply o --activate")
	destinationFlag := flags.String("destination", "", "aplicar sobre otro directorio")
	setupLogin := flags.Bool("setup-login", false, "instalar el login del perfil (pide sudo)")
	restoreLogin := flags.Bool("restore-login", false, "volver al login anterior de greetd (pide sudo)")
	ifPending := flags.Bool("if-pending", false, "abrir la interfaz solo si hay algo pendiente (lo usa nndsk update)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	modes := 0
	for _, set := range []bool{*preview, *apply, *previewSession, *activate, *restore != "", *setupLogin, *restoreLogin} {
		if set {
			modes++
		}
	}
	if modes > 1 {
		return errors.New("elige una sola acción")
	}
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

	var backup string
	var manifest *installer.Manifest
	if *restore != "" {
		if backup, err = filepath.Abs(*restore); err != nil {
			return err
		}
		if backup, err = filepath.EvalSymlinks(backup); err != nil {
			return err
		}
		if manifest, err = installer.ReadManifestFile(backup); err != nil {
			return err
		}
	}
	target := *destinationFlag
	if target == "" && manifest != nil {
		target = manifest.Destination
	}
	if target == "" {
		target = home
	}
	destination, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if destination, err = filepath.EvalSymlinks(destination); err != nil {
		return err
	}
	if info, err := os.Stat(destination); err != nil || !info.IsDir() {
		return fmt.Errorf("El destino debe ser un directorio: %s", destination)
	}
	if manifest != nil && destination != manifest.Destination {
		return errors.New("El respaldo pertenece a otro destino.")
	}

	// En un equipo nuevo faltan chezmoi y dconf: la interfaz abre igual, porque
	// "Instalar todo" los instala antes de aplicar el perfil.
	interactive := modes == 0 && !doctor && isTerminal(os.Stdin) && isTerminal(os.Stdout)
	for _, tool := range []string{"dconf", "dbus-run-session"} {
		if _, err := exec.LookPath(tool); err != nil && !interactive {
			return fmt.Errorf("Las preferencias del perfil requieren %s.", tool)
		}
	}
	if manifest == nil {
		if _, err := exec.LookPath("pacman"); err != nil {
			return errors.New("El perfil requiere pacman para consultar los paquetes de CachyOS.")
		}
		if _, err := exec.LookPath("chezmoi"); err != nil && !interactive {
			installer.CheckStatus(repo, home).Print(os.Stdout)
			return errors.New("La revisión y aplicación de archivos requieren chezmoi.")
		}
	}

	stateRoot := os.Getenv("XDG_STATE_HOME")
	if stateRoot == "" {
		stateRoot = filepath.Join(home, ".local/state")
	}
	command := "nndsk"
	if executable, err := os.Executable(); err == nil {
		command = executable
	}
	in := &installer.Installer{Repo: repo, Home: home, Destination: destination,
		StateDir: filepath.Join(stateRoot, "nndsk-install"), Command: command, Out: os.Stdout, Err: os.Stderr}

	if *setupLogin {
		return in.SetupLogin()
	}
	if *restoreLogin {
		return in.RestoreLogin()
	}
	if doctor {
		if modes > 0 {
			return errors.New("doctor no admite otras acciones")
		}
		if failed := tui.PrintDoctor(in.Out, in.Doctor()); failed > 0 {
			os.Exit(2)
		}
		return nil
	}

	// Sin acción y en una terminal interactiva: la interfaz. Con una acción o sin
	// terminal (scripts, ensayos), el modo texto de siempre.
	if interactive {
		if *ifPending {
			return tui.RunPending(in)
		}
		return tui.Run(in)
	}
	if *ifPending {
		return nil
	}

	switch {
	case *previewSession:
		fmt.Fprintf(in.Out, "Cambio de sesión propuesto para %s\n", destination)
		stage, err := in.PlanStage("session")
		if err != nil {
			return err
		}
		stage.Show(in.Out)
		return nil
	case !*apply && !*activate && manifest == nil:
		installer.CheckStatus(repo, home).Print(in.Out)
		fmt.Fprintf(in.Out, "\nCambios propuestos para %s\n", destination)
		stage, err := in.PlanStage("profile")
		if err != nil {
			return err
		}
		stage.Show(in.Out)
		return nil
	}

	unlock, err := in.Lock()
	if err != nil {
		return err
	}
	defer unlock()
	switch {
	case manifest != nil:
		return in.Restore(backup, manifest)
	case *activate:
		if err := in.CheckSessionReady(); err != nil {
			return err
		}
		stage, err := in.PlanStage("session")
		if err != nil {
			return err
		}
		_, err = in.ApplyStage(stage)
		return err
	default:
		installer.CheckStatus(repo, home).Print(in.Out)
		stage, err := in.PlanStage("profile")
		if err != nil {
			return err
		}
		_, err = in.ApplyStage(stage)
		return err
	}
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
