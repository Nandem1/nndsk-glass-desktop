package tray

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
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

// hyprlandRequest envía una petición al socket de Hyprland y decodifica su JSON.
func hyprlandRequest(request string, into any) bool {
	signature := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if signature == "" || runtime == "" {
		return false
	}
	conn, err := net.DialTimeout("unix", filepath.Join(runtime, "hypr", signature, ".socket.sock"), time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Second))
	if _, err := conn.Write([]byte(request)); err != nil {
		return false
	}
	return json.NewDecoder(conn).Decode(into) == nil
}

// wineAppTitle busca el nombre de la app de Wine dueña de un icono. Los iconos
// de Wine los crea explorer.exe, sin título; la app es la ventana principal
// que comparte con él el prefijo de Wine (WINEPREFIX): se toma su título.
func wineAppTitle(explorerPID uint32) string {
	prefix, ok := environValue(explorerPID, "WINEPREFIX")
	if !ok {
		return ""
	}
	var clients []struct {
		Title    string
		PID      uint32 `json:"pid"`
		XWayland bool   `json:"xwayland"`
		Size     [2]int `json:"size"`
	}
	if !hyprlandRequest("j/clients", &clients) {
		return ""
	}
	best, area := "", 0
	for _, client := range clients {
		title := strings.TrimSpace(client.Title)
		if !client.XWayland || title == "" || client.PID == explorerPID {
			continue
		}
		if other, ok := environValue(client.PID, "WINEPREFIX"); !ok || other != prefix {
			continue
		}
		if size := client.Size[0] * client.Size[1]; size > area {
			best, area = title, size
		}
	}
	return best
}

// environValue lee una variable del entorno de un proceso propio.
func environValue(pid uint32, name string) (string, bool) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
	if err != nil {
		return "", false
	}
	for _, entry := range strings.Split(string(data), "\x00") {
		if value, found := strings.CutPrefix(entry, name+"="); found {
			return value, true
		}
	}
	return "", false
}
