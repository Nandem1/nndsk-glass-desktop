package installer

// Una etapa se escribe entera o se deshace: cortes (señales o salir de la
// interfaz), restauración tras un fallo y respaldos que quedaron sin confirmar.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
)

var (
	// ErrInterrupted: se pidió cortar mientras se escribía una etapa.
	ErrInterrupted = errors.New("se interrumpió la aplicación")
	// ErrNotRestored: falló la aplicación y también la restauración.
	ErrNotRestored = errors.New("no se pudo restaurar todo")
)

// transaction es la escritura en curso, para poder cortarla desde fuera.
type transaction struct {
	mu     sync.Mutex
	closed bool
	cancel context.CancelFunc
	done   chan struct{}
	err    error
}

// begin abre una escritura. Mientras dura, cerrar la terminal, Ctrl+C o un
// kill no matan el proceso: cancelan el contexto y la etapa se deshace.
func (t *transaction) begin() (context.Context, func(error), error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil, nil, ErrInterrupted
	}
	signals, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGPIPE)
	// Settle solo cancela: las señales se siguen capturando hasta terminar.
	ctx, cancel := context.WithCancel(signals)
	done := make(chan struct{})
	t.cancel, t.done = cancel, done
	return ctx, func(err error) {
		t.err = err
		cancel()
		stop()
		close(done)
	}, nil
}

// Settle se llama antes de terminar el proceso: corta la escritura en curso,
// espera a que se deshaga (o a que termine, si ya estaba confirmada) e impide
// que empiece otra. Devuelve cómo acabó la última, nil si no hubo ninguna.
func (in *Installer) Settle() error {
	t := &in.transaction
	t.mu.Lock()
	t.closed = true
	cancel, done := t.cancel, t.done
	t.mu.Unlock()
	if cancel == nil {
		return nil
	}
	cancel()
	<-done
	return t.err
}

// rollback deshace una etapa que falló y lo anota en el respaldo. Solo dice
// que restauró si de verdad pudo.
func (in *Installer) rollback(backup string, manifest *Manifest, settings *Settings, changes []SettingChange) error {
	err := errors.Join(in.restoreFiles(backup, manifest.Original, manifest.CreatedDirs), settings.Restore(changes))
	if err != nil {
		return fmt.Errorf("%w: %w. El respaldo sigue en %s", ErrNotRestored, err, backup)
	}
	fmt.Fprintln(in.Err, "Se restauró el estado previo tras interrumpirse la aplicación.")
	manifest.Applied, manifest.RolledBack = nil, true
	return manifest.write(filepath.Join(backup, "manifest.json"))
}

// Interrupted dice si el respaldo es de una aplicación cortada de golpe (un
// apagón, kill -9): ni se confirmó ni se deshizo.
func (m *Manifest) Interrupted() bool { return m.Applied == nil && !m.RolledBack }

// keepReplaced guarda en el respaldo lo que una restauración va a reemplazar.
// Tras un corte no se sabe qué escribió nndsk y qué cambió después el usuario.
func (in *Installer) keepReplaced(backup string, original map[string]*Snapshot) error {
	kept := filepath.Join(backup, "reemplazados")
	for name, previous := range original {
		path := filepath.Join(in.Destination, name)
		current, err := TakeSnapshot(path)
		if err != nil {
			return err
		}
		if current == nil || current.Equal(previous) {
			continue
		}
		if err := CopyEntry(path, filepath.Join(kept, name)); err != nil {
			return err
		}
	}
	return nil
}
