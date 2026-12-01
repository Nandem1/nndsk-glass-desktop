package installer

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ReleaseBase es de donde nndsk update descarga la última versión publicada:
// VERSION (la versión del paquete), SHA256SUMS y el paquete de pacman.
// NNDSK_RELEASES la cambia (para pruebas o una copia propia).
const ReleaseBase = "https://github.com/Nandem1/nndsk-glass-desktop/releases/latest/download/"

// PackageAsset es el nombre fijo del paquete en cada Release.
const PackageAsset = "nndsk-x86_64.pkg.tar.zst"

// Updater reúne lo que update necesita del sistema, para poder probarlo.
type Updater struct {
	Base      string
	Client    *http.Client
	Installed func() string           // versión instalada del paquete, "" si no lo está
	Compare   func(a, b string) int   // como vercmp: <0 si a es anterior a b
	Install   func(path string) error // instala el paquete descargado
	Out       io.Writer
}

// NewUpdater usa pacman, vercmp y sudo de verdad.
func NewUpdater(out io.Writer) *Updater {
	base := ReleaseBase
	if custom := os.Getenv("NNDSK_RELEASES"); custom != "" {
		base = strings.TrimSuffix(custom, "/") + "/"
	}
	return &Updater{
		Base:      base,
		Client:    &http.Client{Timeout: 2 * time.Minute},
		Installed: func() string { return installedFull("nndsk") },
		Compare:   vercmp,
		Install: func(path string) error {
			command := exec.Command("sudo", "pacman", "-U", "--noconfirm", path)
			command.Stdin, command.Stdout, command.Stderr = os.Stdin, out, out
			return command.Run()
		},
		Out: out,
	}
}

// installedFull devuelve la versión completa (con pkgrel) de un paquete instalado.
func installedFull(pkg string) string {
	output, err := exec.Command("pacman", "-Q", "--", pkg).Output()
	if err != nil {
		return ""
	}
	if fields := strings.Fields(string(output)); len(fields) == 2 {
		return fields[1]
	}
	return ""
}

func vercmp(a, b string) int {
	output, err := exec.Command("vercmp", a, b).Output()
	if err != nil {
		return 0
	}
	var result int
	fmt.Sscan(strings.TrimSpace(string(output)), &result)
	return result
}

func (u *Updater) fetch(name string, limit int64) ([]byte, error) {
	request, err := http.NewRequest(http.MethodGet, u.Base+name, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "nndsk-update")
	response, err := u.Client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("no se pudo descargar %s: %w", name, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("no se pudo descargar %s: %s", name, response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s es más grande de lo esperado", name)
	}
	return data, nil
}

// Latest devuelve la versión publicada más reciente.
func (u *Updater) Latest() (string, error) {
	data, err := u.fetch("VERSION", 256)
	if err != nil {
		return "", err
	}
	version := strings.TrimSpace(string(data))
	if version == "" || strings.ContainsAny(version, " \t\n/") {
		return "", fmt.Errorf("versión publicada no válida: %q", version)
	}
	return version, nil
}

// Download baja el paquete a dir y comprueba su SHA-256 contra SHA256SUMS.
func (u *Updater) Download(dir string) (string, error) {
	sums, err := u.fetch("SHA256SUMS", 64<<10)
	if err != nil {
		return "", err
	}
	want := ""
	scanner := bufio.NewScanner(strings.NewReader(string(sums)))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == PackageAsset {
			want = strings.ToLower(fields[0])
		}
	}
	if len(want) != 64 {
		return "", errors.New("SHA256SUMS no trae la suma del paquete")
	}
	data, err := u.fetch(PackageAsset, 256<<20)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != want {
		return "", errors.New("el paquete descargado no coincide con su SHA-256: no se instaló nada")
	}
	path := filepath.Join(dir, PackageAsset)
	return path, os.WriteFile(path, data, 0o644)
}

// Update instala la última versión si es más nueva. Devuelve si instaló algo.
func (u *Updater) Update() (bool, error) {
	installed := u.Installed()
	if installed == "" {
		return false, errors.New("nndsk no está instalado como paquete. Desde el repositorio: git pull, vuelve a compilar y ejecuta ./nndsk")
	}
	latest, err := u.Latest()
	if err != nil {
		return false, err
	}
	// La versión publicada no lleva pkgrel; la instalada sí (…-1).
	current := installed
	if index := strings.LastIndex(current, "-"); index > 0 {
		current = current[:index]
	}
	if u.Compare(current, latest) >= 0 {
		fmt.Fprintf(u.Out, "nndsk ya está al día (%s).\n", current)
		return false, nil
	}
	fmt.Fprintf(u.Out, "Nueva versión: %s → %s. Descargando…\n", current, latest)
	dir, err := os.MkdirTemp("", "nndsk-update-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)
	path, err := u.Download(dir)
	if err != nil {
		return false, err
	}
	fmt.Fprintln(u.Out, "Paquete verificado. Instalándolo (pide la contraseña de administrador).")
	if err := u.Install(path); err != nil {
		return false, fmt.Errorf("pacman no pudo instalar el paquete: %w", err)
	}
	return true, nil
}
