package installer

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Un Release simulado: VERSION, SHA256SUMS y el paquete.
func fakeRelease(t *testing.T, version string, pkg []byte, sum string) *httptest.Server {
	if sum == "" {
		digest := sha256.Sum256(pkg)
		sum = hex.EncodeToString(digest[:])
	}
	files := map[string][]byte{
		"/VERSION":         []byte(version + "\n"),
		"/SHA256SUMS":      []byte(sum + "  " + PackageAsset + "\n"),
		"/" + PackageAsset: pkg,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(data)
	}))
	t.Cleanup(server.Close)
	return server
}

func testUpdater(server *httptest.Server, installed string, installs *[]string) *Updater {
	return &Updater{
		Base:      server.URL + "/",
		Client:    server.Client(),
		Installed: func() string { return installed },
		Compare: func(a, b string) (int, error) { // basta para estas versiones
			return strings.Compare(a, b), nil
		},
		Install: func(path string) error {
			data, _ := os.ReadFile(path)
			*installs = append(*installs, string(data))
			return nil
		},
		Out: &bytes.Buffer{},
	}
}

func TestUpdateInstallsVerifiedNewerVersion(t *testing.T) {
	var installs []string
	server := fakeRelease(t, "1.1.r0.gabc1234", []byte("paquete nuevo"), "")
	updated, err := testUpdater(server, "1.0.r2.g677f48a-1", &installs).Update()
	if err != nil || !updated || len(installs) != 1 || installs[0] != "paquete nuevo" {
		t.Fatalf("updated=%v err=%v installs=%q", updated, err, installs)
	}
}

func TestUpdateSkipsWhenCurrent(t *testing.T) {
	var installs []string
	server := fakeRelease(t, "1.0.r2.g677f48a", []byte("x"), "")
	updated, err := testUpdater(server, "1.0.r2.g677f48a-1", &installs).Update()
	if err != nil || updated || len(installs) != 0 {
		t.Fatalf("updated=%v err=%v installs=%q", updated, err, installs)
	}
}

func TestUpdateRejectsBadChecksum(t *testing.T) {
	var installs []string
	server := fakeRelease(t, "1.1.r0.gabc1234", []byte("paquete alterado"), strings.Repeat("0", 64))
	if _, err := testUpdater(server, "1.0.r2.g677f48a-1", &installs).Update(); err == nil || len(installs) != 0 {
		t.Fatalf("instaló un paquete con la suma equivocada: err=%v installs=%q", err, installs)
	}
}

func TestUpdateNeedsPackage(t *testing.T) {
	var installs []string
	server := fakeRelease(t, "1.1", []byte("x"), "")
	if _, err := testUpdater(server, "", &installs).Update(); err == nil {
		t.Fatal("actualizó sin el paquete instalado")
	}
}

func TestUpdateRejectsOtherPackageVersion(t *testing.T) {
	// El caso de la caché: VERSION nuevo, paquete anterior con su suma válida.
	var installs []string
	server := fakeRelease(t, "1.13.r0.gc05a0b0", []byte("paquete 1.12"), "")
	updater := testUpdater(server, "1.12.r0.g337407f-1", &installs)
	updater.Inspect = func(string) string { return "1.12.r0.g337407f" }
	if _, err := updater.Update(); err == nil || len(installs) != 0 {
		t.Fatalf("instaló una versión distinta de la anunciada: err=%v installs=%q", err, installs)
	}
	updater.Inspect = func(string) string { return "1.13.r0.gc05a0b0" }
	if updated, err := updater.Update(); err != nil || !updated || len(installs) != 1 {
		t.Fatalf("no instaló la versión correcta: updated=%v err=%v", updated, err)
	}
}

func TestUpdateUsesResolvedRelease(t *testing.T) {
	var installs []string
	server := fakeRelease(t, "1.1.r0.gabc1234", []byte("paquete nuevo"), "")
	updater := testUpdater(server, "1.0.r2.g677f48a-1", &installs)
	updater.Base = "http://127.0.0.1:1/no-usar/"
	updater.Resolve = func() (string, error) { return server.URL + "/", nil }
	if updated, err := updater.Update(); err != nil || !updated || len(installs) != 1 {
		t.Fatalf("updated=%v err=%v installs=%q", updated, err, installs)
	}
}

// Si no se puede comparar, no dice que está al día.
func TestUpdateFailsWithoutVercmp(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	var installs []string
	updater := testUpdater(fakeRelease(t, "1.1.r0.gabc1234", []byte("x"), ""), "1.0.r2.g677f48a-1", &installs)
	updater.Compare = vercmp
	if _, err := updater.Update(); err == nil || strings.Contains(updater.Out.(*bytes.Buffer).String(), "al día") {
		t.Errorf("err=%v salida=%q", err, updater.Out)
	}
}
