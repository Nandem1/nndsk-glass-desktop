// Package tui es la interfaz de terminal de nndsk: una transcripción lineal,
// sobria y graphite, con la misma paleta que el escritorio
// (chezmoi/.chezmoidata.toml). Cada paso deja una línea fija; lo que está en
// curso vive al final.
package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
)

var (
	colorText   = lipgloss.Color("#E4E1E7")
	colorDark   = lipgloss.Color("#121217")
	colorMuted  = lipgloss.Color("#A4A0AB")
	colorFaint  = lipgloss.Color("#777580")
	colorAccent = lipgloss.Color("#8794B5")
	colorRose   = lipgloss.Color("#BB8599")
	colorTeal   = lipgloss.Color("#82B6B5")
	colorBorder = lipgloss.Color("#383641")
	colorRaised = lipgloss.Color("#292D40")
)

var (
	titleStyle  = lipgloss.NewStyle().Foreground(colorText).Bold(true)
	textStyle   = lipgloss.NewStyle().Foreground(colorText)
	mutedStyle  = lipgloss.NewStyle().Foreground(colorMuted)
	faintStyle  = lipgloss.NewStyle().Foreground(colorFaint)
	accentStyle = lipgloss.NewStyle().Foreground(colorAccent)
	okStyle     = lipgloss.NewStyle().Foreground(colorTeal)
	warnStyle   = lipgloss.NewStyle().Foreground(colorRose)

	diffAdd  = lipgloss.NewStyle().Foreground(colorTeal)
	diffDel  = lipgloss.NewStyle().Foreground(colorRose)
	diffHunk = lipgloss.NewStyle().Foreground(colorAccent)
	diffHead = lipgloss.NewStyle().Foreground(colorMuted).Bold(true)
)

// Etiquetas de la columna izquierda: la de lo que está en curso o pide una
// respuesta va en color; las que ya pasaron, apagadas.
var (
	badgeActive = lipgloss.NewStyle().Foreground(colorDark).Background(colorAccent).Bold(true)
	badgeDone   = lipgloss.NewStyle().Foreground(colorMuted).Background(colorRaised)
	badgeOK     = lipgloss.NewStyle().Foreground(colorDark).Background(colorTeal).Bold(true)
	badgeFail   = lipgloss.NewStyle().Foreground(colorDark).Background(colorRose).Bold(true)
	badgeBrand  = lipgloss.NewStyle().Foreground(colorText).Background(colorBorder).Bold(true)
)

// gutter es la sangría de la transcripción. Sin columna de etiquetas: una
// sola marca (nndsk, arriba) y el resto texto, para que se lea sobrio.
const gutter = 2

// Marcas de estado y glifos.
var (
	markOK      = okStyle.Render("✔")
	markPending = accentStyle.Render("◼")
	markWarn    = warnStyle.Render("▲")
	markFail    = warnStyle.Render("✖")
	markOff     = faintStyle.Render("◻")
	radioOn     = "●"
	radioOff    = "○"
	barFull     = "━"
	barEmpty    = "━"
	spinnerSet  = spinner.MiniDot
)

// useConsoleGlyphs cambia a símbolos que tiene la fuente de la consola Linux
// (TERM=linux), donde corre el instalador en un CachyOS sin escritorio: allí ✔
// y los cuadrados no existen y el indicador braille se ve como «#».
func useConsoleGlyphs() {
	markOK = okStyle.Render("√")
	markPending = accentStyle.Render("•")
	markWarn = warnStyle.Render("!")
	markFail = warnStyle.Render("x")
	markOff = faintStyle.Render("·")
	radioOn, radioOff = ">", " "
	barFull, barEmpty = "█", "░"
	spinnerSet = spinner.Line
}

// badge era la etiqueta de cada bloque; ahora solo sangra. Se conserva para
// que cada bloque diga de qué trata en el código.
func badge(string, lipgloss.Style) string {
	return strings.Repeat(" ", gutter)
}

// indentation es la sangría de las líneas que siguen a una etiqueta.
var indentation = strings.Repeat(" ", gutter)

// block une una etiqueta con su primera línea y sangra las siguientes.
func block(head string, lines ...string) string {
	if len(lines) == 0 {
		return head
	}
	out := []string{head + lines[0]}
	for _, line := range lines[1:] {
		if line == "" {
			out = append(out, "")
			continue
		}
		out = append(out, indentation+line)
	}
	return strings.Join(out, "\n")
}

// truncate recorta un texto a un ancho visible, con puntos suspensivos.
func truncate(text string, width int) string {
	runes := []rune(text)
	if len(runes) <= width {
		return text
	}
	return string(runes[:max(1, width-1)]) + "…"
}

// wrap parte un texto en líneas de un ancho dado, por palabras.
func wrap(text string, width int) []string {
	var lines []string
	for _, paragraph := range strings.Split(strings.TrimSpace(text), "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			if line != "" && len([]rune(line))+1+len([]rune(word)) > width {
				lines = append(lines, line)
				line = ""
			}
			if line != "" {
				line += " "
			}
			line += word
		}
		lines = append(lines, line)
	}
	return lines
}
