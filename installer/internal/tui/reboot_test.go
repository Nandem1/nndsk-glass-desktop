package tui

import (
	"bytes"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"minimal-desktop/installer/internal/installer"
)

func finishedLogin(t *testing.T) *Model {
	in := &installer.Installer{Out: &bytes.Buffer{}, Progress: &installer.Progress{}}
	m := &Model{in: in, log: &bytes.Buffer{}, title: "Instalar todo", screen: screenRunning,
		steps: []step{{label: "login", name: "Login", state: stepRunning}}}
	m.finishStep(stepDoneMsg{})
	if m.screen != screenReboot {
		t.Fatalf("tras instalar el login no se preguntó por reiniciar (pantalla %d)", m.screen)
	}
	return m
}

// En la consola (sin escritorio) se propone reiniciar; dentro de un escritorio,
// "Más tarde", y elegirlo no reinicia.
func TestRebootPrompt(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")
	if m := finishedLogin(t); m.cursor != 0 {
		t.Error("en la consola, la opción marcada debería ser reiniciar")
	}

	t.Setenv("WAYLAND_DISPLAY", "wayland-1")
	m := finishedLogin(t)
	if m.cursor != 1 {
		t.Fatal("dentro de un escritorio, la opción marcada debería ser más tarde")
	}
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.quitting || m.reboot {
		t.Errorf("más tarde: quitting=%v reboot=%v", m.quitting, m.reboot)
	}

	m = finishedLogin(t)
	m.key(tea.KeyMsg{Type: tea.KeyLeft})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.reboot {
		t.Error("reiniciar ahora no marcó el reinicio")
	}
}

// Sin login nuevo no hay nada que reiniciar: termina directo.
func TestNoRebootWithoutLogin(t *testing.T) {
	in := &installer.Installer{Out: &bytes.Buffer{}, Progress: &installer.Progress{}}
	m := &Model{in: in, log: &bytes.Buffer{}, title: "Instalar todo", screen: screenRunning,
		steps: []step{{label: "perfil", name: "Perfil", state: stepRunning}}}
	m.finishStep(stepDoneMsg{})
	if m.screen == screenReboot || !m.quitting {
		t.Error("sin login, no debería preguntar por reiniciar")
	}
}
