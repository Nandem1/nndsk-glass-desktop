package installer

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Recompilaciones de "Instalar todo": Quickshell contra el Qt instalado y
// HyprGlass contra el Hyprland instalado. Se deciden al ejecutarse, porque en un
// equipo nuevo recién entonces están instalados. Usan sudo -n: la interfaz pide
// la contraseña al principio y la mantiene vigente.

var pacmanUpgrade = regexp.MustCompile(`(?m)^\s*sudo pacman -U (\S+)\s*$`)

// installBuildTools instala lo que falte de packages/build.txt, como dependencias.
func (in *Installer) installBuildTools() error {
	var missing []string
	for _, pkg := range ReadManifest(in.Repo, "build.txt") {
		if InstalledVersion(pkg) == "" {
			missing = append(missing, pkg)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	in.Progress.Phase("Instalando herramientas de compilación")
	fmt.Fprintln(in.Out, "Herramientas de compilación: "+strings.Join(missing, " "))
	_, err := in.runStreaming(exec.Command("sudo", append([]string{"-n", "pacman", "-S", "--needed", "--noconfirm", "--asdeps"}, missing...)...))
	return err
}

// EnsureQuickshell recompila e instala Quickshell si no coincide con el Qt.
func (in *Installer) EnsureQuickshell() (string, error) {
	status := CheckStatus(in.Repo, in.Home)
	if status.QuickshellOK {
		return "ya coincide con Qt " + status.QtVersion, nil
	}
	if !status.QuickshellExists {
		return "", errors.New("Quickshell no está instalado: revisa el paso de paquetes.")
	}
	if err := in.installBuildTools(); err != nil {
		return "", err
	}
	work := filepath.Join(in.StateDir, "compilar")
	if err := os.MkdirAll(work, 0o700); err != nil {
		return "", err
	}
	in.Progress.Phase("Descargando y compilando Quickshell")
	command := exec.Command(filepath.Join(in.Repo, "packages/rebuild-quickshell"), filepath.Join(work, "quickshell"))
	output, err := in.runStreaming(command)
	if err != nil {
		return "", fmt.Errorf("no se pudo compilar Quickshell: %w", err)
	}
	match := pacmanUpgrade.FindSubmatch(output)
	if match == nil {
		return "", errors.New("rebuild-quickshell no indicó el paquete compilado")
	}
	in.Progress.Phase("Instalando el paquete compilado")
	if _, err := in.runStreaming(exec.Command("sudo", "-n", "pacman", "-U", "--noconfirm", string(match[1]))); err != nil {
		return "", err
	}
	if status := CheckStatus(in.Repo, in.Home); !status.QuickshellOK {
		return "", errors.New("Quickshell se recompiló, pero sigue sin coincidir con Qt " + status.QtVersion)
	}
	return "recompilado para Qt " + status.QtVersion, nil
}

// EnsureHyprGlass compila HyprGlass si falta o es de otra versión de Hyprland.
// Sin él, las superficies flotantes usan Kawase: el error no es grave.
func (in *Installer) EnsureHyprGlass() (string, error) {
	status := CheckStatus(in.Repo, in.Home)
	if status.HyprGlass == "ok" {
		return "ya coincide con Hyprland " + status.HyprlandVersion, nil
	}
	if err := in.installBuildTools(); err != nil {
		return "", err
	}
	work := filepath.Join(in.StateDir, "compilar")
	if err := os.MkdirAll(work, 0o700); err != nil {
		return "", err
	}
	in.Progress.Phase("Descargando y compilando HyprGlass")
	command := exec.Command(filepath.Join(in.Repo, "packages/build-hyprglass"), filepath.Join(work, "hyprglass"))
	if _, err := in.runStreaming(command); err != nil {
		return "", err
	}
	return "compilado para Hyprland " + CheckStatus(in.Repo, in.Home).HyprlandVersion, nil
}

// InstallPackages actualiza el sistema e instala los paquetes que faltan, en
// segundo plano y con progreso. Con -Syu y no -S: en Arch, instalar sobre una
// base sin actualizar deja el sistema a medio actualizar (por ejemplo, un
// Quickshell compilado para otro Qt). Usa sudo -n: la interfaz ya pidió la
// contraseña.
func (in *Installer) InstallPackages(packages []string) (string, error) {
	in.Progress.Phase(fmt.Sprintf("Actualizando el sistema e instalando %d paquetes", len(packages)))
	args := append([]string{"-n", "pacman", "-Syu", "--needed", "--noconfirm"}, packages...)
	if _, err := in.runStreaming(exec.Command("sudo", args...)); err != nil {
		return "", err
	}
	if missing := CheckStatus(in.Repo, in.Home).Missing; len(missing) > 0 {
		return "", fmt.Errorf("pacman terminó, pero faltan: %s", strings.Join(missing, " "))
	}
	return fmt.Sprintf("%d instalados", len(packages)), nil
}
