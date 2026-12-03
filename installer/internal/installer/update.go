package installer

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Repository es el repositorio de GitHub que publica las versiones.
const Repository = "Nandem1/nndsk-glass-desktop"

// Cada Release trae VERSION (la versión del paquete), SHA256SUMS y el paquete
// de pacman. La última se pregunta a la API de GitHub y sus archivos se bajan
// de la dirección fija de su etiqueta (releases/download/vX.Y/): la dirección
// «latest» queda en caché unos minutos tras publicar, y no igual para cada
// archivo, así que mezclaba el VERSION nuevo con el paquete anterior.
// NNDSK_RELEASES usa en cambio una carpeta fija (pruebas o una copia propia).
var tagPattern = regexp.MustCompile(`^v[0-9A-Za-z._-]+$`)

// PackageAsset es el nombre fijo del paquete en cada Release.
const PackageAsset = "nndsk-x86_64.pkg.tar.zst"

// Updater reúne lo que update necesita del sistema, para poder probarlo.
type Updater struct {
	Base      string                 // carpeta con los archivos del Release
	Resolve   func() (string, error) // si está, da Base de la última versión
	Client    *http.Client
	Inspect   func(path string) string       // versión dentro de un paquete, "" si no se sabe
	Installed func() string                  // versión instalada del paquete, "" si no lo está
	Compare   func(a, b string) (int, error) // como vercmp: <0 si a es anterior a b
	Install   func(path string) error        // instala el paquete descargado
	Out       io.Writer

	latest string // versión anunciada por el Release elegido
}

// NewUpdater usa pacman, vercmp y sudo de verdad.
func NewUpdater(out io.Writer) *Updater {
	u := &Updater{
		Client:    &http.Client{Timeout: 2 * time.Minute},
		Installed: func() string { return installedFull("nndsk") },
		Inspect:   packageVersion,
		Compare:   vercmp,
		Install: func(path string) error {
			command := exec.Command("sudo", "pacman", "-U", "--noconfirm", path)
			command.Stdin, command.Stdout, command.Stderr = os.Stdin, out, out
			return command.Run()
		},
		Out: out,
	}
	if custom := os.Getenv("NNDSK_RELEASES"); custom != "" {
		u.Base = strings.TrimSuffix(custom, "/") + "/"
	} else {
		u.Resolve = u.latestTagBase
	}
	return u
}

// latestTagBase pregunta a la API de GitHub la etiqueta de la última versión
// y devuelve la carpeta de descargas de esa etiqueta.
func (u *Updater) latestTagBase() (string, error) {
	request, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/"+Repository+"/releases/latest", nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", "nndsk-update")
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := u.Client.Do(request)
	if err != nil {
		return "", fmt.Errorf("no se pudo consultar la última versión: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("no se pudo consultar la última versión: %s", response.Status)
	}
	var release struct {
		Tag string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&release); err != nil {
		return "", fmt.Errorf("respuesta de GitHub no válida: %w", err)
	}
	if !tagPattern.MatchString(release.Tag) {
		return "", fmt.Errorf("etiqueta de versión no válida: %q", release.Tag)
	}
	return "https://github.com/" + Repository + "/releases/download/" + release.Tag + "/", nil
}

// packageVersion lee la versión de un archivo de paquete (sin pkgrel).
func packageVersion(path string) string {
	output, err := exec.Command("pacman", "-Qp", "--", path).Output()
	if err != nil {
		return ""
	}
	if fields := strings.Fields(string(output)); len(fields) == 2 {
		return withoutPkgrel(fields[1])
	}
	return ""
}

// withoutPkgrel quita el «-1» final: la versión publicada no lo lleva.
func withoutPkgrel(version string) string {
	if index := strings.LastIndex(version, "-"); index > 0 {
		return version[:index]
	}
	return version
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

func vercmp(a, b string) (int, error) {
	output, err := exec.Command("vercmp", a, b).Output()
	if err != nil {
		return 0, fmt.Errorf("no se pudieron comparar las versiones %s y %s: %w", a, b, err)
	}
	return strconv.Atoi(strings.TrimSpace(string(output)))
}

// get pide un archivo del Release; el llamador cierra la respuesta.
func (u *Updater) get(name string) (*http.Response, error) {
	request, err := http.NewRequest(http.MethodGet, u.Base+name, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "nndsk-update")
	response, err := u.Client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("no se pudo descargar %s: %w", name, err)
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("no se pudo descargar %s: %s", name, response.Status)
	}
	return response, nil
}

// fetch descarga un archivo pequeño completo, con un tope de tamaño.
func (u *Updater) fetch(name string, limit int64) ([]byte, error) {
	response, err := u.get(name)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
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
	if u.Resolve != nil {
		base, err := u.Resolve()
		if err != nil {
			return "", err
		}
		u.Base = base
	}
	data, err := u.fetch("VERSION", 256)
	if err != nil {
		return "", err
	}
	version := strings.TrimSpace(string(data))
	if version == "" || strings.ContainsAny(version, " \t\n/") {
		return "", fmt.Errorf("versión publicada no válida: %q", version)
	}
	u.latest = version
	return version, nil
}

// sums lee de SHA256SUMS la suma esperada del paquete.
func (u *Updater) expectedSum() (string, error) {
	sums, err := u.fetch("SHA256SUMS", 64<<10)
	if err != nil {
		return "", err
	}
	scanner := bufio.NewScanner(strings.NewReader(string(sums)))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == PackageAsset && len(fields[0]) == 64 {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", errors.New("SHA256SUMS no trae la suma del paquete")
}

// Download baja el paquete a dir, avisando el avance (bytes recibidos y
// totales, -1 si no se conocen), y comprueba su SHA-256 contra SHA256SUMS.
func (u *Updater) Download(dir string, progress func(done, total int64)) (string, error) {
	want, err := u.expectedSum()
	if err != nil {
		return "", err
	}
	response, err := u.get(PackageAsset)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	path := filepath.Join(dir, PackageAsset)
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	const limit = 256 << 20
	var done int64
	buffer := make([]byte, 64<<10)
	for {
		n, readErr := response.Body.Read(buffer)
		if n > 0 {
			done += int64(n)
			if done > limit {
				return "", errors.New("el paquete es más grande de lo esperado")
			}
			hash.Write(buffer[:n])
			if _, err := file.Write(buffer[:n]); err != nil {
				return "", err
			}
			if progress != nil {
				progress(done, response.ContentLength)
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return "", readErr
		}
	}
	if hex.EncodeToString(hash.Sum(nil)) != want {
		return "", errors.New("el paquete descargado no coincide con su SHA-256: no se instaló nada")
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	// Defensa extra: el paquete debe ser la versión anunciada, no otra.
	if u.Inspect != nil && u.latest != "" {
		if got := u.Inspect(path); got != u.latest {
			return "", fmt.Errorf("el paquete descargado es la versión %q y se esperaba %s: no se instaló nada. Prueba de nuevo en unos minutos", got, u.latest)
		}
	}
	return path, nil
}

// Check compara la versión instalada con la publicada.
func (u *Updater) Check() (current, latest string, newer bool, err error) {
	installed := u.Installed()
	if installed == "" {
		return "", "", false, errors.New("nndsk no está instalado como paquete. Desde el repositorio: git pull, vuelve a compilar y ejecuta ./nndsk")
	}
	// La versión publicada no lleva pkgrel; la instalada sí (…-1).
	current = withoutPkgrel(installed)
	if latest, err = u.Latest(); err != nil {
		return current, "", false, err
	}
	order, err := u.Compare(current, latest)
	return current, latest, err == nil && order < 0, err
}

// Update, en modo texto: instala la última versión si es más nueva. Devuelve
// si instaló algo. La interfaz hace lo mismo paso a paso (tui.RunUpdate).
func (u *Updater) Update() (bool, error) {
	current, latest, newer, err := u.Check()
	if err != nil {
		return false, err
	}
	if !newer {
		fmt.Fprintf(u.Out, "nndsk ya está al día (%s).\n", current)
		return false, nil
	}
	fmt.Fprintf(u.Out, "Nueva versión: %s → %s. Descargando…\n", current, latest)
	dir, err := os.MkdirTemp("", "nndsk-update-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)
	path, err := u.Download(dir, nil)
	if err != nil {
		return false, err
	}
	fmt.Fprintln(u.Out, "Paquete verificado. Instalándolo (pide la contraseña de administrador).")
	if err := u.Install(path); err != nil {
		return false, fmt.Errorf("pacman no pudo instalar el paquete: %w", err)
	}
	return true, nil
}

// InstallPackageFile instala un paquete descargado con sudo -n (la interfaz ya
// pidió la contraseña), con su salida en el registro y el avance en Progress.
func (in *Installer) InstallPackageFile(path, version string) (string, error) {
	in.Progress.Phase("Instalando nndsk " + version)
	if _, err := in.runStreaming(exec.Command("sudo", "-n", "pacman", "-U", "--noconfirm", path)); err != nil {
		return "", fmt.Errorf("pacman no pudo instalar el paquete: %w", err)
	}
	in.restartStaleTray()
	return "", nil
}
