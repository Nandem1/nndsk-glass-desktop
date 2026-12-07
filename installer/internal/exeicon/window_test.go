package exeicon

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeProc arma un /proc de mentira: pid → padre, línea de órdenes y entorno.
type fakeProcess struct {
	parent  int
	cmdline []string
	environ []string
}

func fakeProc(t *testing.T, processes map[int]fakeProcess) string {
	t.Helper()
	root := t.TempDir()
	for pid, process := range processes {
		dir := filepath.Join(root, fmt.Sprint(pid))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		// El nombre lleva espacios y paréntesis, como los de Wine: el padre va tras el último «)».
		stat := fmt.Sprintf("%d (Game (x) 1) S %d 1 1 0 -1", pid, process.parent)
		files := map[string]string{
			"stat":    stat,
			"cmdline": strings.Join(process.cmdline, "\x00") + "\x00",
			"environ": strings.Join(process.environ, "\x00") + "\x00",
		}
		for name, content := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Entradas que no son procesos: se ignoran.
	if err := os.WriteFile(filepath.Join(root, "uptime"), []byte("1 1"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Un juego de Steam dentro de gamescope: la ventana es de gamescope, sin .desktop
// ni icono propio, pero el juego (y gamescope) llevan SteamAppId en el entorno.
func TestSteamGameInsideGamescopeUsesTheLargestSteamIcon(t *testing.T) {
	data := t.TempDir()
	touch(t, filepath.Join(data, "icons/hicolor/32x32/apps/steam_icon_381210.png"))
	touch(t, filepath.Join(data, "icons/hicolor/256x256/apps/steam_icon_381210.png"))
	sources := Sources{
		Proc: fakeProc(t, map[int]fakeProcess{
			100: {parent: 1, cmdline: []string{"gamescope", "-f", "--", "steam-launch-wrapper"}},
			101: {parent: 100, cmdline: []string{"reaper", "SteamLaunch", "AppId=381210"}},
			102: {parent: 101, cmdline: []string{`S:\steamapps\common\Game\Game.exe`}, environ: []string{"SteamAppId=381210"}},
		}),
		DataDirs: []string{filepath.Join(t.TempDir(), "vacío"), data},
		Cache:    filepath.Join(t.TempDir(), "cache"),
	}
	got, err := ForWindow(100, sources)
	want := filepath.Join(data, "icons/hicolor/256x256/apps/steam_icon_381210.png")
	if err != nil || got != want {
		t.Errorf("ForWindow = %q, %v; se esperaba %q", got, err, want)
	}
}

// Sin acceso directo de Steam no hay icono en el tema: se usa el de la caché de
// la biblioteca de Steam (el .jpg con nombre de hash en la carpeta del juego).
func TestSteamGameWithoutShortcutUsesTheLibraryCache(t *testing.T) {
	steam := t.TempDir()
	library := filepath.Join(steam, "appcache/librarycache/4162040")
	touch(t, filepath.Join(library, "header.jpg"))
	touch(t, filepath.Join(library, "aa152097a700fd6f4707397ce41794ea30874790.jpg"))
	sources := Sources{
		Proc: fakeProc(t, map[int]fakeProcess{
			200: {parent: 1, cmdline: []string{"./game.x86_64"}, environ: []string{"SteamGameId=4162040"}},
		}),
		SteamDirs: []string{filepath.Join(t.TempDir(), "no-existe"), steam},
		Cache:     filepath.Join(t.TempDir(), "cache"),
	}
	got, err := ForWindow(200, sources)
	want := filepath.Join(library, "aa152097a700fd6f4707397ce41794ea30874790.jpg")
	if err != nil || got != want {
		t.Errorf("ForWindow = %q, %v; se esperaba %q", got, err, want)
	}
}

// Un programa de Wine bajo un envoltorio (gamescope, un lanzador): se busca el .exe
// en los procesos hijos, y no se toman los de Wine (C:\windows\…) por el del juego.
func TestWineProgramIsFoundInDescendantsSkippingWineItself(t *testing.T) {
	prefix := t.TempDir()
	exe := filepath.Join(prefix, "drive_c/Games/Juego.exe")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("no es un PE"), 0o644); err != nil {
		t.Fatal(err)
	}
	wine := filepath.Join(prefix, "drive_c/windows/system32/services.exe")
	touch(t, wine)
	env := []string{"WINEPREFIX=" + prefix}
	cache := filepath.Join(t.TempDir(), "cache")
	sources := Sources{
		Proc: fakeProc(t, map[int]fakeProcess{
			300: {parent: 1, cmdline: []string{"gamescope"}},
			301: {parent: 300, cmdline: []string{`C:\windows\system32\services.exe`}, environ: env},
			302: {parent: 300, cmdline: []string{"wrapper"}},
			303: {parent: 302, cmdline: []string{`C:\Games\Juego.exe`}, environ: env},
			400: {parent: 1, cmdline: []string{`C:\Otro\Ajeno.exe`}, environ: env},
		}),
		Cache: cache,
	}
	if _, err := ForWindow(300, sources); err == nil {
		t.Fatal("dio un icono de un .exe roto")
	}
	// Se intentó con el del juego (queda la marca de «sin icono») y con nada más.
	markers, _ := filepath.Glob(filepath.Join(cache, "*.none"))
	if len(markers) != 1 {
		t.Fatalf("se esperaba un solo intento, el del juego: %v", markers)
	}
	reason, _ := os.ReadFile(markers[0])
	if len(reason) == 0 {
		t.Error("la marca no dice por qué")
	}
}

func TestWindowWithoutAnythingKnownHasNoIcon(t *testing.T) {
	sources := Sources{
		Proc:  fakeProc(t, map[int]fakeProcess{500: {parent: 1, cmdline: []string{"xterm"}}}),
		Cache: filepath.Join(t.TempDir(), "cache"),
	}
	if got, err := ForWindow(500, sources); err == nil {
		t.Errorf("se esperaba un error, dio %q", got)
	}
	if _, err := ForWindow(999, sources); err == nil {
		t.Error("un proceso que no existe dio icono")
	}
	// SteamAppId=0 es el del propio cliente de Steam, no un juego.
	sources.Proc = fakeProc(t, map[int]fakeProcess{600: {parent: 1, environ: []string{"SteamAppId=0"}}})
	if got, err := ForWindow(600, sources); err == nil {
		t.Errorf("SteamAppId=0 dio %q", got)
	}
}

// Un juego con antitrampas (Fortnite con EAC) no deja leer su entorno: sin
// WINEPREFIX. Su ruta en Z: no lo necesita (en Wine, Z: es /); en C:, sí.
func TestWineProgramWithProtectedEnvironmentOnDriveZ(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "Games/Fortnite/Juego.exe")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("no es un PE"), 0o644); err != nil {
		t.Fatal(err)
	}
	windows := `Z:` + strings.ReplaceAll(strings.ToUpper(exe), "/", `\`)
	proc := fakeProc(t, map[int]fakeProcess{
		700: {parent: 1, cmdline: []string{windows, "-eglv2"}},
		701: {parent: 1, cmdline: []string{`C:\Games\Otro.exe`}},
	})
	for _, pid := range []string{"700", "701"} {
		if err := os.Remove(filepath.Join(proc, pid, "environ")); err != nil {
			t.Fatal(err)
		}
	}
	cache := filepath.Join(t.TempDir(), "cache")
	// El .exe de prueba no es un PE: que lo intentara deja la marca de «sin icono».
	if _, err := ForWindow(700, Sources{Proc: proc, Cache: cache}); err == nil {
		t.Fatal("dio un icono de un .exe roto")
	}
	if markers, _ := filepath.Glob(filepath.Join(cache, "*.none")); len(markers) != 1 {
		t.Errorf("con el entorno protegido no buscó el .exe de Z: (%v)", markers)
	}
	if _, err := ForWindow(701, Sources{Proc: proc, Cache: cache}); err == nil {
		t.Error("tradujo una ruta de C: sin prefijo")
	}
	if markers, _ := filepath.Glob(filepath.Join(cache, "*.none")); len(markers) != 1 {
		t.Errorf("intentó una ruta de C: sin prefijo (%v)", markers)
	}
}
