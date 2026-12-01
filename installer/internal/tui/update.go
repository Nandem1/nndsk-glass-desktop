package tui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"minimal-desktop/installer/internal/installer"
)

// updateCheckMsg trae la comparación entre la versión instalada y la publicada.
type updateCheckMsg struct {
	current, latest string
	newer           bool
	err             error
}

// RunUpdate actualiza nndsk con la misma interfaz que "Instalar todo":
// descarga con su barra y verificación, contraseña, instalación con pacman en
// segundo plano. Devuelve si instaló una versión nueva y si nndsk ya estaba
// al día (entonces aún puede haber cambios del perfil sin aplicar).
func RunUpdate(in *installer.Installer, updater *installer.Updater) (updated, current bool, err error) {
	dir, err := os.MkdirTemp("", "nndsk-update-")
	if err != nil {
		return false, false, err
	}
	defer os.RemoveAll(dir)
	model := newModel(in)
	if model.closeLog != nil {
		defer model.closeLog()
	}
	model.updater, model.updateDir = updater, dir
	err = model.run()
	return model.updated, model.upToDate, err
}

// RunPending abre la interfaz solo si hay algo por instalar o aplicar; si no,
// termina sin mostrar nada. Sigue a «nndsk está al día» de nndsk update, que
// ya mostró la cabecera.
func RunPending(in *installer.Installer) error {
	model := newModel(in)
	if model.closeLog != nil {
		defer model.closeLog()
	}
	model.onlyPending = true
	return model.run()
}

func (m *Model) checkUpdate() tea.Cmd {
	updater := m.updater
	return func() tea.Msg {
		current, latest, newer, err := updater.Check()
		return updateCheckMsg{current, latest, newer, err}
	}
}

func (m *Model) startUpdate(msg updateCheckMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.failed = true
		lines := []string{warnStyle.Render("No se pudo buscar actualizaciones")}
		for _, line := range wrap(msg.err.Error(), m.contentWidth()) {
			lines = append(lines, mutedStyle.Render(line))
		}
		return m.quit(block(indentation, lines...), "")
	}
	if !msg.newer {
		m.upToDate = true
		return m.quit(indentation+markOK+" "+textStyle.Render("nndsk está al día")+faintStyle.Render("  "+msg.current), "")
	}
	latest := msg.latest
	var path string
	m.title, m.updateTo = "Actualizar", latest
	// Primero descargar y verificar: la contraseña solo se pide para instalar
	// algo que ya se sabe bueno.
	return m.start([]step{
		{label: "descargar", name: "Descargar " + shortVersion(latest),
			run: func(m *Model) tea.Cmd {
				in, updater, dir := m.in, m.updater, m.updateDir
				return background(func() (string, error) {
					in.Progress.Phase("Descargando nndsk " + latest)
					var size int64
					downloaded, err := updater.Download(dir, func(done, total int64) {
						size = done
						in.Progress.Bytes(done, total)
					})
					if err != nil {
						return "", err
					}
					path = downloaded
					fmt.Fprintf(in.Out, "Descargado y verificado: %s (%d bytes)\n", downloaded, size)
					return megabytes(size) + " · verificado", nil
				})
			}},
		{label: "clave", name: "Contraseña de administrador", run: askSudo},
		{label: "instalar", name: "Instalar el paquete",
			run: func(m *Model) tea.Cmd {
				in := m.in
				return background(func() (string, error) { return in.InstallPackageFile(path, latest) })
			}},
	})
}

// shortVersion deja "1.3" de "1.3.r0.gabc1234" para los títulos.
func shortVersion(version string) string {
	if index := strings.Index(version, ".r"); index > 0 {
		return version[:index]
	}
	return version
}

// megabytes escribe un tamaño como «4,6 MB».
func megabytes(bytes int64) string {
	return strings.Replace(fmt.Sprintf("%.1f MB", float64(bytes)/(1<<20)), ".", ",", 1)
}
