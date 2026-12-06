package exeicon

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// PidOfWindow pregunta a Hyprland, por su socket de órdenes, el proceso de la
// ventana con esa dirección (con o sin «0x»). El shell conoce la dirección desde
// que la ventana se abre; el PID, no: Quickshell solo lo rellena al pedirle una
// actualización, y descarta la petición si ya hay otra en curso.
func PidOfWindow(socket, address string) (int, error) {
	want := normalizeAddress(address)
	if want == "" {
		return 0, errors.New("dirección de ventana vacía")
	}
	conn, err := net.DialTimeout("unix", socket, 2*time.Second)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return 0, err
	}
	if _, err := io.WriteString(conn, "j/clients"); err != nil {
		return 0, err
	}
	data, err := io.ReadAll(conn)
	if err != nil {
		return 0, err
	}
	var clients []struct {
		Address string `json:"address"`
		Pid     int    `json:"pid"`
	}
	if err := json.Unmarshal(data, &clients); err != nil {
		return 0, fmt.Errorf("respuesta de Hyprland no válida: %w", err)
	}
	for _, client := range clients {
		if normalizeAddress(client.Address) == want {
			if client.Pid <= 0 {
				return 0, errors.New("la ventana no tiene proceso")
			}
			return client.Pid, nil
		}
	}
	return 0, errors.New("esa ventana no está en Hyprland")
}

func normalizeAddress(address string) string {
	lower := strings.ToLower(strings.TrimSpace(address))
	return strings.TrimPrefix(lower, "0x")
}
