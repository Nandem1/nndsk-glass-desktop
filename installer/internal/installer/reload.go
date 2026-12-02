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

// reloadQuickshell: Quickshell recarga al cambiar cada archivo y chezmoi los
// escribe de uno en uno; una recarga a mitad puede quedarse con la
// configuración anterior. Se toca shell.qml al final y se confirma en el registro.
func (in *Installer) reloadQuickshell(original, applied map[string]*Snapshot) {
	const profile = ".config/quickshell/minimal-desktop/"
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
	// Quickshell se recarga solo al cambiar cada archivo, y puede hacerlo a mitad
	// de la escritura, con una mezcla de archivos nuevos y viejos (por ejemplo, un
	// componente nuevo que aún no existe): esa recarga falla y no se repite sola.
	// Basta con una recarga que termine después del último archivo escrito: esta
	// función corre cuando ya está todo escrito, y esa hora no se mueve aunque se
	// pida otra recarga (si no, una recarga correcta registrada entre dos peticiones
	// quedaría fuera de la siguiente búsqueda y se daría por fallida).
	written := time.Now().Add(-time.Second)
	loaded := func() bool {
		log, _ := exec.Command("journalctl", "--user", "-u", ShellUnit, "--since",
			fmt.Sprintf("@%d", written.Unix()), "-o", "cat", "--no-pager").Output()
		return bytes.Contains(log, []byte("Configuration Loaded"))
	}
	confirmed := func() bool {
		if loaded() {
			fmt.Fprintln(in.Out, "Quickshell recargó la configuración.")
			return true
		}
		return false
	}
	for attempt := 0; attempt < 8; attempt++ {
		time.Sleep(750 * time.Millisecond)
		if confirmed() {
			return
		}
		if attempt%2 == 1 {
			// IPC del shell (shell reload); los shells anteriores solo atienden
			// un cambio en shell.qml.
			if exec.Command("quickshell", "--path", filepath.Join(in.Destination, profile),
				"ipc", "call", "shell", "reload").Run() != nil {
				touch(entry)
			}
		}
	}
	// La última petición también necesita su tiempo para terminar de cargar.
	time.Sleep(1500 * time.Millisecond)
	if confirmed() {
		return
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
