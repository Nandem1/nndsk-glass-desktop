package tui

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
	// elevated: esta ejecución validó sudo y lo olvida al salir, salvo con
	// handOffSudo (el nndsk nuevo tras actualizar, que lo hereda).
	elevated, handOffSudo bool

	// Actualización (nndsk update): de dónde, a qué versión y si se instaló.
	updater   *installer.Updater
	updateDir string
	updateTo  string
	updated   bool
	upToDate  bool // nndsk update: el paquete ya era la última versión

	onlyPending bool // RunPending: sin cabecera, y salir si no hay nada pendiente
	closeLog    func()
}

// Run abre la interfaz sobre el instalador dado. Escribe un registro completo
// de lo que hace en StateDir y devuelve ErrIncomplete si algo no se completó.
// SudoHandoffEnv avisa al nndsk que sigue a una actualización de que la
// contraseña de sudo vigente es de esta ejecución: la olvidará al salir.
const SudoHandoffEnv = "NNDSK_SUDO_HANDOFF"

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
	if os.Getenv(SudoHandoffEnv) == "1" {
		model.elevated = true
		os.Unsetenv(SudoHandoffEnv)
	}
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
	// Se salió con una etapa a medio escribir: se espera a que se deshaga.
	running := m.current < len(m.steps) && m.steps[m.current].state == stepRunning
	if outcome := m.in.Settle(); running {
		m.reportInterrupted(outcome)
	}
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
	if m.onlyPending {
		return tea.Batch(m.spin.Tick, m.load())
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
		if err != nil || manifest.RolledBack || manifest.Destination != in.Destination {
			continue
		}
		info, err := os.Stat(filepath.Join(path, "manifest.json"))
		if err != nil {
			continue
		}
		found = append(found, backup{path: path, manifest: manifest, when: info.ModTime()})
	}
	sort.Slice(found, func(i, j int) bool { return found[i].when.After(found[j].when) })
	// De las aplicaciones cortadas solo sirve la última: si se aplicó algo
	// después, volver a ella mezclaría dos estados (queda para --restore).
	return slices.DeleteFunc(found, func(item backup) bool {
		return item.manifest.Interrupted() && item.path != found[0].path
	})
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
		if m.onlyPending && m.data.err == nil && m.pending() == 0 {
			return m.quit()
		}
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
