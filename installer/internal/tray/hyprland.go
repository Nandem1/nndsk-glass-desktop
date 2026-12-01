package tray

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"time"
)

// hyprlandCursor pregunta a Hyprland dónde está el cursor. XWayland no lo sabe
// mientras el puntero está sobre la barra (una superficie Wayland), y los
// menús de las apps se abren donde X cree que está el puntero.
// Con escala de pantalla 1, las coordenadas de Hyprland y de XWayland coinciden.
func hyprlandCursor() (int, int, bool) {
	signature := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if signature == "" || runtime == "" {
		return 0, 0, false
	}
	conn, err := net.DialTimeout("unix", filepath.Join(runtime, "hypr", signature, ".socket.sock"), time.Second)
	if err != nil {
		return 0, 0, false
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Second))
	if _, err := conn.Write([]byte("j/cursorpos")); err != nil {
		return 0, 0, false
	}
	var position struct{ X, Y float64 }
	if err := json.NewDecoder(conn).Decode(&position); err != nil {
		return 0, 0, false
	}
	return int(position.X), int(position.Y), true
}
