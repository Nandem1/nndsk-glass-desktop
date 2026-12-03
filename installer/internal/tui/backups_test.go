package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"minimal-desktop/installer/internal/installer"
)

// Se ofrecen los respaldos confirmados y, de los cortados, solo si es el último.
func TestFindBackups(t *testing.T) {
	in := &installer.Installer{StateDir: t.TempDir(), Destination: "/d"}
	start := time.Now().Add(-time.Hour)
	for index, item := range []struct{ name, extra string }{
		{"respaldo-cortado-viejo", ""},
		{"respaldo-confirmado", `,"applied":{}`},
		{"respaldo-deshecho", `,"rolled_back":true`},
		{"respaldo-cortado-ultimo", ""},
	} {
		dir := filepath.Join(in.StateDir, item.name)
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "manifest.json")
		data := fmt.Sprintf(`{"stage":"profile","destination":"/d","original":{}%s}`, item.extra)
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		when := start.Add(time.Duration(index) * time.Minute)
		if err := os.Chtimes(path, when, when); err != nil {
			t.Fatal(err)
		}
	}
	var got []string
	for _, item := range findBackups(in) {
		got = append(got, filepath.Base(item.path))
	}
	if want := "[respaldo-cortado-ultimo respaldo-confirmado]"; fmt.Sprint(got) != want {
		t.Errorf("respaldos: %v, se esperaba %s", got, want)
	}
}
