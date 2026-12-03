package installer

import (
	"archive/tar"
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func greeterHome(t *testing.T) string {
	home := t.TempDir()
	shell := filepath.Join(home, ".config/quickshell/minimal-desktop")
	os.MkdirAll(filepath.Join(shell, "sub"), 0o700)
	os.MkdirAll(filepath.Join(shell, ".cache"), 0o700)
	os.WriteFile(filepath.Join(shell, "greeter.qml"), []byte("// login"), 0o600)
	os.WriteFile(filepath.Join(shell, "sub/Pieza.qml"), []byte("// pieza"), 0o600)
	os.WriteFile(filepath.Join(shell, ".cache/basura"), []byte("x"), 0o600)
	wallpaper := filepath.Join(home, "fondo.jpg")
	os.WriteFile(wallpaper, []byte("jpg"), 0o600)
	os.MkdirAll(filepath.Join(home, ".config/hypr/config"), 0o700)
	os.WriteFile(filepath.Join(home, ".config/hypr/hyprpaper.conf"), []byte("wallpaper {\n    path = "+wallpaper+"\n}\n"), 0o600)
	os.WriteFile(filepath.Join(home, ".config/hypr/config/local.lua"), []byte("-- monitores\n"), 0o600)
	return home
}

// Lo que el usuario empaqueta llega a la carpeta del login, legible por
// greeter, con la sesión y el greeter.env que escribe root.
func TestGreeterArchiveRoundTrip(t *testing.T) {
	repo, _ := filepath.Abs("../../..")
	home := greeterHome(t)
	var archive bytes.Buffer
	if err := WriteGreeterArchive(home, &archive, io.Discard); err != nil {
		t.Fatal(err)
	}
	files, err := readGreeterArchive(&archive)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files["shell/.cache/basura"]; ok {
		t.Error("el paquete incluyó archivos ocultos")
	}
	if _, ok := files["face"]; ok {
		t.Error("no había ~/.face y apareció un avatar")
	}

	dir := filepath.Join(t.TempDir(), "greeter")
	// Un avatar de una sincronización anterior debe desaparecer.
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "face"), []byte("viejo"), 0o644)
	if err := InstallGreeterFiles(dir, repo, "nndsk", files); err != nil {
		t.Fatal(err)
	}
	for name, mode := range map[string]os.FileMode{
		"shell/greeter.qml": 0o644, "shell/sub/Pieza.qml": 0o644, "shell/sub": 0o755, "shell": 0o755,
		"wallpaper": 0o644, "monitors.lua": 0o644, "greeter.env": 0o644, "hyprland.lua": 0o644, "session": 0o755,
	} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("falta %s", name)
		}
		if info.Mode().Perm() != mode {
			t.Errorf("%s tiene modo %o, se esperaba %o", name, info.Mode().Perm(), mode)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "face")); err == nil {
		t.Error("quedó el avatar anterior")
	}
	env, _ := os.ReadFile(filepath.Join(dir, "greeter.env"))
	if !strings.Contains(string(env), "export NNDSK_GREETER_USER=nndsk\n") ||
		!strings.Contains(string(env), `NNDSK_GREETER_WALLPAPER="$NNDSK_GREETER_DIR/wallpaper"`) ||
		strings.Contains(string(env), "AVATAR") {
		t.Errorf("greeter.env inesperado: %s", env)
	}

	// Sin el perfil aplicado, no hay paquete.
	if err := WriteGreeterArchive(t.TempDir(), &archive, io.Discard); err == nil {
		t.Error("empaquetó el login sin el shell generado")
	}
}

// Root rechaza enlaces, rutas que escapan, ocultos y nombres inesperados.
func TestGreeterArchiveRejects(t *testing.T) {
	for _, header := range []tar.Header{
		{Typeflag: tar.TypeSymlink, Name: "face", Linkname: "/etc/shadow"},
		{Typeflag: tar.TypeLink, Name: "face", Linkname: "/etc/shadow"},
		{Typeflag: tar.TypeReg, Name: "shell/../../etc/passwd"},
		{Typeflag: tar.TypeReg, Name: "/etc/passwd"},
		{Typeflag: tar.TypeReg, Name: "shell/.oculto"},
		{Typeflag: tar.TypeReg, Name: "session"},
		{Typeflag: tar.TypeReg, Name: "greeter.env"},
		{Typeflag: tar.TypeReg, Name: "wallpaper", Size: maxGreeterFile + 1},
	} {
		var archive bytes.Buffer
		writer := tar.NewWriter(&archive)
		writer.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "shell/greeter.qml", Size: 1})
		writer.Write([]byte("x"))
		writer.WriteHeader(&header)
		if header.Size > 0 && header.Size < 1<<30 {
			writer.Write(make([]byte, header.Size))
		}
		writer.Close()
		if _, err := readGreeterArchive(&archive); err == nil {
			t.Errorf("aceptó %s (%c)", header.Name, header.Typeflag)
		}
	}
}

func TestSyncUnits(t *testing.T) {
	pathUnit, serviceUnit := SyncUnits("nndsk", "/home/nndsk")
	for _, want := range []string{"PathChanged=/home/nndsk/.config/hypr/hyprpaper.conf", "PathChanged=/home/nndsk/.face",
		"PathChanged=/home/nndsk/.config/quickshell/minimal-desktop", "WantedBy=multi-user.target"} {
		if !strings.Contains(pathUnit, want) {
			t.Errorf("al .path le falta %q", want)
		}
	}
	if !strings.Contains(serviceUnit, "ExecStart=/usr/bin/nndsk greeter-sync --user nndsk") ||
		!strings.Contains(serviceUnit, "ReadWritePaths=/var/lib/nndsk-greeter") {
		t.Errorf(".service inesperado:\n%s", serviceUnit)
	}
}

// Mientras se sincroniza el login, el shell siempre está: ni un momento sin él.
func TestGreeterShellIsNeverMissing(t *testing.T) {
	repo, _ := filepath.Abs("../../..")
	dir := t.TempDir()
	files := map[string][]byte{"shell/greeter.qml": []byte("// login")}
	if err := InstallGreeterFiles(dir, repo, "nndsk", files); err != nil {
		t.Fatal(err)
	}
	stop, missing := make(chan struct{}), make(chan int)
	go func() {
		count := 0
		for {
			select {
			case <-stop:
				missing <- count
				return
			default:
				if _, err := os.Stat(filepath.Join(dir, "shell")); err != nil {
					count++
				}
			}
		}
	}()
	for range 300 {
		if err := InstallGreeterFiles(dir, repo, "nndsk", files); err != nil {
			t.Fatal(err)
		}
	}
	close(stop)
	if count := <-missing; count > 0 {
		t.Errorf("el shell del login faltó %d veces", count)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".shell-*")); len(left) > 0 {
		t.Errorf("quedaron restos: %v", left)
	}
}

// Cada --restore-login devuelve la configuración de greetd que había antes del
// último --setup-login, y repetirlo no la pisa.
func TestRestoreLoginReturnsTheLatestConfig(t *testing.T) {
	repo, _ := filepath.Abs("../../..")
	root, bin := t.TempDir(), t.TempDir()
	config := filepath.Join(root, "etc/greetd/config.toml")
	profile := filepath.Join(repo, "system/etc/greetd/config.toml")
	os.MkdirAll(filepath.Dir(config), 0o755)
	os.WriteFile(filepath.Join(bin, "systemctl"), []byte("#!/bin/sh\n"), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	restore := func() {
		t.Helper()
		if output, err := exec.Command("sh", "-c", restoreLoginScript, "nndsk-login", repo, SyncUnit, root).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, output)
		}
	}
	for _, own := range []string{"# primera\n", "# segunda\n"} {
		os.WriteFile(config, []byte(own), 0o644)
		for range 2 { // repetir --setup-login no pierde la previa
			if err := activateGreetd(config, profile); err != nil {
				t.Fatal(err)
			}
		}
		for range 2 {
			restore()
			if got, _ := os.ReadFile(config); string(got) != own {
				t.Fatalf("config.toml = %q, se esperaba %q", got, own)
			}
		}
	}

	// Un respaldo viejo (nndsk 1.39 no lo retiraba) no pisa la configuración
	// propia, ni al restaurar ni al volver a instalar el login.
	os.WriteFile(config, []byte("# tercera\n"), 0o644)
	os.WriteFile(config+".antes-de-nndsk", []byte("# vieja\n"), 0o644)
	for _, step := range []func(){func() {}, func() {
		if err := activateGreetd(config, profile); err != nil {
			t.Fatal(err)
		}
	}} {
		step()
		restore()
		if got, _ := os.ReadFile(config); string(got) != "# tercera\n" {
			t.Fatalf("config.toml = %q, se esperaba la propia", got)
		}
	}
	os.Remove(config + ".antes-de-nndsk")

	// Sin respaldo y con la del perfil puesta: el login de texto de greetd.
	os.Remove(config)
	if err := activateGreetd(config, profile); err != nil {
		t.Fatal(err)
	}
	restore()
	if got, _ := os.ReadFile(config); !strings.Contains(string(got), "agreety") {
		t.Errorf("no volvió al login de texto: %q", got)
	}

	// Si la previa no se puede leer, no se reemplaza.
	os.Remove(config)
	os.Mkdir(config, 0o755)
	if err := activateGreetd(config, profile); err == nil || !strings.Contains(err.Error(), "previa") {
		t.Errorf("siguió sin poder guardar la configuración previa: %v", err)
	}
}

// Un fondo que root rechazaría no impide actualizar el resto del login.
func TestGreeterArchiveSkipsOversizedImages(t *testing.T) {
	home := greeterHome(t)
	if err := os.Truncate(filepath.Join(home, "fondo.jpg"), maxGreeterFile+1); err != nil {
		t.Fatal(err)
	}
	var archive, warnings bytes.Buffer
	if err := WriteGreeterArchive(home, &archive, &warnings); err != nil {
		t.Fatal(err)
	}
	files, err := readGreeterArchive(&archive)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files["wallpaper"]; ok || files["shell/greeter.qml"] == nil || files["monitors.lua"] == nil {
		t.Errorf("paquete inesperado: %d archivos", len(files))
	}
	if !strings.Contains(warnings.String(), "fondo.jpg") {
		t.Errorf("no avisó: %q", warnings.String())
	}
}
