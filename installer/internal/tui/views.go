package tui

// Vistas: cada pantalla, el resumen del equipo y el progreso del paso en curso.

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"minimal-desktop/installer/internal/installer"
)

func stageName(stage string) string {
	if stage == "session" {
		return "la sesión"
	}
	return "el perfil"
}

func stageLabel(stage string) string {
	if stage == "session" {
		return "Sesión"
	}
	return "Perfil"
}

func backupLabel(item backup) string {
	return fmt.Sprintf("%s · %s · %s", stageLabel(item.manifest.Stage), item.when.Format("2 Jan 15:04"),
		plural(len(item.manifest.Original), "archivo", "archivos"))
}

func (m *Model) showDiff() (tea.Model, tea.Cmd) {
	var raw bytes.Buffer
	if m.data.profile != nil {
		m.data.profile.Show(&raw)
	}
	if m.data.session != nil {
		m.data.session.Show(&raw)
	}
	width := max(20, m.width-4)
	var styled []string
	for _, line := range strings.Split(strings.TrimRight(raw.String(), "\n"), "\n") {
		line = truncate(line, width)
		switch {
		case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"), strings.HasPrefix(line, "diff --git"):
			styled = append(styled, diffHead.Render(line))
		case strings.HasPrefix(line, "@@"):
			styled = append(styled, diffHunk.Render(line))
		case strings.HasPrefix(line, "+"), strings.HasPrefix(line, "enlace "), strings.HasPrefix(line, "dconf "):
			styled = append(styled, diffAdd.Render(line))
		case strings.HasPrefix(line, "-"):
			styled = append(styled, diffDel.Render(line))
		default:
			styled = append(styled, faintStyle.Render(line))
		}
	}
	m.view = viewport.New(width, max(5, m.height-4))
	m.view.SetContent(strings.Join(styled, "\n"))
	m.screen = screenDiff
	return m, tea.EnterAltScreen
}

// contentWidth es el ancho del texto a la derecha de las etiquetas.
func (m *Model) contentWidth() int {
	return max(30, min(m.width-gutter-2, 72))
}

func (m *Model) tilde(path string) string {
	if m.in.Home != "" && strings.HasPrefix(path, m.in.Home) {
		return "~" + strings.TrimPrefix(path, m.in.Home)
	}
	return path
}

func clock(elapsed time.Duration) string {
	elapsed = elapsed.Round(time.Second)
	return fmt.Sprintf("%d:%02d", int(elapsed.Minutes()), int(elapsed.Seconds())%60)
}

func plural(count int, one, many string) string {
	if count == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", count, many)
}

// Vistas

func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	switch m.screen {
	case screenSurvey:
		text := "Revisando el equipo…"
		if m.updater != nil {
			text = "Buscando actualizaciones…"
		}
		return indentation + m.spin.View() + " " + mutedStyle.Render(text) + "\n"
	case screenMenu:
		return m.menuView()
	case screenRunning:
		if m.hideLive {
			return ""
		}
		return m.runningView()
	case screenDiff:
		return titleStyle.Render(" Cambios pendientes") + faintStyle.Render("  sin aplicar nada") + "\n\n" +
			m.view.View() + "\n" + faintStyle.Render(fmt.Sprintf(" ↑↓ desplazar · esc volver · %d%%", int(m.view.ScrollPercent()*100)))
	case screenBackups:
		return m.backupsView()
	case screenConfirmRestore:
		return m.confirmView()
	case screenReboot:
		lines := append([]string{titleStyle.Render("¿Reiniciar ahora?")},
			options(m.cursor, []string{"Reiniciar ahora", "Más tarde"}, nil)...)
		return block(indentation, lines...) + "\n"
	}
	return ""
}

// joinNames une nombres como en una frase: «a, b y c».
func joinNames(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " y " + names[len(names)-1]
}

// summaryItem es una fila del resumen del equipo.
type summaryItem struct{ mark, name, detail string }

func (m *Model) surveySummary() string {
	if m.data.err != nil {
		lines := []string{warnStyle.Render("No se pudo revisar el equipo")}
		for _, line := range wrap(m.data.err.Error(), m.contentWidth()) {
			lines = append(lines, mutedStyle.Render(line))
		}
		return block(indentation, lines...) + "\n"
	}
	var ready []string
	var lines []string
	for _, item := range m.summaryItems() {
		if item.mark == markOK {
			ready = append(ready, item.name)
			continue
		}
		lines = append(lines, item.mark+" "+textStyle.Render(fmt.Sprintf("%-11s", item.name))+
			mutedStyle.Render(truncate(item.detail, m.contentWidth()-14)))
	}
	if len(ready) > 0 {
		said := "al día"
		if len(lines) == 0 {
			said = "todo al día"
		}
		lines = append([]string{markOK + " " + mutedStyle.Render(truncate(joinNames(ready)+" "+said, m.contentWidth()-2))}, lines...)
	}
	return block(indentation, lines...) + "\n"
}

func (m *Model) summaryItems() []summaryItem {
	status := m.data.status
	var items []summaryItem
	if len(status.Missing) == 0 {
		items = append(items, summaryItem{markOK, "Paquetes", "todos instalados"})
	} else {
		items = append(items, summaryItem{markPending, "Paquetes", plural(len(status.Missing), "por instalar", "por instalar")})
	}
	switch {
	case !status.QuickshellExists:
		items = append(items, summaryItem{markPending, "Quickshell", "se instala y compila para Qt"})
	case status.QuickshellOK:
		items = append(items, summaryItem{markOK, "Quickshell", "compilado para Qt " + status.QtVersion})
	default:
		items = append(items, summaryItem{markPending, "Quickshell", "se recompila para Qt " + status.QtVersion})
	}
	switch status.HyprGlass {
	case "ok":
		items = append(items, summaryItem{markOK, "HyprGlass", "compilado para Hyprland " + strings.SplitN(status.HyprlandVersion, "-", 2)[0]})
	case "mismatch":
		items = append(items, summaryItem{markPending, "HyprGlass", "se recompila para el Hyprland instalado"})
	default:
		items = append(items, summaryItem{markPending, "HyprGlass", "se compila; sin él, desenfoque Kawase"})
	}
	if len(status.LoginSteps) == 0 {
		items = append(items, summaryItem{markOK, "Login", "pantalla de login del perfil"})
	} else {
		items = append(items, summaryItem{markPending, "Login", "por instalar"})
	}
	if m.data.unplanned {
		items = append(items, summaryItem{markPending, "Perfil", "se prepara tras instalar los paquetes"},
			summaryItem{markPending, "Sesión", "se prepara tras instalar los paquetes"})
	} else {
		items = append(items, stageItem("Perfil", m.data.profile), stageItem("Sesión", m.data.session))
	}
	return items
}

func stageItem(name string, stage *installer.Stage) summaryItem {
	if stage == nil || stage.Empty() {
		return summaryItem{markOK, name, "al día"}
	}
	var parts []string
	if files := countFiles(stage); files > 0 {
		parts = append(parts, plural(files, "archivo", "archivos"))
	}
	if len(stage.Links) > 0 {
		parts = append(parts, plural(len(stage.Links), "unidad", "unidades"))
	}
	if len(stage.Preferences) > 0 {
		parts = append(parts, plural(len(stage.Preferences), "preferencia", "preferencias"))
	}
	return summaryItem{markPending, name, strings.Join(parts, ", ") + " por aplicar"}
}

func countFiles(stage *installer.Stage) int {
	count := len(stage.Texts)
	for _, line := range strings.Split(string(stage.Diff), "\n") {
		if strings.HasPrefix(line, "diff --git") {
			count++
		}
	}
	return count
}

// options dibuja una lista de opciones con la elegida resaltada.
func options(cursor int, titles, details []string) []string {
	width := 0
	for _, title := range titles {
		width = max(width, len([]rune(title)))
	}
	var lines []string
	for index, title := range titles {
		padded := title + strings.Repeat(" ", width-len([]rune(title)))
		if index == cursor {
			detail := ""
			if index < len(details) && details[index] != "" {
				detail = "  " + details[index]
			}
			lines = append(lines, accentStyle.Render(radioOn)+" "+textStyle.Render(padded)+faintStyle.Render(detail))
		} else {
			lines = append(lines, faintStyle.Render(radioOff)+" "+mutedStyle.Render(padded))
		}
	}
	return lines
}

func (m *Model) menuView() string {
	question := "¿Qué hacemos?"
	if m.pending() == 0 {
		question = "Todo al día. ¿Algo más?"
	}
	var titles, details []string
	for _, item := range m.menu() {
		titles, details = append(titles, item.title), append(details, item.detail)
	}
	lines := append([]string{titleStyle.Render(question)}, options(m.cursor, titles, details)...)
	return block(indentation, lines...) + "\n"
}

func (m *Model) backupsView() string {
	var titles []string
	for _, item := range m.data.backups {
		titles = append(titles, backupLabel(item))
	}
	start := 0
	if visible := max(3, m.height-8); len(titles) > visible {
		start = min(max(0, m.cursor-visible+1), len(titles)-visible)
		titles = titles[start : start+visible]
	}
	lines := append([]string{titleStyle.Render("¿Cuál restauramos?") + faintStyle.Render("  el más reciente arriba")},
		options(m.cursor-start, titles, nil)...)
	return block(indentation, lines...) + "\n"
}

func (m *Model) confirmView() string {
	question := fmt.Sprintf("¿Devolver %s al estado del %s?", stageName(m.picked.manifest.Stage),
		m.picked.when.Format("2 Jan 15:04"))
	lines := []string{titleStyle.Render(question),
		faintStyle.Render("Se niega si después cambiaste los mismos archivos.")}
	lines = append(lines, options(m.cursor, []string{"No", "Sí, restaurar"}, nil)...)
	return block(indentation, lines...) + "\n"
}

func (m *Model) runningView() string {
	item := m.steps[m.current]
	head := indentation + m.spin.View() + " " + textStyle.Render(item.name)
	if item.detail != "" {
		head += faintStyle.Render("  " + truncate(item.detail, m.contentWidth()-len([]rune(item.name))-4))
	}
	lines := []string{head}
	for _, line := range m.progressLines(m.contentWidth()) {
		lines = append(lines, indentation+line)
	}
	if m.interrupt {
		lines = append(lines, "")
		for _, line := range wrap("Este paso sigue en curso e interrumpirlo puede dejarlo a medias. Pulsa Ctrl+C otra vez para salir igual.", m.contentWidth()) {
			lines = append(lines, indentation+warnStyle.Render(line))
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// progressLines muestra, bajo el paso en curso, el tiempo transcurrido con la
// fase, una barra (con el contador real cuando lo hay: archivos compilados,
// paquetes) y la última línea de salida, para que se vea que avanza.
func (m *Model) progressLines(width int) []string {
	phase, done, total, line := m.in.Progress.Snapshot()
	elapsed := time.Since(m.started)
	// Los pasos cortos no necesitan nada más que el indicador.
	if phase == "" && line == "" && elapsed < 3*time.Second {
		return nil
	}
	head := clock(elapsed)
	if phase != "" {
		head += " · " + phase
	}
	lines := []string{mutedStyle.Render(truncate(head, width))}
	if total > 0 {
		fraction := float64(done) / float64(total)
		label := fmt.Sprintf(" %3d %%  %d/%d", int(fraction*100), done, total)
		if m.in.Progress.IsBytes() {
			label = fmt.Sprintf(" %3d %%  %s de %s", int(fraction*100),
				strings.TrimSuffix(megabytes(int64(done)), " MB"), megabytes(int64(total)))
		}
		bar := max(10, width-len(label))
		filled := min(bar, int(fraction*float64(bar)+0.5))
		lines = append(lines, accentStyle.Render(strings.Repeat(barFull, filled))+
			faintStyle.Render(strings.Repeat(barEmpty, bar-filled))+mutedStyle.Render(label))
	} else if phase != "" {
		// Sin contador (HyprGlass, descargas): un tramo que se desliza de lado a
		// lado, para que se vea que sigue trabajando.
		bar := max(10, width-8)
		segment := max(4, bar/6)
		travel := bar - segment
		step := int(elapsed.Seconds()*8) % (2 * travel)
		if step > travel {
			step = 2*travel - step
		}
		lines = append(lines, faintStyle.Render(strings.Repeat(barEmpty, step))+
			accentStyle.Render(strings.Repeat(barFull, segment))+faintStyle.Render(strings.Repeat(barEmpty, travel-step)))
	}
	if line != "" {
		if m.in.Home != "" {
			line = strings.ReplaceAll(line, m.in.Home, "~")
		}
		lines = append(lines, faintStyle.Render(truncate(line, width)))
	}
	return lines
}
