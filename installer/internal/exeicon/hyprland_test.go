package exeicon

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
)

// fakeHyprland responde a cada conexión como el socket de órdenes de Hyprland:
// lee la orden y, si es j/clients, escribe clients y cierra.
func fakeHyprland(t *testing.T, clients string) string {
	t.Helper()
	// Las rutas de socket tienen un límite de ~108 bytes: carpeta corta en /tmp.
	dir, err := os.MkdirTemp("", "hypr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path := filepath.Join(dir, ".socket.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			buffer := make([]byte, 64)
			n, _ := conn.Read(buffer)
			if string(buffer[:n]) == "j/clients" {
				io.WriteString(conn, clients)
			} else {
				io.WriteString(conn, "unknown request")
			}
			conn.Close()
		}
	}()
	return path
}

// El shell conoce la dirección de una ventana desde que se abre; el PID no
// (Quickshell solo lo rellena al pedir una actualización). Se pregunta a Hyprland.
func TestPidOfWindowAsksHyprlandByAddress(t *testing.T) {
	socket := fakeHyprland(t, `[
		{"address": "0x55b722b75f30", "pid": 3482, "class": "discord"},
		{"address": "0x55b723042960", "pid": 90270, "class": "gamescope"},
		{"address": "0x55b7230c7450", "pid": -1, "class": "sin-proceso"}
	]`)
	// Quickshell da la dirección sin «0x»; hyprctl, con él.
	for _, address := range []string{"55b723042960", "0x55b723042960", "0X55B723042960"} {
		if pid, err := PidOfWindow(socket, address); err != nil || pid != 90270 {
			t.Errorf("PidOfWindow(%q) = %d, %v; se esperaba 90270", address, pid, err)
		}
	}
	for _, address := range []string{"55b7230c7450", "deadbeef", ""} {
		if pid, err := PidOfWindow(socket, address); err == nil {
			t.Errorf("PidOfWindow(%q) = %d; se esperaba un error", address, pid)
		}
	}
	if _, err := PidOfWindow(filepath.Join(t.TempDir(), "no-existe.sock"), "55b723042960"); err == nil {
		t.Error("sin Hyprland no hay error")
	}
	if _, err := PidOfWindow(fakeHyprland(t, "esto no es JSON"), "55b723042960"); err == nil {
		t.Error("aceptó una respuesta que no es JSON")
	}
}
