package installer

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

// La salida de ninja y de pacman mueve el contador; la última línea se guarda.
func TestRunStreamingProgress(t *testing.T) {
	var log bytes.Buffer
	in := &Installer{Out: &log, Progress: &Progress{}}
	in.Progress.Phase("Compilando")
	script := `printf '[1/4] Building a\n[3/4] Building c\n[2/4] Building b\rcasi\n'; printf '( 2/9) installing cmake\n'`
	if _, err := in.runStreaming(exec.Command("sh", "-c", script)); err != nil {
		t.Fatal(err)
	}
	phase, done, total, line := in.Progress.Snapshot()
	if phase != "Compilando" || done != 2 || total != 9 || line != "( 2/9) installing cmake" {
		t.Errorf("progreso inesperado: %q %d/%d %q", phase, done, total, line)
	}
	if !strings.Contains(log.String(), "[3/4] Building c") {
		t.Error("la salida no llegó al registro")
	}

	// Ninja no retrocede: [2/4] después de [3/4] no baja el contador.
	in.Progress.Phase("Compilando")
	in.runStreaming(exec.Command("sh", "-c", `printf '[3/4] Building c\n[2/4] Building b\n'`))
	if _, done, _, _ := in.Progress.Snapshot(); done != 3 {
		t.Errorf("el contador retrocedió a %d", done)
	}

	// El error lleva la última línea.
	_, err := in.runStreaming(exec.Command("sh", "-c", `echo uno; echo "fallo final" >&2; exit 3`))
	if err == nil || !strings.Contains(err.Error(), "fallo final") {
		t.Errorf("error sin la última línea: %v", err)
	}
}

// pacman recorre la lista varias veces: el contador empieza de nuevo en cada tarea.
func TestProgressRestartsPerTask(t *testing.T) {
	p := &Progress{}
	for _, line := range []string{"(26/26) checking keys in keyring", "( 1/26) installing hyprland", "( 2/26) installing uwsm"} {
		p.Observe(line)
	}
	if _, done, total, _ := p.Snapshot(); done != 2 || total != 26 {
		t.Errorf("contador %d/%d, se esperaba 2/26", done, total)
	}
}
