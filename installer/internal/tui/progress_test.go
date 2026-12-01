package tui

import (
	"strings"
	"testing"
	"time"

	"minimal-desktop/installer/internal/installer"
)

// Bajo el paso en curso: tiempo y fase, barra con porcentaje y última línea.
func TestProgressLines(t *testing.T) {
	in := &installer.Installer{Progress: &installer.Progress{}}
	m := &Model{in: in, screen: screenRunning, started: time.Now().Add(-83 * time.Second)}
	in.Progress.Phase("Descargando y compilando Quickshell")
	in.Progress.Observe("[123/456] Building CXX object src/core/CMakeFiles/quickshell-core.dir/qmlscreen.cpp.o")
	lines := strings.Join(m.progressLines(76), "\n")
	t.Log("\n" + lines)
	for _, want := range []string{"1:23 · Descargando y compilando Quickshell", " 26 %  123/456", "━", "Building CXX"} {
		if !strings.Contains(lines, want) {
			t.Errorf("falta %q", want)
		}
	}
}

// En la consola Linux, sin contador: barra que se desliza con símbolos de su fuente.
func TestProgressLinesConsole(t *testing.T) {
	saved := []string{markOK, barFull, barEmpty}
	useConsoleGlyphs()
	defer func() { markOK, barFull, barEmpty = saved[0], saved[1], saved[2] }()
	in := &installer.Installer{Progress: &installer.Progress{}}
	m := &Model{in: in, screen: screenRunning, started: time.Now().Add(-15 * time.Second)}
	in.Progress.Phase("Descargando y compilando HyprGlass")
	lines := strings.Join(m.progressLines(76), "\n")
	t.Log("\n" + lines)
	if !strings.Contains(lines, "█") || !strings.Contains(lines, "░") || strings.Contains(lines, "━") {
		t.Errorf("barra de consola inesperada:\n%s", lines)
	}
}
