package installer

import (
	"errors"
	"testing"
)

func TestIPCAccepted(t *testing.T) {
	if !ipcAccepted([]byte("\n"), nil) {
		t.Error("una respuesta vacía con estado 0 es una orden atendida")
	}
	if ipcAccepted([]byte("Not ready to accept queries yet.\n"), nil) {
		t.Error("Quickshell sale con 0 aunque no atienda la orden")
	}
	if ipcAccepted(nil, errors.New("exit status 255")) {
		t.Error("sin instancia no hay orden atendida")
	}
}
