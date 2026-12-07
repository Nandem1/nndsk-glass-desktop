package exeicon

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var windowsPath = regexp.MustCompile(`^[A-Za-z]:\\`)

// forProcess devuelve la ruta de un PNG con el icono del programa de Wine que
// corre en el proceso pid, extraído de su .exe y guardado en cacheDir (también se
// recuerda que no tiene icono, para no reintentarlo en cada ventana). Los programas
// del propio Wine (C:\windows\…) no cuentan: su icono no es el de la app.
func forProcess(proc string, pid int, cacheDir string) (string, error) {
	cmdline, err := os.ReadFile(filepath.Join(proc, strconv.Itoa(pid), "cmdline"))
	if err != nil {
		return "", err
	}
	var program string
	for _, arg := range strings.Split(strings.TrimRight(string(cmdline), "\x00"), "\x00") {
		if windowsPath.MatchString(arg) {
			program = arg
			break
		}
	}
	if program == "" {
		return "", errors.New("no es un programa de Windows")
	}
	if strings.HasPrefix(strings.ToLower(program), `c:\windows\`) {
		return "", errors.New("es un programa de Wine")
	}
	// Sin entorno legible (un juego con antitrampas, como Fortnite con EAC, no deja
	// leerlo) no hay prefijo: HostPath solo traduce entonces las rutas de Z:.
	host, err := HostPath(environment(proc, pid)["WINEPREFIX"], program)
	if err != nil {
		return "", err
	}
	return Cached(host, cacheDir)
}

// HostPath traduce una ruta de Windows del prefijo de Wine a la del equipo. Wine
// no distingue mayúsculas en los nombres: se resuelve componente a componente.
func HostPath(prefix, windows string) (string, error) {
	if !windowsPath.MatchString(windows) {
		return "", errors.New("ruta de Windows no válida")
	}
	letter := strings.ToLower(windows[:1])
	root := filepath.Join(prefix, "dosdevices", letter+":")
	if prefix == "" {
		// Sin prefijo, solo Z:, que en Wine y Proton es la raíz del sistema.
		if letter != "z" {
			return "", errors.New("sin prefijo de Wine")
		}
		root = "/"
	} else if target, err := filepath.EvalSymlinks(root); err == nil {
		root = target
	} else if letter == "c" {
		root = filepath.Join(prefix, "drive_c")
	} else if letter == "z" {
		root = "/"
	} else {
		return "", fmt.Errorf("la unidad %s: no existe en el prefijo", strings.ToUpper(letter))
	}
	current := root
	for _, part := range strings.Split(windows[3:], `\`) {
		if part == "" {
			continue
		}
		if part == ".." || part == "." {
			return "", errors.New("ruta con componentes relativos")
		}
		entries, err := os.ReadDir(current)
		if err != nil {
			return "", err
		}
		found := false
		for _, entry := range entries {
			if strings.EqualFold(entry.Name(), part) {
				current = filepath.Join(current, entry.Name())
				found = true
				break
			}
		}
		if !found {
			return "", fmt.Errorf("%s no existe", part)
		}
	}
	return current, nil
}

// Cached devuelve el PNG del icono de exe, sacándolo la primera vez. La clave
// incluye el tamaño y la fecha del archivo: si el programa se actualiza, se vuelve
// a extraer.
func Cached(exe, cacheDir string) (string, error) {
	info, err := os.Stat(exe)
	if err != nil {
		return "", err
	}
	sum := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%d", exe, info.Size(), info.ModTime().UnixNano())))
	key := filepath.Join(cacheDir, hex.EncodeToString(sum[:8]))
	if _, err := os.Stat(key + ".png"); err == nil {
		return key + ".png", nil
	}
	if _, err := os.Stat(key + ".none"); err == nil {
		return "", errors.New("el programa no tiene icono")
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", err
	}
	data, err := Extract(exe)
	if err != nil {
		os.WriteFile(key+".none", []byte(err.Error()), 0o644)
		return "", err
	}
	temporary, err := os.CreateTemp(cacheDir, ".icon-")
	if err != nil {
		return "", err
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return "", err
	}
	if err := temporary.Close(); err != nil {
		return "", err
	}
	return key + ".png", os.Rename(temporary.Name(), key+".png")
}
