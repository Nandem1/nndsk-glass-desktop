package tui

// Ejecución de pasos: sudo, planes (Instalar todo, aplicar, restaurar) y el
// resumen final.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"minimal-desktop/installer/internal/installer"
)

func (m *Model) restore() (tea.Model, tea.Cmd) {
	picked := m.picked
	m.title = "Restaurar"
	return m.start([]step{{label: "restaurar", name: "Restaurar " + stageName(picked.manifest.Stage),
		detail: picked.when.Format("2 Jan 15:04"),
		run: func(m *Model) tea.Cmd {
			in := m.in
			return background(func() (string, error) {
				unlock, err := in.Lock()
				if err != nil {
					return "", err
				}
				defer unlock()
				return "estado anterior recuperado", in.Restore(picked.path, picked.manifest)
			})
		}}})
}

// background ejecuta trabajo fuera del bucle de la interfaz.
func background(work func() (string, error)) tea.Cmd {
	return func() tea.Msg {
		detail, err := work()
		return stepDoneMsg{detail: detail, err: err}
	}
}

// keepSudo renueva la contraseña de sudo cada minuto mientras dura la
// ejecución: compilar Quickshell tarda más que su vigencia (5 minutos).
func (m *Model) keepSudo() {
	m.stopKeepalive()
	m.elevated = true
	done := make(chan struct{})
	m.stopSudo = func() { close(done) }
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				exec.Command("sudo", "-n", "-v").Run()
			}
		}
	}()
}

func (m *Model) stopKeepalive() {
	if m.stopSudo != nil {
		m.stopSudo()
		m.stopSudo = nil
	}
}

// releaseSudo, al salir: deja de renovar la contraseña y la olvida (sudo -k),
// para que ningún otro programa use sudo sin pedirla en los minutos que le
// quedaban. Tras actualizar, el nndsk nuevo la hereda y la olvida él al salir.
func (m *Model) releaseSudo() {
	m.stopKeepalive()
	if m.elevated && !m.handOffSudo {
		exec.Command("sudo", "-k").Run()
	}
	m.elevated = false
}

// Ejecución de pasos

func (m *Model) start(steps []step) (tea.Model, tea.Cmd) {
	m.steps, m.current, m.failed, m.interrupt = steps, 0, false, false
	m.ran = true
	m.screen = screenRunning
	m.runStarted = time.Now()
	fmt.Fprintf(m.in.Out, "== %s ==\n", m.title)
	m.steps[0].state = stepRunning
	m.beginStep()
	return m, tea.Batch(m.spin.Tick, m.steps[0].run(m))
}

func (m *Model) beginStep() {
	m.started = time.Now()
	m.in.Progress.Reset()
	fmt.Fprintf(m.in.Out, "\n-- %s --\n", m.steps[m.current].name)
}

func (m *Model) finishStep(msg stepDoneMsg) (tea.Model, tea.Cmd) {
	current := &m.steps[m.current]
	elapsed := time.Since(m.started)
	current.note = msg.detail
	if msg.err != nil {
		current.state = stepFailed
		m.failed = true
		m.releaseSudo()
		fmt.Fprintf(m.in.Out, "ERROR: %v\n", msg.err)
		// Solo el perfil y la sesión tienen respaldo y se deshacen al fallar.
		note := "Lo hecho en los pasos anteriores se mantiene; vuelve a ejecutar nndsk para retomar."
		if current.label == "perfil" || current.label == "sesión" {
			note = "Lo aplicado en este paso se restauró: nada quedó a medias."
		}
		if errors.Is(msg.err, installer.ErrNotRestored) {
			note = "Quedaron cambios a medias. Vuelve a ejecutar nndsk para completarlos, o restaura el respaldo indicado."
		}
		lines := []string{warnStyle.Render(current.name + " no se completó")}
		for _, line := range wrap(msg.err.Error(), m.contentWidth()) {
			lines = append(lines, mutedStyle.Render(line))
		}
		lines = append(lines, "")
		for _, line := range wrap(note, m.contentWidth()) {
			lines = append(lines, faintStyle.Render(line))
		}
		if m.logPath != "" {
			lines = append(lines, faintStyle.Render("Registro completo: "+m.tilde(m.logPath)))
		}
		return m.quit(m.stepLine(*current, elapsed), "", block(indentation, lines...), "")
	}
	current.state = stepOK
	done := m.stepLine(*current, elapsed)
	m.current++
	m.interrupt = false
	if m.current >= len(m.steps) {
		m.releaseSudo()
		if m.needsReboot() {
			// Se pregunta. Dentro de un escritorio (hay ventanas abiertas) la
			// opción marcada es "Más tarde", para que un Enter de más no cierre nada.
			m.screen, m.cursor = screenReboot, 0
			if os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("DISPLAY") != "" {
				m.cursor = 1
			}
			return m, tea.Println(done + "\n\n" + m.finalBlock() + "\n")
		}
		return m.quit(done, "", m.finalBlock(), "")
	}
	m.steps[m.current].state = stepRunning
	m.beginStep()
	// En orden: la línea del paso terminado antes que el siguiente, que puede
	// ceder la terminal (sudo) y dejarla sin imprimir.
	return m, tea.Sequence(tea.Println(done), m.steps[m.current].run(m))
}

// reportInterrupted dice cómo quedó la etapa que se estaba escribiendo al salir.
func (m *Model) reportInterrupted(outcome error) {
	switch {
	case errors.Is(outcome, installer.ErrNotRestored):
		fmt.Println(indentation + outcome.Error())
	case errors.Is(outcome, installer.ErrInterrupted):
		fmt.Println(indentation + "Se restauró el estado previo de ese paso.")
	}
}

// stepLine es la línea fija que deja un paso al terminar.
func (m *Model) stepLine(item step, elapsed time.Duration) string {
	mark := markOK
	if item.state == stepFailed {
		mark = markFail
	}
	text := mark + " " + textStyle.Render(item.name)
	var extra []string
	if item.note != "" {
		extra = append(extra, item.note)
	}
	if elapsed >= 2*time.Second {
		extra = append(extra, clock(elapsed))
	}
	if len(extra) > 0 {
		text += faintStyle.Render("  " + truncate(strings.Join(extra, " · "), m.contentWidth()-len([]rune(item.name))-4))
	}
	return indentation + text
}

// finalBlock resume la ejecución y dice qué sigue.
func (m *Model) finalBlock() string {
	lines := []string{okStyle.Bold(true).Render("Listo") + faintStyle.Render("  "+clock(time.Since(m.runStarted)))}
	if m.updater != nil {
		m.updated = true
		m.handOffSudo = true
		lines = append(lines, mutedStyle.Render("nndsk "+shortVersion(m.updateTo)+" instalado. Ahora se abre nndsk para aplicar los cambios del perfil."))
		if m.logPath != "" {
			lines = append(lines, faintStyle.Render("Registro en "+m.tilde(filepath.Dir(m.logPath))))
		}
		return block(indentation, lines...)
	}
	for _, line := range strings.Split(m.log.String(), "\n") {
		switch {
		case strings.HasPrefix(line, "Hyprland recargó"), strings.HasPrefix(line, "Quickshell recargó"),
			strings.HasPrefix(line, "Quickshell se reinició"), strings.HasPrefix(line, "La bandeja de X11"):
			lines = append(lines, mutedStyle.Render(line))
		case strings.HasPrefix(line, "AVISO"):
			lines = append(lines, warnStyle.Render(line))
		}
	}
	var next []string
	if m.needsReboot() {
		next = append(next, "El login del perfil aparece al reiniciar el equipo.")
	}
	if m.title == "Instalar todo" && len(next) == 0 {
		next = append(next, "La sesión del perfil toma efecto al volver a iniciar sesión.")
	}
	for _, line := range next {
		lines = append(lines, mutedStyle.Render(line))
	}
	if m.logPath != "" {
		lines = append(lines, faintStyle.Render("Registro en "+m.tilde(filepath.Dir(m.logPath))))
	}
	return block(indentation, lines...)
}

// needsReboot: el login nuevo solo aparece al reiniciar (greetd lee su
// configuración al arrancar).
func (m *Model) needsReboot() bool {
	for _, item := range m.steps {
		if item.label == "login" && item.state == stepOK {
			return true
		}
	}
	return false
}

// Planes

// installAll arma "Instalar todo": solo los pasos que hacen falta y una sola
// contraseña.
func (m *Model) installAll() (tea.Model, tea.Cmd) {
	status := m.data.status
	var steps []step
	if len(status.Missing) > 0 || len(status.LoginSteps) > 0 || !status.QuickshellOK {
		steps = append(steps, step{label: "clave", name: "Contraseña de administrador", run: askSudo})
	}
	if missing := status.Missing; len(missing) > 0 {
		steps = append(steps, step{label: "paquetes", name: "Paquetes",
			detail: plural(len(missing), "paquete", "paquetes") + " y actualización del sistema",
			run: func(m *Model) tea.Cmd {
				in := m.in
				return background(func() (string, error) { return in.InstallPackages(missing) })
			}})
	}
	// Se deciden al ejecutarse: en un equipo nuevo, Quickshell y Hyprland
	// recién quedan instalados en el paso anterior.
	if !status.QuickshellOK {
		steps = append(steps, step{label: "quickshell", name: "Quickshell", detail: "compilar para el Qt del sistema",
			run: func(m *Model) tea.Cmd { return background(m.in.EnsureQuickshell) }})
	}
	if status.HyprGlass != "ok" {
		steps = append(steps, step{label: "vidrio", name: "HyprGlass", detail: "vidrio de las superficies flotantes",
			run: func(m *Model) tea.Cmd {
				in := m.in
				return background(func() (string, error) {
					detail, err := in.EnsureHyprGlass()
					if err != nil {
						// No es grave: el perfil usa Kawase sin él.
						fmt.Fprintln(in.Out, "AVISO: HyprGlass no se pudo compilar; se usa el desenfoque Kawase.", err)
						return "no se pudo compilar; se usa Kawase", nil
					}
					return detail, nil
				})
			}})
	}
	steps = append(steps, step{label: "perfil", name: "Perfil", detail: "configuración, temas y preferencias",
		run: func(m *Model) tea.Cmd { return m.applyStage("profile") }})
	if len(status.LoginSteps) > 0 {
		// Después del perfil: el login copia el shell ya generado.
		steps = append(steps, step{label: "login", name: "Login", detail: "pantalla de login del perfil",
			run: func(m *Model) tea.Cmd {
				in := m.in
				return background(func() (string, error) {
					in.Progress.Phase("Instalando el login en " + installer.GreeterDir)
					output, err := in.LoginCommand(true).CombinedOutput()
					in.Out.Write(output)
					if err != nil {
						return "", fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
					}
					return "", nil
				})
			}})
	}
	steps = append(steps, step{label: "sesión", name: "Sesión", detail: "shell, portapapeles, polkit, fondo y bloqueo",
		run: func(m *Model) tea.Cmd { return m.applyStage("session") }})
	m.title = "Instalar todo"
	return m.start(steps)
}

// askSudo pide la contraseña una vez, alineada con la transcripción. Si sudo
// ya la tiene vigente, no pregunta.
func askSudo(m *Model) tea.Cmd {
	if exec.Command("sudo", "-n", "-v").Run() == nil {
		return func() tea.Msg { return sudoDoneMsg{} }
	}
	m.hideLive = true
	prompt := indentation + "Contraseña de administrador: "
	return tea.Sequence(
		tea.Println(indentation+mutedStyle.Render("nndsk necesita permisos de administrador.")),
		tea.ExecProcess(exec.Command("sudo", "-v", "-p", prompt), func(err error) tea.Msg { return sudoDoneMsg{err: err} }),
	)
}

func (m *Model) applyStage(name string) tea.Cmd {
	in := m.in
	return background(func() (string, error) {
		unlock, err := in.Lock()
		if err != nil {
			return "", err
		}
		defer unlock()
		if name == "session" {
			if err := in.CheckSessionReady(); err != nil {
				return "", err
			}
		}
		stage, err := in.PlanStage(name)
		if err != nil {
			return "", err
		}
		if stage.Empty() {
			return "ya estaba al día", nil
		}
		backup, err := in.ApplyStage(stage)
		if err != nil {
			return "", err
		}
		fmt.Fprintln(in.Out, "Respaldo: "+backup)
		return "", nil
	})
}
