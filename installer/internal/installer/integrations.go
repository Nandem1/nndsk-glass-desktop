package installer

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Integration recibe el contenido actual de un archivo del usuario (nil si no
// existe) y devuelve el deseado. Aplicarla dos veces no cambia el resultado.
type Integration func(current *string) string

// DefaultWallpaper es el fondo inicial del perfil, relativo a la carpeta
// personal. chezmoi lo crea solo si falta (create_wallpaper.jpg).
const DefaultWallpaper = "Pictures/Wallpapers/wallpaper.jpg"

func text(current *string) string {
	if current == nil {
		return ""
	}
	return *current
}

// WithLine añade una línea al final si aún no está, separada por una línea en blanco.
func WithLine(line string) Integration {
	return func(current *string) string {
		value := text(current)
		lines := strings.Split(strings.TrimSuffix(value, "\n"), "\n")
		if value == "" {
			lines = nil
		}
		for _, entry := range lines {
			if strings.TrimSpace(entry) == line {
				return value
			}
		}
		if len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) != "" {
			lines = append(lines, "")
		}
		return strings.Join(append(lines, line), "\n") + "\n"
	}
}

// ObsoleteFiles son archivos que dejaron la plantilla de CachyOS y el escritorio
// Noctalia y que el perfil ya no carga: los módulos de Hyprland que reemplazan
// los minimal-* y los temas GTK de Noctalia, cuyas importaciones retira GtkCSS.
var ObsoleteFiles = []string{
	".config/hypr/config/animations.lua",
	".config/hypr/config/autostart.lua",
	".config/hypr/config/binds.lua",
	".config/hypr/config/colors.lua",
	".config/hypr/config/decorations.lua",
	".config/hypr/config/environment.lua",
	".config/hypr/config/inputs.lua",
	".config/hypr/config/misc.lua",
	".config/hypr/config/variables.lua",
	".config/hypr/config/windowrules.lua",
	".config/hypr/config/workspaces.lua",
	".config/hypr/config/minimal-launcher.lua", // reunidos en minimal-glass.lua
	".config/hypr/config/minimal-notifications.lua",
	".config/hypr/config/minimal-volume.lua",
	".config/gtk-3.0/noctalia.css",
	".config/gtk-3.0/noctalia-extensions.css",
	".config/gtk-4.0/noctalia.css",
	".config/gtk-4.0/noctalia-extensions.css",
}

var noctaliaImport = regexp.MustCompile(`(?m)^\s*@import\s+url\(["']?noctalia[^)]*\)\s*;\s*$\n?`)
var blankRuns = regexp.MustCompile(`\n{3,}`)

// GtkCSS deja en gtk.css las importaciones del perfil y retira las de
// Noctalia, que ya no existe; lo demás del usuario se conserva.
func GtkCSS(lines ...string) Integration {
	return func(current *string) string {
		value := noctaliaImport.ReplaceAllString(text(current), "")
		value = strings.TrimLeft(blankRuns.ReplaceAllString(value, "\n\n"), "\n")
		return WithLines(lines...)(&value)
	}
}

// WithLines aplica WithLine a cada línea, en orden.
func WithLines(lines ...string) Integration {
	return func(current *string) string {
		value := text(current)
		for _, line := range lines {
			value = WithLine(line)(&value)
		}
		return value
	}
}

// FolderHandler hace de Nautilus el gestor de carpetas en mimeapps.list.
func FolderHandler(current *string) string {
	const entry = "inode/directory=org.gnome.Nautilus.desktop"
	value := text(current)
	var lines []string
	if value != "" {
		lines = strings.Split(strings.TrimSuffix(value, "\n"), "\n")
	}
	start := -1
	for index, line := range lines {
		if line == "[Default Applications]" {
			start = index
			break
		}
	}
	if start < 0 {
		return WithLine("[Default Applications]\n" + entry)(current)
	}
	end := len(lines)
	for index := start + 1; index < len(lines); index++ {
		if strings.HasPrefix(lines[index], "[") {
			end = index
			break
		}
	}
	for index := start + 1; index < end; index++ {
		if strings.TrimSpace(strings.SplitN(lines[index], "=", 2)[0]) == "inode/directory" {
			lines[index] = entry
			return strings.Join(lines, "\n") + "\n"
		}
	}
	lines = append(lines[:start+1], append([]string{entry}, lines[start+1:]...)...)
	return strings.Join(lines, "\n") + "\n"
}

var splashLine = regexp.MustCompile(`(?m)^\s*splash\s*=`)

// HyprpaperConf: el fondo es del usuario; solo se crea si falta, con el fondo
// del perfil en la carpeta personal, y se le quita el texto de bienvenida.
func HyprpaperConf(home string) Integration {
	return func(current *string) string {
		return hyprpaperConf(current, filepath.Join(home, DefaultWallpaper))
	}
}

func hyprpaperConf(current *string, wallpaper string) string {
	if current == nil {
		return "splash = false\n\n# Fondo inicial; el selector (Super+Shift+W) lo cambia.\n" +
			"wallpaper {\n    monitor =\n    path = " + wallpaper + "\n    fit_mode = cover\n}\n"
	}
	if splashLine.MatchString(*current) {
		return *current
	}
	return "splash = false\n" + *current
}

// Monitor de la sesión de Hyprland en curso.
type Monitor struct {
	Name     string `json:"name"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Disabled bool   `json:"disabled"`
}

// DetectedMonitors lee los monitores de Hyprland, de izquierda a derecha.
func DetectedMonitors() []Monitor {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return nil
	}
	if _, err := exec.LookPath("hyprctl"); err != nil {
		return nil
	}
	output, err := exec.Command("hyprctl", "-j", "monitors").Output()
	if err != nil {
		return nil
	}
	var all []Monitor
	if json.Unmarshal(output, &all) != nil {
		return nil
	}
	var monitors []Monitor
	for _, monitor := range all {
		if !monitor.Disabled {
			monitors = append(monitors, monitor)
		}
	}
	sort.Slice(monitors, func(i, j int) bool {
		if monitors[i].X == monitors[j].X {
			return monitors[i].Y < monitors[j].Y
		}
		return monitors[i].X < monitors[j].X
	})
	return monitors
}

// LocalMonitors crea config/local.lua solo si falta: es del equipo.
func LocalMonitors(monitors []Monitor) Integration {
	return func(current *string) string {
		if current != nil {
			return *current
		}
		lines := []string{
			"-- Ajustes de este equipo. El perfil crea este archivo si falta y nunca lo",
			"-- sobrescribe. Aquí va la distribución de monitores: nombre (hyprctl",
			"-- monitors), modo y posición. Los espacios se reparten de izquierda a derecha.",
			"",
		}
		if len(monitors) == 0 {
			lines = append(lines, `-- hl.monitor({ output = "DP-1", mode = "preferred", position = "0x0", scale = "auto" })`)
		}
		for _, monitor := range monitors {
			lines = append(lines, fmt.Sprintf(`hl.monitor({ output = "%s", mode = "preferred", position = "%dx%d", scale = "auto" })`,
				monitor.Name, monitor.X, monitor.Y))
		}
		return strings.Join(lines, "\n") + "\n"
	}
}

// NamedIntegration conserva el orden de aplicación.
type NamedIntegration struct {
	Path      string
	Integrate Integration
}

// ProfileIntegrations son los archivos del usuario que edita la etapa del perfil.
func ProfileIntegrations(monitors []Monitor, home string) []NamedIntegration {
	return []NamedIntegration{
		{".config/gtk-4.0/gtk.css", GtkCSS(`@import url("nndsk-graphite.css");`, `@import url("nndsk-nautilus.css");`)},
		{".config/gtk-3.0/gtk.css", GtkCSS(`@import url("nndsk-graphite.css");`)},
		{".config/kitty/kitty.conf", WithLine("include nndsk-graphite.conf")},
		{".config/mimeapps.list", FolderHandler},
		{".config/hypr/hyprpaper.conf", HyprpaperConf(home)},
		{".config/hypr/config/local.lua", LocalMonitors(monitors)},
	}
}
