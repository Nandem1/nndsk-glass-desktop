package installer

// Recargas tras aplicar una etapa: unidades de usuario, la bandeja de X11, el
// shell (Quickshell) y Hyprland. Ninguna cierra apps abiertas.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func (in *Installer) reloadUserUnits(stage string) error {
	if stage == "session" && in.live() {
		if err := userctl("daemon-reload"); err != nil {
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
	pid := unitProperty(TrayUnit, "MainPID")
	target, err := os.Readlink("/proc/" + pid + "/exe")
	if err != nil || !strings.HasSuffix(target, " (deleted)") {
		return
	}
	if userctl("restart", TrayUnit) == nil {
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
	if !unitEnabled(TrayUnit) {
		return
	}
	if unitActive(TrayUnit) {
		in.restartStaleTray()
		return
	}
	if userctl("start", TrayUnit) == nil {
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

const shellFiles = ".config/quickshell/minimal-desktop/"

// shellIPC llama a una función del shell en marcha. Quickshell sale con 0 aunque
// no la atienda («Not ready to accept queries yet», por ejemplo con el recuadro
// de error de una recarga abierto): solo cuenta si además no responde nada.
func (in *Installer) shellIPC(function string) bool {
	output, err := exec.Command("quickshell", "--path", filepath.Join(in.Destination, shellFiles),
		"ipc", "call", "shell", function).CombinedOutput()
	return ipcAccepted(output, err)
}

func ipcAccepted(output []byte, err error) bool {
	return err == nil && len(bytes.TrimSpace(output)) == 0
}

// holdQuickshell pausa la recarga automática antes de escribir archivos del shell.
// Quickshell recarga al cambiar cada archivo y chezmoi los escribe de uno en uno:
// sin la pausa carga una mezcla de nuevos y viejos (un componente que aún no
// existe) y falla. La vigilancia vuelve sola con la siguiente recarga.
func (in *Installer) holdQuickshell(paths []string) bool {
	if !in.live() || !unitActive(ShellUnit) {
		return false
	}
	for _, path := range paths {
		if strings.HasPrefix(path, shellFiles) {
			return in.shellIPC("hold")
		}
	}
	return false
}

// reloadQuickshell pide la recarga con todo ya escrito y la confirma en el registro.
func (in *Installer) reloadQuickshell(original, applied map[string]*Snapshot, held bool) {
	const profile = shellFiles
	// Si cambió el servicio del shell (su entorno, por ejemplo), recargar el QML
	// no basta: el proceso conserva el entorno viejo. Se reinicia el servicio;
	// las apps abiertas son unidades propias (uwsm app) y siguen abiertas.
	if in.live() && changedUnder(".config/systemd/user/"+ShellUnit, original, applied) &&
		unitActive(ShellUnit) {
		userctl("daemon-reload")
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
	if !unitActive(ShellUnit) {
		return // El shell del perfil no está en marcha: nada que recargar.
	}
	// Con la vigilancia en pausa (holdQuickshell) no hubo recargas a medias y se pide
	// una ya. Sin ella (un shell anterior), se deja terminar la recarga automática
	// que pueda estar en curso, que quizá leyó una mezcla de archivos, y se pide otra.
	if !held {
		time.Sleep(750 * time.Millisecond)
	}
	// Esta hora no se mueve aunque se pida otra recarga: si no, una recarga correcta
	// registrada entre dos peticiones quedaría fuera de la búsqueda siguiente.
	since := fmt.Sprintf("@%.6f", float64(time.Now().UnixMicro())/1e6)
	for attempt := 0; attempt < 10; attempt++ {
		if attempt%3 == 0 && !in.shellIPC("reload") {
			touch(entry) // sin IPC, Quickshell recarga al cambiar shell.qml
		}
		time.Sleep(750 * time.Millisecond)
		log, _ := exec.Command("journalctl", "--user", "-u", ShellUnit, "--since", since,
			"-o", "cat", "--no-pager").Output()
		if bytes.Contains(log, []byte("Configuration Loaded")) {
			fmt.Fprintln(in.Out, "Quickshell recargó la configuración.")
			return
		}
	}
	// Sigue sin cargar: se muestra la causa que dejó Quickshell.
	if log, _ := exec.Command("journalctl", "--user", "-u", ShellUnit, "--since", "-1min",
		"-o", "cat", "--no-pager").Output(); len(log) > 0 {
		for _, line := range strings.Split(string(log), "\n") {
			if strings.Contains(line, "caused by") {
				fmt.Fprintln(in.Err, "  "+strings.TrimSpace(line))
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
	environment := userctlOutput("show-environment")
	values := map[string]string{}
	for _, line := range strings.Split(environment, "\n") {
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
	if err := userctl("restart", ShellUnit); err != nil {
		fmt.Fprintln(in.Err, "AVISO: no se pudo reiniciar el shell: systemctl --user restart "+ShellUnit)
		return false
	}
	for wait := 0; wait < 16; wait++ {
		time.Sleep(500 * time.Millisecond)
		restarts := unitProperty(ShellUnit, "NRestarts")
		if restarts != "0" {
			break // falló y systemd lo está reintentando
		}
		log, _ := exec.Command("journalctl", "--user", "-u", ShellUnit, "--since", since, "-o", "cat", "--no-pager").Output()
		if bytes.Contains(log, []byte("Configuration Loaded")) &&
			unitActive(ShellUnit) {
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
