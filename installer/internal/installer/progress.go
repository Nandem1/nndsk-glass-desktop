package installer

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// Progress es lo que la interfaz muestra de un paso largo mientras corre: la
// fase, un contador (archivos compilados, paquetes instalados) y la última
// línea de salida. Lo escribe el paso en segundo plano y lo lee la interfaz.
type Progress struct {
	mu    sync.Mutex
	phase string
	done  int
	total int
	line  string
	verb  string // qué cuenta el contador ("installing", "Building"…)
	bytes bool   // el contador son bytes (descargas)
}

// Bytes fija un contador de bytes (una descarga); total <= 0 si no se conoce.
func (p *Progress) Bytes(done, total int64) {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.done, p.total, p.bytes = int(done), int(max(total, 0)), true
	p.mu.Unlock()
}

// IsBytes dice si el contador actual son bytes.
func (p *Progress) IsBytes() bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.bytes
}

// Snapshot devuelve el estado actual; total 0 significa sin contador.
func (p *Progress) Snapshot() (phase string, done, total int, line string) {
	if p == nil {
		return "", 0, 0, ""
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.phase, p.done, p.total, p.line
}

// Reset vacía el progreso al empezar un paso.
func (p *Progress) Reset() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.phase, p.done, p.total, p.line, p.verb, p.bytes = "", 0, 0, "", "", false
	p.mu.Unlock()
}

// Phase fija la fase y reinicia el contador.
func (p *Progress) Phase(phase string) {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.phase, p.done, p.total, p.line, p.verb, p.bytes = phase, 0, 0, "", "", false
	p.mu.Unlock()
}

var (
	ninjaCount  = regexp.MustCompile(`^\[(\d+)/(\d+)\]`)    // ninja: [123/456] Building CXX…
	pacmanCount = regexp.MustCompile(`^\((\s*\d+)/(\d+)\)`) // pacman: ( 3/12) installing…
)

// Observe toma de una línea de salida el contador y la última línea.
func (p *Progress) Observe(line string) {
	if p == nil {
		return
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.line = line
	for _, pattern := range []*regexp.Regexp{ninjaCount, pacmanCount} {
		if match := pattern.FindStringSubmatch(line); match != nil {
			done, _ := strconv.Atoi(strings.TrimSpace(match[1]))
			total, _ := strconv.Atoi(match[2])
			verb := ""
			if fields := strings.Fields(strings.TrimSpace(line[len(match[0]):])); len(fields) > 0 {
				verb = fields[0]
			}
			// Dentro de una misma tarea el contador solo avanza. pacman recorre
			// la lista varias veces (claves, integridad, instalación): al cambiar
			// de tarea, el contador empieza de nuevo.
			if total != p.total || done > p.done || verb != p.verb {
				p.done, p.total, p.verb = done, total, verb
			}
			return
		}
	}
}

// scanLines corta en \n y en \r, para las barras que se reescriben.
func scanLines(data []byte, atEOF bool) (int, []byte, error) {
	if index := bytes.IndexAny(data, "\r\n"); index >= 0 {
		return index + 1, data[:index], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// runStreaming ejecuta un comando entregando su salida línea a línea al
// registro y al progreso. Devuelve la salida completa; el error lleva la
// última línea, para que se entienda en la interfaz.
func (in *Installer) runStreaming(command *exec.Cmd) ([]byte, error) {
	reader, writer := io.Pipe()
	command.Stdout, command.Stderr = writer, writer
	if err := command.Start(); err != nil {
		return nil, err
	}
	var output bytes.Buffer
	scanned := make(chan struct{})
	go func() {
		defer close(scanned)
		scanner := bufio.NewScanner(reader)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		scanner.Split(scanLines)
		for scanner.Scan() {
			line := scanner.Text()
			output.WriteString(line + "\n")
			if in.Out != nil {
				fmt.Fprintln(in.Out, line)
			}
			in.Progress.Observe(line)
		}
		io.Copy(io.Discard, reader)
	}()
	err := command.Wait()
	writer.Close()
	<-scanned
	if err != nil {
		last := ""
		for _, line := range strings.Split(strings.TrimSpace(output.String()), "\n") {
			if strings.TrimSpace(line) != "" {
				last = strings.TrimSpace(line)
			}
		}
		return output.Bytes(), fmt.Errorf("%s: %w", last, err)
	}
	return output.Bytes(), nil
}
