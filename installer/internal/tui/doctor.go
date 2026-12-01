package tui

import (
	"fmt"
	"io"
	"os"
	"strings"

	"minimal-desktop/installer/internal/installer"
)

// PrintDoctor muestra las comprobaciones de nndsk doctor con el estilo de la
// interfaz y devuelve cuántas fallaron.
func PrintDoctor(out io.Writer, checks []installer.Check) int {
	if os.Getenv("TERM") == "linux" {
		useConsoleGlyphs()
	}
	const name = 16
	var rows []string
	failed := 0
	for _, check := range checks {
		mark := markOK
		switch {
		case check.Skip:
			mark = markOff
		case !check.OK:
			failed++
			mark = markWarn
		}
		rows = append(rows, mark+" "+textStyle.Render(fmt.Sprintf("%-*s", name, check.Name))+mutedStyle.Render(check.Detail))
		if !check.OK && !check.Skip && check.Hint != "" {
			// La sugerencia se parte con sangría, sin recortar: debe poder copiarse.
			for _, line := range wrap("→ "+check.Hint, 56) {
				rows = append(rows, strings.Repeat(" ", name+2)+accentStyle.Render(line))
			}
		}
	}
	title := accentStyle.Bold(true).Render("nndsk doctor") + "  " + okStyle.Render("todo en orden")
	if failed > 0 {
		title = accentStyle.Bold(true).Render("nndsk doctor") + "  " + warnStyle.Render(plural(failed, "cosa por revisar", "cosas por revisar"))
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, block(indentation, append([]string{title, ""}, rows...)...))
	fmt.Fprintln(out)
	return failed
}
