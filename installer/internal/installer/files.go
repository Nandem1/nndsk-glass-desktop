package installer

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Snapshot describe un archivo o enlace en un momento dado. Un Snapshot nil
// significa que la ruta no existía. Es el formato de manifest.json desde la
// primera versión: los respaldos antiguos se siguen pudiendo restaurar.
type Snapshot struct {
	Link   *string `json:"link,omitempty"`
	SHA256 *string `json:"sha256,omitempty"`
	Mode   *uint32 `json:"mode,omitempty"`
}

func (s *Snapshot) Equal(other *Snapshot) bool {
	if s == nil || other == nil {
		return s == nil && other == nil
	}
	return eqString(s.Link, other.Link) && eqString(s.SHA256, other.SHA256) && eqMode(s.Mode, other.Mode)
}

func eqString(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func eqMode(a, b *uint32) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// TakeSnapshot lee una ruta sin seguir enlaces.
func TakeSnapshot(path string) (*Snapshot, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		if err != nil {
			return nil, err
		}
		return &Snapshot{Link: &target}, nil
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("El perfil esperaba un archivo o enlace: %s", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return nil, err
	}
	digest := hex.EncodeToString(hash.Sum(nil))
	mode := uint32(info.Mode().Perm())
	return &Snapshot{SHA256: &digest, Mode: &mode}, nil
}

// ValidateRelative rechaza rutas absolutas o que salgan del destino.
func ValidateRelative(name string) error {
	if name == "" || filepath.IsAbs(name) {
		return fmt.Errorf("Ruta del perfil inválida: %s", name)
	}
	for _, part := range strings.Split(filepath.ToSlash(name), "/") {
		if part == ".." {
			return fmt.Errorf("Ruta del perfil inválida: %s", name)
		}
	}
	return nil
}

// VerifyParents exige que las carpetas intermedias sean carpetas reales.
func VerifyParents(root string, names []string) error {
	for _, name := range names {
		if err := ValidateRelative(name); err != nil {
			return err
		}
		for parent := filepath.Dir(name); parent != "." && parent != "/"; parent = filepath.Dir(parent) {
			directory := filepath.Join(root, parent)
			info, err := os.Lstat(directory)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			if info.Mode()&fs.ModeSymlink != 0 || !info.IsDir() {
				return fmt.Errorf("El destino requiere una carpeta real: %s", directory)
			}
		}
	}
	return nil
}

// CopyEntry copia un archivo (con modo y fecha) o un enlace de forma atómica.
func CopyEntry(source, destination string) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(filepath.Dir(destination), ".nndsk-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	staged := filepath.Join(staging, "entry")
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		target, err := os.Readlink(source)
		if err != nil {
			return err
		}
		if err := os.Symlink(target, staged); err != nil {
			return err
		}
	} else {
		data, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		if err := os.WriteFile(staged, data, info.Mode().Perm()); err != nil {
			return err
		}
		if err := os.Chmod(staged, info.Mode().Perm()); err != nil {
			return err
		}
		if err := os.Chtimes(staged, info.ModTime(), info.ModTime()); err != nil {
			return err
		}
	}
	return os.Rename(staged, destination)
}

// removeFile borra un archivo; que ya no exista no es un error.
func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// WriteText reemplaza un archivo de forma atómica conservando su modo.
func WriteText(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	mode := fs.FileMode(0o644)
	if info, err := os.Lstat(path); err == nil {
		mode = info.Mode().Perm()
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".nndsk-")
	if err != nil {
		return err
	}
	name := file.Name()
	if _, err := file.WriteString(text); err != nil {
		file.Close()
		os.Remove(name)
		return err
	}
	// En disco antes del cambio de nombre: un apagón no deja un archivo vacío.
	if err := errors.Join(file.Sync(), file.Close()); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Chmod(name, mode); err != nil {
		os.Remove(name)
		return err
	}
	return os.Rename(name, path)
}

// WriteLink reemplaza una ruta por un enlace simbólico de forma atómica.
func WriteLink(path, target string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(filepath.Dir(path), ".nndsk-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	staged := filepath.Join(staging, "link")
	if err := os.Symlink(target, staged); err != nil {
		return err
	}
	return os.Rename(staged, path)
}

// ReadUserText lee un archivo del usuario; nil si no existe. Rechaza enlaces.
func ReadUserText(path string) (*string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return nil, fmt.Errorf("El perfil edita archivos reales, no enlaces: %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := string(data)
	return &text, nil
}

func sha256Bytes(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

// StateRoot es la carpeta de estado del usuario (XDG_STATE_HOME o ~/.local/state).
func StateRoot(home string) string {
	if root := os.Getenv("XDG_STATE_HOME"); root != "" {
		return root
	}
	return filepath.Join(home, ".local/state")
}
