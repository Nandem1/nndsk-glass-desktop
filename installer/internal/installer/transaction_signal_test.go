package installer

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Al salir de la interfaz (Settle), cerrar la terminal no mata el proceso
// mientras se deshace la etapa.
func TestSignalsDuringSettleDoNotKill(t *testing.T) {
	if os.Getenv("NNDSK_TEST_SETTLE") == "1" {
		in := &Installer{}
		ctx, end, err := in.transaction.begin()
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			<-ctx.Done()
			// Que Settle termine de cancelar: antes, las señales aún se capturan.
			time.Sleep(50 * time.Millisecond)
			fmt.Println("deshaciendo")
			time.Sleep(500 * time.Millisecond)
			fmt.Println("deshecho")
			end(ErrInterrupted)
		}()
		in.Settle()
		return
	}
	for _, signal := range []syscall.Signal{syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT} {
		child := exec.Command(os.Args[0], "-test.run=^TestSignalsDuringSettleDoNotKill$")
		child.Env = append(os.Environ(), "NNDSK_TEST_SETTLE=1")
		stdout, err := child.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		var seen []string
		for lines := bufio.NewScanner(stdout); lines.Scan(); {
			seen = append(seen, lines.Text())
			if lines.Text() == "deshaciendo" {
				child.Process.Signal(signal)
			}
		}
		if err := child.Wait(); err != nil || !strings.Contains(strings.Join(seen, "\n"), "deshecho") {
			t.Errorf("%v cortó la vuelta atrás: %v, salida %q", signal, err, seen)
		}
	}
}
