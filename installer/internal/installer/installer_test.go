package installer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ptr(s string) *string { return &s }

// Aplicar una integración dos veces debe dar lo mismo que aplicarla una.
func TestIntegrationsAreIdempotent(t *testing.T) {
	inputs := []*string{nil, ptr(""), ptr("a\n"), ptr("a"), ptr("[Default Applications]\ninode/directory=org.kde.dolphin.desktop;\n"),
		ptr("wallpaper {\n    path = /x.jpg\n}\n"), ptr("splash = false\nwallpaper {}\n")}
	for _, integration := range ProfileIntegrations([]Monitor{{Name: "DP-1"}}, "/home/prueba") {
		for _, input := range inputs {
			once := integration.Integrate(input)
			twice := integration.Integrate(&once)
			if once != twice {
				t.Errorf("%s no es idempotente con %q:\n%q\n%q", integration.Path, text(input), once, twice)
			}
		}
	}
}

func TestWithLineKeepsContentAndSeparates(t *testing.T) {
	got := WithLine("include nndsk-graphite.conf")(ptr("font_size 11\n\ninclude themes/noctalia.conf\n"))
	want := "font_size 11\n\ninclude themes/noctalia.conf\n\ninclude nndsk-graphite.conf\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFolderHandlerReplacesOnlyDirectories(t *testing.T) {
	got := FolderHandler(ptr("[Default Applications]\ninode/directory=org.kde.dolphin.desktop;\ntext/plain=gedit.desktop;\n"))
	want := "[Default Applications]\ninode/directory=org.gnome.Nautilus.desktop\ntext/plain=gedit.desktop;\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestHyprpaperKeepsUserWallpaper(t *testing.T) {
	got := HyprpaperConf("/home/prueba")(ptr("wallpaper {\n    path = /srv/propio.jpg\n}\n"))
	if !strings.HasPrefix(got, "splash = false\n") || !strings.Contains(got, "/srv/propio.jpg") {
		t.Fatalf("got %q", got)
	}
	// Sin hyprpaper.conf: el fondo del perfil, con ruta absoluta.
	if created := HyprpaperConf("/home/prueba")(nil); !strings.Contains(created, "path = /home/prueba/Pictures/Wallpapers/wallpaper.jpg\n") {
		t.Fatalf("created %q", created)
	}
}

func TestLocalMonitorsNeverOverwrites(t *testing.T) {
	existing := "-- mío\n"
	if got := LocalMonitors([]Monitor{{Name: "HDMI-A-1"}})(&existing); got != existing {
		t.Fatalf("sobrescribió local.lua: %q", got)
	}
	created := LocalMonitors([]Monitor{{Name: "HDMI-A-1", X: 0}, {Name: "DP-3", X: 1920}})(nil)
	if !strings.Contains(created, `output = "DP-3", mode = "preferred", position = "1920x0"`) {
		t.Fatalf("got %q", created)
	}
}

func TestUnifiedDiff(t *testing.T) {
	got := UnifiedDiff("uno\ndos\ntres\n", "uno\ndos\ntres\ncuatro\n", "a/x", "b/x")
	want := "--- a/x\n+++ b/x\n@@ -1,3 +1,4 @@\n uno\n dos\n tres\n+cuatro\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if UnifiedDiff("igual\n", "igual\n", "a", "b") != "" {
		t.Fatal("un diff sin cambios debe ser vacío")
	}
	created := UnifiedDiff("", "nuevo\n", "/dev/null", "b/x")
	if !strings.Contains(created, "@@ -0,0 +1 @@\n+nuevo\n") {
		t.Fatalf("archivo nuevo: %q", created)
	}
}

func TestSnapshotsAndCopy(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "a")
	os.WriteFile(source, []byte("hola"), 0o600)
	link := filepath.Join(dir, "enlace")
	os.Symlink("/dev/null", link)
	for _, path := range []string{source, link} {
		copied := filepath.Join(dir, "copia", filepath.Base(path))
		if err := CopyEntry(path, copied); err != nil {
			t.Fatal(err)
		}
		a, _ := TakeSnapshot(path)
		b, _ := TakeSnapshot(copied)
		if !a.Equal(b) {
			t.Fatalf("la copia de %s no coincide", path)
		}
	}
	if missing, _ := TakeSnapshot(filepath.Join(dir, "no")); missing != nil {
		t.Fatal("una ruta inexistente debe dar nil")
	}
}

func TestValidateRelative(t *testing.T) {
	for _, bad := range []string{"", "/etc/passwd", "../fuera", "a/../../b"} {
		if ValidateRelative(bad) == nil {
			t.Errorf("aceptó %q", bad)
		}
	}
	if ValidateRelative(".config/hypr/hyprland.lua") != nil {
		t.Error("rechazó una ruta válida")
	}
}

// gtk.css: fuera las importaciones de Noctalia; lo propio del usuario se queda.
func TestGtkCSSDropsNoctalia(t *testing.T) {
	current := "@import url(\"noctalia.css\");\n/* mío */\nlabel { color: red; }\n\n\n@import url('noctalia-extensions.css');\n"
	got := GtkCSS(`@import url("nndsk-graphite.css");`)(&current)
	want := "/* mío */\nlabel { color: red; }\n\n@import url(\"nndsk-graphite.css\");\n"
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	if again := GtkCSS(`@import url("nndsk-graphite.css");`)(&got); again != got {
		t.Fatalf("no es idempotente: %q", again)
	}
}

func TestVulkanMarkerFollowsXDGStateHome(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "")
	if got := vulkanMarker("/home/u"); got != "/home/u/.local/state/nndsk/no-vulkan" {
		t.Errorf("marca por defecto: %s", got)
	}
	t.Setenv("XDG_STATE_HOME", "/estado")
	if got := vulkanMarker("/home/u"); got != "/estado/nndsk/no-vulkan" {
		t.Errorf("marca con XDG_STATE_HOME: %s", got)
	}
}

func TestGreeterFilesCurrent(t *testing.T) {
	repo, installed := t.TempDir(), t.TempDir()
	source := filepath.Join(repo, "system/nndsk-greeter")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(dir, name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(source, "session", "nuevo")
	write(source, "hyprland.lua", "lua")
	if greeterFilesCurrent(repo, installed) {
		t.Error("sin archivos instalados se tomó por al día")
	}
	write(installed, "session", "viejo")
	write(installed, "hyprland.lua", "lua")
	if greeterFilesCurrent(repo, installed) {
		t.Error("una sesión distinta se tomó por al día")
	}
	write(installed, "session", "nuevo")
	if !greeterFilesCurrent(repo, installed) {
		t.Error("archivos iguales no se tomaron por al día")
	}
	if !greeterFilesCurrent(t.TempDir(), installed) {
		t.Error("sin el perfil a mano debe dar por bueno lo instalado")
	}
}
