package tui

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"minimal-desktop/installer/internal/installer"
)

// ErrIncomplete indica que la interfaz terminó sin completar lo pedido (un
// paso falló o se interrumpió). La interfaz ya lo explicó: no hay que repetirlo.
var ErrIncomplete = errors.New("no se completó")

// keepLogs es cuántos registros de ejecuciones anteriores se conservan.
const keepLogs = 10

type screen int

const (
	screenSurvey screen = iota
	screenMenu
	screenRunning
	screenDiff
	screenBackups
	screenConfirmRestore
	screenReboot
)

// Estado del equipo leído al abrir.
type survey struct {
	status  installer.Status
	profile *installer.Stage
	session *installer.Stage
	backups []backup
	err     error
	// unplanned: falta chezmoi (equipo nuevo); el perfil y la sesión se
	// calculan al aplicarlos, después de instalar los paquetes.
	unplanned bool
}

type backup struct {
	path     string
	manifest *installer.Manifest
	when     time.Time
}

type stepState int

const (
	stepPending stepState = iota
	stepRunning
	stepOK
	stepFailed
)

// step es un paso de una ejecución: etiqueta corta para la columna, nombre,
// detalle y qué hace.
type step struct {
	label  string
	name   string
	detail string
	note   string // lo que deja el paso al terminar, si vale la pena decirlo
	state  stepState
	run    func(m *Model) tea.Cmd
}

type menuItem struct {
	title, detail string
	action        func(m *Model) (tea.Model, tea.Cmd)
}

// Mensajes internos.
type (
	surveyMsg   survey
	stepDoneMsg struct {
		detail string
		err    error
	}
	// sudoDoneMsg llega cuando termina la pregunta de la contraseña.
	sudoDoneMsg struct{ err error }
)

type Model struct {
	in     *installer.Installer
	screen screen
	width  int
	height int
	spin   spinner.Model
	data   survey
	cursor int

	steps      []step
	current    int
	title      string    // qué se está haciendo ("Instalar todo", "Restaurar…")
	started    time.Time // inicio del paso en curso
	runStarted time.Time // inicio de la ejecución
	hideLive   bool      // la terminal es de sudo mientras pide la contraseña
	interrupt  bool      // se pulsó Ctrl+C una vez durante un paso
	failed     bool
	quitting   bool
	ran        bool // se ejecutó algo: el registro vale la pena
	reboot     bool // al salir, reiniciar el equipo

	log     *bytes.Buffer
	logPath string
	view    viewport.Model
	picked  *backup
	// stopSudo detiene el refresco de la contraseña de sudo.
	stopSudo func()

	// Actualización (nndsk update): de dónde, a qué versión y si se instaló.
	updater   *installer.Updater
	updateDir string
	updateTo  string
	updated   bool
	closeLog  func()
}

// Run abre la interfaz sobre el instalador dado. Escribe un registro completo
// de lo que hace en StateDir y devuelve ErrIncomplete si algo no se completó.
func Run(in *installer.Installer) error {
	model := newModel(in)
	if model.closeLog != nil {
		defer model.closeLog()
	}
	return model.run()
}

// newModel prepara la interfaz: registro, progreso y glifos de la terminal.
func newModel(in *installer.Installer) *Model {
	buffer := &bytes.Buffer{}
	logPath, logFile := openLog(in.StateDir)
	model := &Model{in: in, log: buffer, logPath: logPath, width: 80, height: 24}
	if logFile != nil {
		in.Out = io.MultiWriter(buffer, logFile)
		model.closeLog = func() {
			logFile.Close()
			if !model.ran {
				// Solo se miró: no hace falta guardar un registro.
				os.Remove(logPath)
			}
		}
	} else {
		in.Out = buffer
	}
	in.Err = in.Out
	in.Progress = &installer.Progress{}
	if os.Getenv("TERM") == "linux" {
		useConsoleGlyphs()
	}
	model.spin = spinner.New(spinner.WithSpinner(spinnerSet), spinner.WithStyle(accentStyle))
	return model
}

func (m *Model) run() error {
	_, err := tea.NewProgram(m).Run()
	m.releaseSudo()
	if err != nil {
		return err
	}
	if m.failed {
		return ErrIncomplete
	}
	if m.reboot {
		// systemctl pasa por logind: la sesión local activa puede reiniciar.
		if err := exec.Command("systemctl", "reboot").Run(); err != nil {
			return fmt.Errorf("no se pudo reiniciar (%w); hazlo con: sudo reboot", err)
		}
	}
	return nil
}

// openLog crea el registro de esta ejecución y borra los más antiguos.
func openLog(stateDir string) (string, *os.File) {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return "", nil
	}
	old, _ := filepath.Glob(filepath.Join(stateDir, "registro-*.log"))
	sort.Strings(old)
	for len(old) >= keepLogs {
		os.Remove(old[0])
		old = old[1:]
	}
	path := filepath.Join(stateDir, "registro-"+time.Now().Format("20060102-150405")+".log")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", nil
	}
	fmt.Fprintf(file, "nndsk %s · %s\n\n", "registro", time.Now().Format(time.RFC1123))
	return path, file
}

func (m *Model) Init() tea.Cmd {
	header := "\n" + indentation + accentStyle.Bold(true).Render("nndsk") + "  " +
		mutedStyle.Render("Perfil de escritorio para CachyOS")
	if m.updater != nil {
		return tea.Batch(tea.Println(header+"\n"), m.spin.Tick, m.checkUpdate())
	}
	return tea.Batch(tea.Println(header+"\n"), m.spin.Tick, m.load())
}

func (m *Model) load() tea.Cmd {
	in := m.in
	return func() tea.Msg {
		var data survey
		data.status = installer.CheckStatus(in.Repo, in.Home)
		data.backups = findBackups(in)
		if _, err := exec.LookPath("chezmoi"); err != nil {
			data.unplanned = true
			return surveyMsg(data)
		}
		if data.profile, data.err = in.PlanStage("profile"); data.err != nil {
			return surveyMsg(data)
		}
		data.session, data.err = in.PlanStage("session")
		return surveyMsg(data)
	}
}

func findBackups(in *installer.Installer) []backup {
	entries, _ := filepath.Glob(filepath.Join(in.StateDir, "respaldo-*"))
	var found []backup
	for _, path := range entries {
		manifest, err := installer.ReadManifestFile(path)
		if err != nil || manifest.Applied == nil || manifest.Destination != in.Destination {
			continue
		}
		info, err := os.Stat(filepath.Join(path, "manifest.json"))
		if err != nil {
			continue
		}
		found = append(found, backup{path: path, manifest: manifest, when: info.ModTime()})
	}
	sort.Slice(found, func(i, j int) bool { return found[i].when.After(found[j].when) })
	return found
}

// Actualización

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.view.Width, m.view.Height = max(20, m.width-4), max(5, m.height-4)
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	case updateCheckMsg:
		return m.startUpdate(msg)
	case surveyMsg:
		m.data = survey(msg)
		m.screen = screenMenu
		m.cursor = 0
		return m, tea.Println(m.surveySummary())
	case sudoDoneMsg:
		m.hideLive = false
		if msg.err == nil {
			m.keepSudo()
			return m.finishStep(stepDoneMsg{})
		}
		return m.finishStep(stepDoneMsg{err: errors.New("sudo no aceptó la contraseña o se canceló")})
	case stepDoneMsg:
		return m.finishStep(msg)
	case tea.KeyMsg:
		return m.key(msg)
	}
	if m.screen == screenDiff {
		var cmd tea.Cmd
		m.view, cmd = m.view.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) quit(lines ...string) (tea.Model, tea.Cmd) {
	m.quitting = true
	var cmds []tea.Cmd
	if m.screen == screenDiff {
		cmds = append(cmds, tea.ExitAltScreen)
	}
	if len(lines) > 0 {
		cmds = append(cmds, tea.Println(strings.Join(lines, "\n")))
	}
	return m, tea.Sequence(append(cmds, tea.Quit)...)
}

func (m *Model) key(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		if m.screen != screenRunning {
			return m.quit()
		}
		// Un paso en curso puede quedar a medias: se pide confirmación.
		if !m.interrupt {
			m.interrupt = true
			return m, nil
		}
		m.failed = true
		return m.quit("", block(indentation,
			warnStyle.Render("Interrumpido durante «"+m.steps[m.current].name+"»."),
			faintStyle.Render("Vuelve a ejecutar nndsk para retomar: los pasos hechos no se repiten."),
			faintStyle.Render("Registro: "+m.tilde(m.logPath))), "")
	}
	switch m.screen {
	case screenMenu:
		items := m.menu()
		switch key {
		case "q", "esc":
			return m.quit()
		case "up", "k", "shift+tab":
			m.cursor = (m.cursor + len(items) - 1) % len(items)
		case "down", "j", "tab":
			m.cursor = (m.cursor + 1) % len(items)
		case "enter", " ":
			item := items[m.cursor]
			model, cmd := item.action(m)
			return model, cmd
		}
	case screenDiff:
		switch key {
		case "esc", "q", "enter":
			m.screen = screenMenu
			return m, tea.ExitAltScreen
		}
		var cmd tea.Cmd
		m.view, cmd = m.view.Update(msg)
		return m, cmd
	case screenBackups:
		switch key {
		case "esc", "q":
			m.screen, m.cursor = screenMenu, 0
		case "up", "k":
			m.cursor = (m.cursor + len(m.data.backups) - 1) % len(m.data.backups)
		case "down", "j":
			m.cursor = (m.cursor + 1) % len(m.data.backups)
		case "enter", " ":
			m.picked = &m.data.backups[m.cursor]
			m.screen, m.cursor = screenConfirmRestore, 0
		}
	case screenReboot:
		switch key {
		case "esc", "q", "n":
			m.cursor = 1
			return m.quit(indentation + faintStyle.Render("Cuando quieras: sudo reboot") + "\n")
		case "left", "right", "up", "down", "h", "l", "k", "j", "tab", "shift+tab":
			m.cursor = 1 - m.cursor
		case "enter", " ":
			if m.cursor == 0 {
				m.reboot = true
				return m.quit(indentation + mutedStyle.Render("Reiniciando…") + "\n")
			}
			return m.quit(indentation + faintStyle.Render("Cuando quieras: sudo reboot") + "\n")
		}
	case screenConfirmRestore:
		switch key {
		case "esc", "q", "n":
			m.screen, m.cursor = screenMenu, 0
		case "left", "right", "up", "down", "h", "l", "k", "j", "tab":
			m.cursor = 1 - m.cursor
		case "s", "y":
			m.cursor = 1
			return m.restore()
		case "enter", " ":
			if m.cursor == 1 {
				return m.restore()
			}
			m.screen, m.cursor = screenMenu, 0
		}
	}
	return m, nil
}

func stageName(stage string) string {
	if stage == "session" {
		return "la sesión"
	}
	return "el perfil"
}

func stageLabel(stage string) string {
	if stage == "session" {
		return "Sesión"
	}
	return "Perfil"
}

func backupLabel(item backup) string {
	return fmt.Sprintf("%s · %s · %s", stageLabel(item.manifest.Stage), item.when.Format("2 Jan 15:04"),
		plural(len(item.manifest.Original), "archivo", "archivos"))
}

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
	m.releaseSudo()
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

func (m *Model) releaseSudo() {
	if m.stopSudo != nil {
		m.stopSudo()
		m.stopSudo = nil
	}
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
					if output, err := in.LoginCommand(true).CombinedOutput(); err != nil {
						in.Out.Write(output)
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

func (m *Model) showDiff() (tea.Model, tea.Cmd) {
	var raw bytes.Buffer
	if m.data.profile != nil {
		m.data.profile.Show(&raw)
	}
	if m.data.session != nil {
		m.data.session.Show(&raw)
	}
	width := max(20, m.width-4)
	var styled []string
	for _, line := range strings.Split(strings.TrimRight(raw.String(), "\n"), "\n") {
		line = truncate(line, width)
		switch {
		case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"), strings.HasPrefix(line, "diff --git"):
			styled = append(styled, diffHead.Render(line))
		case strings.HasPrefix(line, "@@"):
			styled = append(styled, diffHunk.Render(line))
		case strings.HasPrefix(line, "+"), strings.HasPrefix(line, "enlace "), strings.HasPrefix(line, "dconf "):
			styled = append(styled, diffAdd.Render(line))
		case strings.HasPrefix(line, "-"):
			styled = append(styled, diffDel.Render(line))
		default:
			styled = append(styled, faintStyle.Render(line))
		}
	}
	m.view = viewport.New(width, max(5, m.height-4))
	m.view.SetContent(strings.Join(styled, "\n"))
	m.screen = screenDiff
	return m, tea.EnterAltScreen
}

func (m *Model) menu() []menuItem {
	var items []menuItem
	if m.pending() > 0 && m.data.err == nil {
		items = append(items, menuItem{"Instalar todo", "paquetes, login, perfil y sesión",
			func(m *Model) (tea.Model, tea.Cmd) { return m.installAll() }})
	}
	if m.data.profile != nil && (!m.data.profile.Empty() || (m.data.session != nil && !m.data.session.Empty())) {
		items = append(items, menuItem{"Ver cambios", "diff con colores, sin aplicar nada",
			func(m *Model) (tea.Model, tea.Cmd) { return m.showDiff() }})
	}
	if len(m.data.backups) > 0 {
		items = append(items, menuItem{"Restaurar un respaldo", plural(len(m.data.backups), "disponible", "disponibles"),
			func(m *Model) (tea.Model, tea.Cmd) { m.cursor = 0; m.screen = screenBackups; return m, nil }})
	}
	items = append(items, menuItem{"Salir", "", func(m *Model) (tea.Model, tea.Cmd) { return m.quit() }})
	return items
}

// pending cuenta las partes que aún no están listas.
func (m *Model) pending() int {
	count := 0
	status := m.data.status
	if len(status.Missing) > 0 || len(status.LoginSteps) > 0 || !status.QuickshellOK || status.HyprGlass != "ok" {
		count++
	}
	if m.data.profile != nil && !m.data.profile.Empty() {
		count++
	}
	if m.data.session != nil && !m.data.session.Empty() {
		count++
	}
	if m.data.unplanned {
		count += 2
	}
	return count
}

// contentWidth es el ancho del texto a la derecha de las etiquetas.
func (m *Model) contentWidth() int {
	return max(30, min(m.width-gutter-2, 72))
}

func (m *Model) tilde(path string) string {
	if m.in.Home != "" && strings.HasPrefix(path, m.in.Home) {
		return "~" + strings.TrimPrefix(path, m.in.Home)
	}
	return path
}

func clock(elapsed time.Duration) string {
	elapsed = elapsed.Round(time.Second)
	return fmt.Sprintf("%d:%02d", int(elapsed.Minutes()), int(elapsed.Seconds())%60)
}

func plural(count int, one, many string) string {
	if count == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", count, many)
}

// Vistas

func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	switch m.screen {
	case screenSurvey:
		text := "Revisando el equipo…"
		if m.updater != nil {
			text = "Buscando actualizaciones…"
		}
		return indentation + m.spin.View() + " " + mutedStyle.Render(text) + "\n"
	case screenMenu:
		return m.menuView()
	case screenRunning:
		if m.hideLive {
			return ""
		}
		return m.runningView()
	case screenDiff:
		return titleStyle.Render(" Cambios pendientes") + faintStyle.Render("  sin aplicar nada") + "\n\n" +
			m.view.View() + "\n" + faintStyle.Render(fmt.Sprintf(" ↑↓ desplazar · esc volver · %d%%", int(m.view.ScrollPercent()*100)))
	case screenBackups:
		return m.backupsView()
	case screenConfirmRestore:
		return m.confirmView()
	case screenReboot:
		lines := append([]string{titleStyle.Render("¿Reiniciar ahora?")},
			options(m.cursor, []string{"Reiniciar ahora", "Más tarde"}, nil)...)
		return block(indentation, lines...) + "\n"
	}
	return ""
}

// joinNames une nombres como en una frase: «a, b y c».
func joinNames(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " y " + names[len(names)-1]
}

// summaryItem es una fila del resumen del equipo.
type summaryItem struct{ mark, name, detail string }

func (m *Model) surveySummary() string {
	if m.data.err != nil {
		lines := []string{warnStyle.Render("No se pudo revisar el equipo")}
		for _, line := range wrap(m.data.err.Error(), m.contentWidth()) {
			lines = append(lines, mutedStyle.Render(line))
		}
		return block(indentation, lines...) + "\n"
	}
	var ready []string
	var lines []string
	for _, item := range m.summaryItems() {
		if item.mark == markOK {
			ready = append(ready, item.name)
			continue
		}
		lines = append(lines, item.mark+" "+textStyle.Render(fmt.Sprintf("%-11s", item.name))+
			mutedStyle.Render(truncate(item.detail, m.contentWidth()-14)))
	}
	if len(ready) > 0 {
		said := "al día"
		if len(lines) == 0 {
			said = "todo al día"
		}
		lines = append([]string{markOK + " " + mutedStyle.Render(truncate(joinNames(ready)+" "+said, m.contentWidth()-2))}, lines...)
	}
	return block(indentation, lines...) + "\n"
}

func (m *Model) summaryItems() []summaryItem {
	status := m.data.status
	var items []summaryItem
	if len(status.Missing) == 0 {
		items = append(items, summaryItem{markOK, "Paquetes", "todos instalados"})
	} else {
		items = append(items, summaryItem{markPending, "Paquetes", plural(len(status.Missing), "por instalar", "por instalar")})
	}
	switch {
	case !status.QuickshellExists:
		items = append(items, summaryItem{markPending, "Quickshell", "se instala y compila para Qt"})
	case status.QuickshellOK:
		items = append(items, summaryItem{markOK, "Quickshell", "compilado para Qt " + status.QtVersion})
	default:
		items = append(items, summaryItem{markPending, "Quickshell", "se recompila para Qt " + status.QtVersion})
	}
	switch status.HyprGlass {
	case "ok":
		items = append(items, summaryItem{markOK, "HyprGlass", "compilado para Hyprland " + strings.SplitN(status.HyprlandVersion, "-", 2)[0]})
	case "mismatch":
		items = append(items, summaryItem{markPending, "HyprGlass", "se recompila para el Hyprland instalado"})
	default:
		items = append(items, summaryItem{markPending, "HyprGlass", "se compila; sin él, desenfoque Kawase"})
	}
	if len(status.LoginSteps) == 0 {
		items = append(items, summaryItem{markOK, "Login", "pantalla de login del perfil"})
	} else {
		items = append(items, summaryItem{markPending, "Login", "por instalar"})
	}
	if m.data.unplanned {
		items = append(items, summaryItem{markPending, "Perfil", "se prepara tras instalar los paquetes"},
			summaryItem{markPending, "Sesión", "se prepara tras instalar los paquetes"})
	} else {
		items = append(items, stageItem("Perfil", m.data.profile), stageItem("Sesión", m.data.session))
	}
	return items
}

func stageItem(name string, stage *installer.Stage) summaryItem {
	if stage == nil || stage.Empty() {
		return summaryItem{markOK, name, "al día"}
	}
	var parts []string
	if files := countFiles(stage); files > 0 {
		parts = append(parts, plural(files, "archivo", "archivos"))
	}
	if len(stage.Links) > 0 {
		parts = append(parts, plural(len(stage.Links), "unidad", "unidades"))
	}
	if len(stage.Preferences) > 0 {
		parts = append(parts, plural(len(stage.Preferences), "preferencia", "preferencias"))
	}
	return summaryItem{markPending, name, strings.Join(parts, ", ") + " por aplicar"}
}

func countFiles(stage *installer.Stage) int {
	count := len(stage.Texts)
	for _, line := range strings.Split(string(stage.Diff), "\n") {
		if strings.HasPrefix(line, "diff --git") {
			count++
		}
	}
	return count
}

// options dibuja una lista de opciones con la elegida resaltada.
func options(cursor int, titles, details []string) []string {
	width := 0
	for _, title := range titles {
		width = max(width, len([]rune(title)))
	}
	var lines []string
	for index, title := range titles {
		padded := title + strings.Repeat(" ", width-len([]rune(title)))
		if index == cursor {
			detail := ""
			if index < len(details) && details[index] != "" {
				detail = "  " + details[index]
			}
			lines = append(lines, accentStyle.Render(radioOn)+" "+textStyle.Render(padded)+faintStyle.Render(detail))
		} else {
			lines = append(lines, faintStyle.Render(radioOff)+" "+mutedStyle.Render(padded))
		}
	}
	return lines
}

func (m *Model) menuView() string {
	question := "¿Qué hacemos?"
	if m.pending() == 0 {
		question = "Todo al día. ¿Algo más?"
	}
	var titles, details []string
	for _, item := range m.menu() {
		titles, details = append(titles, item.title), append(details, item.detail)
	}
	lines := append([]string{titleStyle.Render(question)}, options(m.cursor, titles, details)...)
	return block(indentation, lines...) + "\n"
}

func (m *Model) backupsView() string {
	var titles []string
	for _, item := range m.data.backups {
		titles = append(titles, backupLabel(item))
	}
	start := 0
	if visible := max(3, m.height-8); len(titles) > visible {
		start = min(max(0, m.cursor-visible+1), len(titles)-visible)
		titles = titles[start : start+visible]
	}
	lines := append([]string{titleStyle.Render("¿Cuál restauramos?") + faintStyle.Render("  el más reciente arriba")},
		options(m.cursor-start, titles, nil)...)
	return block(indentation, lines...) + "\n"
}

func (m *Model) confirmView() string {
	question := fmt.Sprintf("¿Devolver %s al estado del %s?", stageName(m.picked.manifest.Stage),
		m.picked.when.Format("2 Jan 15:04"))
	lines := []string{titleStyle.Render(question),
		faintStyle.Render("Se niega si después cambiaste los mismos archivos.")}
	lines = append(lines, options(m.cursor, []string{"No", "Sí, restaurar"}, nil)...)
	return block(indentation, lines...) + "\n"
}

func (m *Model) runningView() string {
	item := m.steps[m.current]
	head := indentation + m.spin.View() + " " + textStyle.Render(item.name)
	if item.detail != "" {
		head += faintStyle.Render("  " + truncate(item.detail, m.contentWidth()-len([]rune(item.name))-4))
	}
	lines := []string{head}
	for _, line := range m.progressLines(m.contentWidth()) {
		lines = append(lines, indentation+line)
	}
	if m.interrupt {
		lines = append(lines, "")
		for _, line := range wrap("Este paso sigue en curso e interrumpirlo puede dejarlo a medias. Pulsa Ctrl+C otra vez para salir igual.", m.contentWidth()) {
			lines = append(lines, indentation+warnStyle.Render(line))
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// progressLines muestra, bajo el paso en curso, el tiempo transcurrido con la
// fase, una barra (con el contador real cuando lo hay: archivos compilados,
// paquetes) y la última línea de salida, para que se vea que avanza.
func (m *Model) progressLines(width int) []string {
	phase, done, total, line := m.in.Progress.Snapshot()
	elapsed := time.Since(m.started)
	// Los pasos cortos no necesitan nada más que el indicador.
	if phase == "" && line == "" && elapsed < 3*time.Second {
		return nil
	}
	head := clock(elapsed)
	if phase != "" {
		head += " · " + phase
	}
	lines := []string{mutedStyle.Render(truncate(head, width))}
	if total > 0 {
		fraction := float64(done) / float64(total)
		label := fmt.Sprintf(" %3d %%  %d/%d", int(fraction*100), done, total)
		if m.in.Progress.IsBytes() {
			label = fmt.Sprintf(" %3d %%  %s de %s", int(fraction*100),
				strings.TrimSuffix(megabytes(int64(done)), " MB"), megabytes(int64(total)))
		}
		bar := max(10, width-len(label))
		filled := min(bar, int(fraction*float64(bar)+0.5))
		lines = append(lines, accentStyle.Render(strings.Repeat(barFull, filled))+
			faintStyle.Render(strings.Repeat(barEmpty, bar-filled))+mutedStyle.Render(label))
	} else if phase != "" {
		// Sin contador (HyprGlass, descargas): un tramo que se desliza de lado a
		// lado, para que se vea que sigue trabajando.
		bar := max(10, width-8)
		segment := max(4, bar/6)
		travel := bar - segment
		step := int(elapsed.Seconds()*8) % (2 * travel)
		if step > travel {
			step = 2*travel - step
		}
		lines = append(lines, faintStyle.Render(strings.Repeat(barEmpty, step))+
			accentStyle.Render(strings.Repeat(barFull, segment))+faintStyle.Render(strings.Repeat(barEmpty, travel-step)))
	}
	if line != "" {
		if m.in.Home != "" {
			line = strings.ReplaceAll(line, m.in.Home, "~")
		}
		lines = append(lines, faintStyle.Render(truncate(line, width)))
	}
	return lines
}
