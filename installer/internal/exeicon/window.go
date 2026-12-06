package exeicon

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Sources son los sitios donde se busca el icono de una ventana. Se pasan en vez
// de leerse del entorno para poder probarlo con un /proc y unas carpetas de mentira.
type Sources struct {
	Proc      string   // normalmente /proc
	DataDirs  []string // XDG_DATA_HOME y XDG_DATA_DIRS: donde está icons/hicolor
	SteamDirs []string // carpetas de Steam, con appcache/librarycache
	Cache     string   // donde se guardan los iconos sacados de los .exe
}

// Cuántos procesos se miran como mucho bajo una ventana.
const maxProcesses = 512

var (
	steamApp  = regexp.MustCompile(`^[1-9][0-9]*$`)
	steamIcon = regexp.MustCompile(`^[0-9a-f]{40}\.jpg$`)
)

// ForWindow devuelve el icono de la app que corre bajo el proceso pid de una
// ventana que no tiene icono en el tema. Muchas ventanas no dicen qué app son:
// gamescope, Wine o un lanzador envuelven al juego, que corre en un proceso hijo.
// Por eso se miran el proceso y sus descendientes, y en este orden:
//
//  1. Un juego de Steam (SteamAppId en el entorno): su icono steam_icon_<id> del tema.
//  2. Un programa de Windows: el icono de su .exe.
//  3. El juego de Steam sin acceso directo: el icono de la caché de la biblioteca.
func ForWindow(pid int, sources Sources) (string, error) {
	processes := tree(sources.Proc, pid)
	if len(processes) == 0 {
		return "", errors.New("el proceso no existe")
	}
	app := ""
	for _, process := range processes {
		if app = steamAppOf(sources.Proc, process); app != "" {
			break
		}
	}
	if app != "" {
		if path := themeIcon(sources.DataDirs, "steam_icon_"+app); path != "" {
			return path, nil
		}
	}
	for _, process := range processes {
		if path, err := forProcess(sources.Proc, process, sources.Cache); err == nil {
			return path, nil
		}
	}
	if app != "" {
		if path := libraryIcon(sources.SteamDirs, app); path != "" {
			return path, nil
		}
	}
	return "", errors.New("la ventana no tiene icono conocido")
}

// tree devuelve pid y sus descendientes, de padres a hijos.
func tree(proc string, pid int) []int {
	if _, err := os.Stat(filepath.Join(proc, strconv.Itoa(pid))); err != nil {
		return nil
	}
	entries, err := os.ReadDir(proc)
	if err != nil {
		return []int{pid}
	}
	children := map[int][]int{}
	for _, entry := range entries {
		child, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		if parent := parentOf(proc, child); parent > 0 {
			children[parent] = append(children[parent], child)
		}
	}
	result := []int{pid}
	for next := 0; next < len(result) && len(result) < maxProcesses; next++ {
		result = append(result, children[result[next]]...)
	}
	if len(result) > maxProcesses {
		result = result[:maxProcesses]
	}
	return result
}

// parentOf lee el padre de /proc/pid/stat. El nombre del proceso va entre
// paréntesis y puede llevar espacios o paréntesis: se corta tras el último «)».
func parentOf(proc string, pid int) int {
	stat, err := os.ReadFile(filepath.Join(proc, strconv.Itoa(pid), "stat"))
	if err != nil {
		return 0
	}
	end := strings.LastIndexByte(string(stat), ')')
	if end < 0 {
		return 0
	}
	fields := strings.Fields(string(stat[end+1:]))
	if len(fields) < 2 {
		return 0
	}
	parent, _ := strconv.Atoi(fields[1])
	return parent
}

// environment lee el entorno de un proceso (vacío si no se puede).
func environment(proc string, pid int) map[string]string {
	data, err := os.ReadFile(filepath.Join(proc, strconv.Itoa(pid), "environ"))
	values := map[string]string{}
	if err != nil {
		return values
	}
	for _, entry := range strings.Split(string(data), "\x00") {
		if key, value, found := strings.Cut(entry, "="); found {
			values[key] = value
		}
	}
	return values
}

// steamAppOf devuelve el número del juego de Steam del proceso, o "". El 0 es el
// del propio cliente de Steam.
func steamAppOf(proc string, pid int) string {
	env := environment(proc, pid)
	for _, key := range []string{"SteamAppId", "SteamGameId"} {
		if steamApp.MatchString(env[key]) {
			return env[key]
		}
	}
	return ""
}

// themeIcon busca name.png en el tema hicolor y devuelve el de mayor tamaño.
func themeIcon(dataDirs []string, name string) string {
	best, bestSize := "", 0
	for _, dir := range dataDirs {
		matches, _ := filepath.Glob(filepath.Join(dir, "icons/hicolor/*/apps", name+".png"))
		for _, match := range matches {
			size, _ := strconv.Atoi(strings.SplitN(filepath.Base(filepath.Dir(filepath.Dir(match))), "x", 2)[0])
			if best == "" || size > bestSize {
				best, bestSize = match, size
			}
		}
	}
	return best
}

// libraryIcon devuelve el icono del juego de la caché de la biblioteca de Steam:
// en librarycache/<id>/ es el .jpg cuyo nombre es un hash (los demás son portadas).
func libraryIcon(steamDirs []string, app string) string {
	for _, dir := range steamDirs {
		entries, err := os.ReadDir(filepath.Join(dir, "appcache/librarycache", app))
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() && steamIcon.MatchString(entry.Name()) {
				return filepath.Join(dir, "appcache/librarycache", app, entry.Name())
			}
		}
	}
	return ""
}
