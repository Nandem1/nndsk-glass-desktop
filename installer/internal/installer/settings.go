package installer

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ProfileSettings son las claves de dconf del perfil. El valor previo se guarda
// en el respaldo; nil significa "sin definir".
var ProfileSettings = []struct{ Key, Value string }{
	{"/org/gnome/desktop/interface/icon-theme", "'Nndsk-Graphite'"},
	// Tema oscuro: libadwaita (GTK4) sigue color-scheme y GTK3 usa adw-gtk3-dark
	// (adw-gtk-theme). Sin esto, en un equipo nuevo Nautilus sale claro.
	{"/org/gnome/desktop/interface/color-scheme", "'prefer-dark'"},
	{"/org/gnome/desktop/interface/gtk-theme", "'adw-gtk3-dark'"},
	{"/org/gnome/nautilus/preferences/default-folder-viewer", "'list-view'"},
	{"/org/gnome/nautilus/list-view/default-zoom-level", "'small'"},
}

// SettingChange es una clave de dconf antes y después de aplicar.
type SettingChange struct {
	Key    string  `json:"-"`
	Before *string `json:"before"`
	After  *string `json:"after"`
}

// Settings lee y escribe dconf. Fuera del directorio personal usa un bus D-Bus
// propio y la base de datos de dconf queda dentro del destino.
type Settings struct {
	isolated    bool
	destination string
}

func NewSettings(destination string, home string) *Settings {
	return &Settings{isolated: destination != home, destination: destination}
}

func (s *Settings) dconf(args ...string) (string, error) {
	if !s.isolated {
		output, err := exec.Command("dconf", args...).Output()
		return strings.TrimSpace(string(output)), err
	}
	runtime, err := os.MkdirTemp("", "nndsk-dconf-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(runtime)
	command := exec.Command("dbus-run-session", append([]string{"--", "dconf"}, args...)...)
	// GIO_USE_VFS evita que el bus propio active gvfs y quede esperando.
	command.Env = append(os.Environ(),
		"XDG_CONFIG_HOME="+filepath.Join(s.destination, ".config"),
		"GIO_USE_VFS=local",
		"XDG_RUNTIME_DIR="+runtime)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		os.Stderr.Write(stderr.Bytes())
		return "", fmt.Errorf("dconf %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(stdout.String()), nil
}

func (s *Settings) Read(key string) (*string, error) {
	value, err := s.dconf("read", key)
	if err != nil || value == "" {
		return nil, err
	}
	return &value, nil
}

func (s *Settings) Write(key string, value *string) error {
	if value == nil {
		_, err := s.dconf("reset", key)
		return err
	}
	_, err := s.dconf("write", key, *value)
	return err
}

// Plan devuelve las claves que cambiarían, en el orden del perfil.
func (s *Settings) Plan() ([]SettingChange, error) {
	var changes []SettingChange
	for _, setting := range ProfileSettings {
		current, err := s.Read(setting.Key)
		if err != nil {
			return nil, err
		}
		if current == nil || *current != setting.Value {
			value := setting.Value
			changes = append(changes, SettingChange{Key: setting.Key, Before: current, After: &value})
		}
	}
	return changes, nil
}

// Restore devuelve cada clave a su valor previo.
func (s *Settings) Restore(changes []SettingChange) error {
	for _, change := range changes {
		current, err := s.Read(change.Key)
		if err != nil {
			return err
		}
		if !eqString(current, change.Before) {
			if err := s.Write(change.Key, change.Before); err != nil {
				return err
			}
		}
	}
	return nil
}
