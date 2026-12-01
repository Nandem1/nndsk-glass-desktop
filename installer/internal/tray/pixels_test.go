package tray

import (
	"bytes"
	"testing"
)

func TestPixmapFromImage(t *testing.T) {
	// Dos píxeles en orden B G R A (x86): rojo semitransparente y transparente.
	data := []byte{0x00, 0x00, 0xff, 0x80, 0x10, 0x20, 0x30, 0x00}
	got, visible := pixmapFromImage(data, 2, 1, 32, true)
	if !visible || got.Width != 2 || got.Height != 1 {
		t.Fatalf("visible=%v %dx%d", visible, got.Width, got.Height)
	}
	want := []byte{0x80, 0xff, 0x00, 0x00, 0x00, 0x30, 0x20, 0x10}
	if !bytes.Equal(got.Data, want) {
		t.Errorf("ARGB %x, se esperaba %x", got.Data, want)
	}

	// Sin canal alfa (profundidad 24): opaco.
	if got, _ := pixmapFromImage(data, 2, 1, 24, true); got.Data[0] != 0xff || got.Data[4] != 0xff {
		t.Errorf("profundidad 24 sin alfa opaco: %x", got.Data)
	}

	// Todo transparente: aún no se dibujó.
	if _, visible := pixmapFromImage(make([]byte, 16), 2, 2, 32, true); visible {
		t.Error("un icono transparente se tomó por visible")
	}

	// Datos cortos: no se inventa nada.
	if _, visible := pixmapFromImage([]byte{1, 2, 3}, 2, 2, 32, true); visible {
		t.Error("aceptó una imagen incompleta")
	}
}

func TestAppNameAndID(t *testing.T) {
	cases := []struct {
		cmdline string
		class   string
		want    string
	}{
		{"C:\\Program Files (x86)\\Battle.net\\Battle.net.exe\x00--flag\x00", "steam_app_default", "Battle.net"},
		{"Z:\\home\\u\\Games\\HoYoPlay\\launcher.exe\x00", "", "launcher"},
		{"/usr/bin/python3\x00prueba.py\x00", "Bandeja-prueba", "Bandeja-prueba"},
		{"/usr/bin/xchat\x00", "", "xchat"},
		{"", "", "App"},
	}
	for _, c := range cases {
		if got := appName([]byte(c.cmdline), c.class); got != c.want {
			t.Errorf("appName(%q, %q) = %q, se esperaba %q", c.cmdline, c.class, got, c.want)
		}
	}
	if got := itemID("Battle.net"); got != "nndsk-xembed-battle-net" {
		t.Errorf("itemID = %q", got)
	}
	if got := itemID("¿?"); got != "nndsk-xembed-app" {
		t.Errorf("itemID vacío = %q", got)
	}
}
