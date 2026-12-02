package installer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Check es una comprobación de nndsk doctor. Hint dice cómo arreglarla.
type Check struct {
	Name   string
	OK     bool
	Skip   bool // no aplica en este contexto (por ejemplo, fuera de la sesión)
	Detail string
	Hint   string
}

// Doctor revisa el equipo sin cambiar nada.
func (in *Installer) Doctor() []Check {
	status := CheckStatus(in.Repo, in.Home)
	var checks []Check

	if len(status.Missing) == 0 {
		checks = append(checks, Check{Name: "Paquetes", OK: true, Detail: "todos instalados"})
	} else {
		checks = append(checks, Check{Name: "Paquetes", Detail: fmt.Sprintf("faltan %d: %s", len(status.Missing), strings.Join(status.Missing, " ")),
			Hint: "sudo pacman -S --needed " + strings.Join(status.Missing, " ")})
	}

	switch {
	case !status.QuickshellExists:
		checks = append(checks, Check{Name: "Quickshell", Detail: "no está instalado", Hint: "sudo pacman -S quickshell"})
	case status.QuickshellOK:
		checks = append(checks, Check{Name: "Quickshell", OK: true, Detail: "compilado para Qt " + status.QtVersion})
	default:
		checks = append(checks, Check{Name: "Quickshell", Detail: fmt.Sprintf("compilado para Qt %s; el sistema tiene Qt %s",
			strings.Join(status.QuickshellBuilt, ", "), status.QtVersion),
			Hint: in.Repo + "/packages/rebuild-quickshell"})
	}

	if marker := vulkanMarker(in.Home); fileExists(marker) {
		checks = append(checks, Check{Name: "Gráficos del shell", Detail: "Quickshell falló con Vulkan y usa OpenGL (unos 50 MB más de RAM)",
			Hint: "rm " + marker + " && systemctl --user restart " + ShellUnit})
	}

	switch status.HyprGlass {
	case "ok":
		checks = append(checks, Check{Name: "HyprGlass", OK: true, Detail: "compilado para Hyprland " + status.HyprlandVersion})
	case "mismatch":
		checks = append(checks, Check{Name: "HyprGlass", Detail: fmt.Sprintf("compilado para Hyprland %s; el sistema tiene %s (se usa Kawase)",
			status.HyprGlassBuilt, status.HyprlandVersion), Hint: in.Repo + "/packages/build-hyprglass"})
	default:
		checks = append(checks, Check{Name: "HyprGlass", OK: true, Skip: true, Detail: "no instalado; el vidrio usa Kawase"})
	}

	if len(status.LoginSteps) == 0 {
		checks = append(checks, Check{Name: "Login", OK: true, Detail: "pantalla de login del perfil (greetd)"})
	} else {
		checks = append(checks, Check{Name: "Login", Detail: "el login del perfil no está instalado o cambió", Hint: in.Command + " --setup-login"})
	}

	for _, stage := range []struct{ name, label, fix string }{
		{"profile", "Perfil", "--apply"}, {"session", "Sesión", "--activate"},
	} {
		plan, err := in.PlanStage(stage.name)
		switch {
		case err != nil:
			checks = append(checks, Check{Name: stage.label, Detail: firstLine(err.Error())})
		case plan.Empty():
			checks = append(checks, Check{Name: stage.label, OK: true, Detail: "al día"})
		default:
			hint := in.Command + " " + stage.fix
			if !in.live() {
				hint += " --destination " + in.Destination
			}
			checks = append(checks, Check{Name: stage.label, Detail: "hay cambios sin aplicar", Hint: hint})
		}
	}

	// Lo siguiente solo tiene sentido dentro de la sesión gráfica del equipo.
	inSession := in.live() && os.Getenv("WAYLAND_DISPLAY") != ""
	if !inSession {
		checks = append(checks, Check{Name: "Sesión en curso", OK: true, Skip: true, Detail: "no se revisa fuera de la sesión gráfica"})
		return checks
	}

	var stopped []string
	units := append(append([]string{}, SessionUnits...), ProfileUnits...)
	running := 0
	for _, unit := range units {
		if unitActive(unit) {
			running++
			continue
		}
		// La bandeja de X11 solo arranca con el nndsk del paquete: sin él, no es un fallo.
		if unit == TrayUnit {
			if _, err := os.Stat(SystemCommand); err != nil {
				continue
			}
		}
		stopped = append(stopped, strings.TrimSuffix(unit, ".service"))
	}
	if len(stopped) == 0 {
		checks = append(checks, Check{Name: "Servicios", OK: true, Detail: fmt.Sprintf("las %d unidades de la sesión en marcha", running)})
	} else {
		checks = append(checks, Check{Name: "Servicios", Detail: "detenidos: " + strings.Join(stopped, ", "),
			Hint: "journalctl --user -b -u " + stopped[0]})
	}

	owner := ""
	if output, err := exec.Command("busctl", "--user", "status", "org.freedesktop.Notifications").Output(); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			if value, found := strings.CutPrefix(line, "Comm="); found {
				owner = value
			}
		}
	}
	switch owner {
	case "quickshell":
		checks = append(checks, Check{Name: "Notificaciones", OK: true, Detail: "Quickshell es el único dueño"})
	case "":
		checks = append(checks, Check{Name: "Notificaciones", Detail: "nadie atiende las notificaciones",
			Hint: "systemctl --user restart " + ShellUnit})
	default:
		checks = append(checks, Check{Name: "Notificaciones", Detail: "las atiende " + owner + ", no Quickshell",
			Hint: "cierra " + owner + " y reinicia " + ShellUnit})
	}

	if exec.Command("pgrep", "-x", "noctalia").Run() == nil {
		checks = append(checks, Check{Name: "Noctalia", Detail: "sigue en marcha junto al shell del perfil", Hint: "pkill -x noctalia"})
	} else {
		checks = append(checks, Check{Name: "Noctalia", OK: true, Detail: "no está en marcha"})
	}

	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		output, err := exec.Command("hyprctl", "configerrors").Output()
		if errorsText := strings.TrimSpace(string(output)); err == nil && errorsText == "" {
			checks = append(checks, Check{Name: "Hyprland", OK: true, Detail: "configuración sin errores"})
		} else {
			checks = append(checks, Check{Name: "Hyprland", Detail: firstLine(errorsText), Hint: "hyprctl configerrors"})
		}
	}
	return checks
}

// vulkanMarker es la marca que deja nndsk-shell cuando Quickshell no arrancó
// con Vulkan: mientras exista, el shell usa el backend por defecto.
func vulkanMarker(home string) string {
	state := os.Getenv("XDG_STATE_HOME")
	if state == "" {
		state = filepath.Join(home, ".local/state")
	}
	return filepath.Join(state, "nndsk/no-vulkan")
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func firstLine(text string) string {
	return strings.SplitN(strings.TrimSpace(text), "\n", 2)[0]
}
