package installer

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// InstalledVersion devuelve la versión instalada de un paquete sin el pkgrel,
// o "" si no está instalado.
func InstalledVersion(pkg string) string {
	output, err := exec.Command("pacman", "-Q", "--", pkg).Output()
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(output))
	if len(fields) < 2 {
		return ""
	}
	return strings.SplitN(fields[1], "-", 2)[0]
}

// ReadManifest lee una lista de packages/ sin comentarios ni líneas vacías.
func ReadManifest(repo, name string) []string {
	data, err := os.ReadFile(filepath.Join(repo, "packages", name))
	if err != nil {
		return nil
	}
	var packages []string
	for _, line := range strings.Split(string(data), "\n") {
		if entry := strings.TrimSpace(strings.SplitN(line, "#", 2)[0]); entry != "" {
			packages = append(packages, entry)
		}
	}
	return packages
}

// Status reúne lo que el perfil necesita del sistema.
type Status struct {
	Missing          []string // de required.txt y apps.txt
	MissingOptional  []string
	QtVersion        string
	QuickshellBuilt  []string // versiones de Qt con las que se compiló Quickshell
	QuickshellOK     bool
	QuickshellExists bool
	HyprGlass        string // "missing", "ok" o "mismatch"
	HyprGlassBuilt   string
	HyprlandVersion  string
	LoginSteps       []string // comandos con sudo que faltan para el login
}

var qtVersionInBinary = regexp.MustCompile(`\x00(6\.\d+\.\d+)\x00`)

func CheckStatus(repo, home string) Status {
	var status Status
	for _, pkg := range append(ReadManifest(repo, "required.txt"), ReadManifest(repo, "apps.txt")...) {
		if InstalledVersion(pkg) == "" {
			status.Missing = append(status.Missing, pkg)
		}
	}
	for _, pkg := range ReadManifest(repo, "optional.txt") {
		if InstalledVersion(pkg) == "" {
			status.MissingOptional = append(status.MissingOptional, pkg)
		}
	}

	// Quickshell guarda en su ejecutable la versión de Qt con la que se compiló.
	status.QtVersion = InstalledVersion("qt6-base")
	if data, err := os.ReadFile("/usr/bin/quickshell"); err == nil && status.QtVersion != "" {
		status.QuickshellExists = true
		seen := map[string]bool{}
		for _, match := range qtVersionInBinary.FindAllSubmatch(data, -1) {
			seen[string(match[1])] = true
		}
		for version := range seen {
			status.QuickshellBuilt = append(status.QuickshellBuilt, version)
		}
		sort.Strings(status.QuickshellBuilt)
		status.QuickshellOK = seen[status.QtVersion]
	}

	// HyprGlass: compilado para una versión concreta de Hyprland.
	status.HyprGlass = "missing"
	if output, err := exec.Command("pacman", "-Q", "hyprland").Output(); err == nil {
		if fields := strings.Fields(string(output)); len(fields) > 1 {
			status.HyprlandVersion = fields[1]
		}
	}
	stamp := filepath.Join(home, ".local/lib/nndsk/hyprglass.hyprland-version")
	if data, err := os.ReadFile(stamp); err == nil && status.HyprlandVersion != "" {
		if _, err := os.Stat(filepath.Join(filepath.Dir(stamp), "hyprglass.so")); err == nil {
			status.HyprGlassBuilt = strings.TrimSpace(string(data))
			status.HyprGlass = "mismatch"
			if status.HyprGlassBuilt == status.HyprlandVersion {
				status.HyprGlass = "ok"
			}
		}
	}

	// Login del perfil: greetd apuntando a GreeterDir, habilitado, y los archivos
	// del login en su sitio. Requiere sudo: solo se informa.
	wanted, _ := os.ReadFile(filepath.Join(repo, "system/etc/greetd/config.toml"))
	current, err := os.ReadFile("/etc/greetd/config.toml")
	enabled, _ := exec.Command("systemctl", "is-enabled", "greetd.service").Output()
	_, greeter := os.Stat(filepath.Join(GreeterDir, "shell/greeter.qml"))
	// Con el paquete instalado, también el vigilante que lo mantiene al día.
	watching := true
	if _, err := os.Stat(SystemCommand); err == nil {
		output, _ := exec.Command("systemctl", "is-enabled", SyncUnit+".path").Output()
		watching = strings.TrimSpace(string(output)) == "enabled"
	}
	if err != nil || string(current) != string(wanted) || strings.TrimSpace(string(enabled)) != "enabled" || greeter != nil || !watching ||
		!greeterFilesCurrent(repo, GreeterDir) {
		status.LoginSteps = append(status.LoginSteps, "nndsk --setup-login")
	}
	return status
}

// Print escribe el estado en texto (modo --preview y sin terminal).
func (s Status) Print(out io.Writer) {
	fmt.Fprintln(out, "Paquetes del perfil aún por instalar:")
	if len(s.Missing) == 0 {
		fmt.Fprintln(out, "  Ninguno")
	}
	for _, pkg := range s.Missing {
		fmt.Fprintln(out, "  "+pkg)
	}
	if len(s.Missing) > 0 {
		fmt.Fprintln(out, "  Instálalos con: sudo pacman -S --needed "+strings.Join(s.Missing, " "))
	}
	if len(s.MissingOptional) > 0 {
		fmt.Fprintln(out, "Opcionales sin instalar: "+strings.Join(s.MissingOptional, " "))
	}
	if s.QuickshellExists {
		if s.QuickshellOK {
			fmt.Fprintf(out, "Quickshell compilado para Qt %s, la versión instalada.\n", s.QtVersion)
		} else {
			built := strings.Join(s.QuickshellBuilt, ", ")
			if built == "" {
				built = "desconocido"
			}
			fmt.Fprintf(out, "AVISO: Quickshell se compiló con Qt %s y el sistema tiene Qt %s. Recompílalo con "+
				"packages/rebuild-quickshell antes de usarlo como shell habitual.\n", built, s.QtVersion)
		}
	}
	switch s.HyprGlass {
	case "ok":
		fmt.Fprintf(out, "HyprGlass compilado para Hyprland %s, la versión instalada.\n", s.HyprlandVersion)
	case "mismatch":
		fmt.Fprintf(out, "AVISO: HyprGlass se compiló para Hyprland %s y el sistema tiene %s. Hyprland lo "+
			"rechazará y se usará Kawase hasta recompilarlo con packages/build-hyprglass.\n", s.HyprGlassBuilt, s.HyprlandVersion)
	default:
		fmt.Fprintln(out, "HyprGlass no está instalado. Las superficies flotantes usan Kawase.")
	}
	if len(s.LoginSteps) > 0 {
		fmt.Fprintln(out, "Sistema: el login del perfil aún no está listo:")
		for _, step := range s.LoginSteps {
			fmt.Fprintln(out, "  "+step)
		}
	} else {
		fmt.Fprintln(out, "Sistema: login del perfil (greetd) listo.")
	}
}

// greeterFilesCurrent dice si la sesión y el Hyprland del login instalados en
// dir son los del perfil (repo): tras actualizar nndsk cambian sin que cambie
// nada de la cuenta del usuario, así que el vigilante no los reinstala solo.
func greeterFilesCurrent(repo, dir string) bool {
	for _, name := range []string{"session", "hyprland.lua"} {
		wanted, err := os.ReadFile(filepath.Join(repo, "system/nndsk-greeter", name))
		if err != nil {
			return true // sin el perfil a mano no hay con qué comparar
		}
		installed, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(installed, wanted) {
			return false
		}
	}
	return true
}
