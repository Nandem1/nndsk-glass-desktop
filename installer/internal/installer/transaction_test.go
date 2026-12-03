package installer

import (
	"errors"
	"testing"
	"time"
)

// Salir corta la escritura, espera a que termine y no deja empezar otra.
func TestSettleWaitsForTheRunningStage(t *testing.T) {
	in := &Installer{}
	ctx, end, err := in.transaction.begin()
	if err != nil {
		t.Fatal(err)
	}
	finished := false
	go func() {
		<-ctx.Done()
		time.Sleep(20 * time.Millisecond) // deshacer lleva un momento
		finished = true
		end(ErrInterrupted)
	}()
	if err := in.Settle(); !errors.Is(err, ErrInterrupted) || !finished {
		t.Errorf("Settle: err=%v terminado=%v", err, finished)
	}
	if _, _, err := in.transaction.begin(); !errors.Is(err, ErrInterrupted) {
		t.Errorf("tras salir empezó otra escritura: %v", err)
	}
}

func TestSettleWithNothingRunning(t *testing.T) {
	if err := (&Installer{}).Settle(); err != nil {
		t.Error(err)
	}
}
