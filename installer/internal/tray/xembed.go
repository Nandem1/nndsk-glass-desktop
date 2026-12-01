package tray

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/composite"
	"github.com/jezek/xgb/damage"
	"github.com/jezek/xgb/xfixes"
	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"
)

// iconSize es el tamaño al que se pide dibujar cada icono (la barra lo
// escala): 32 px se ven nítidos también con escala de pantalla 2.
const iconSize = 32

// Los contenedores viven fuera de toda pantalla; solo se acercan al cursor un
// instante para recibir un clic.
const offscreen = -10000

// Mensajes de la bandeja (System Tray Protocol) y de XEmbed.
const (
	systemTrayRequestDock = 0
	xembedEmbeddedNotify  = 0
	xembedMapped          = 1 << 0
)

// ErrTrayTaken: otra bandeja de X11 ya está en marcha (por ejemplo, la de un
// escritorio completo); no se le quita.
var ErrTrayTaken = errors.New("otra bandeja del sistema ya está activa en X11")

type icon struct {
	window    xproto.Window // la ventana del icono (de la app)
	container xproto.Window // la nuestra, donde se acopla
	damage    damage.Damage
	name      string
	item      *item
	pid       uint32 // proceso dueño (_NET_WM_PID)
	wine      bool   // el dueño es Wine: el nombre sale de la ventana de la app
	pending   bool   // hay una captura programada
	hidden    bool
	// direct: la ventana escucha clics (como las de Wine) y se le envían
	// directamente; si no (GTK), se inyectan con XTest, que necesita el puntero
	// de verdad encima, como cuando se hace clic en la barra.
	direct     bool
	redirected bool // el contenedor lo redirigimos nosotros (X sin compositor)
}

// Proxy es la bandeja de X11 que publica sus iconos en D-Bus.
type Proxy struct {
	x        *xgb.Conn
	root     xproto.Window
	manager  xproto.Window
	visual   xproto.Visualid // ARGB de 32 bits, si lo hay
	depth    byte
	colormap xproto.Colormap
	lsbFirst bool
	atoms    map[string]xproto.Atom
	icons    map[xproto.Window]*icon
	log      io.Writer
	verbose  bool // NNDSK_TRAY_DEBUG=1: registra capturas y cambios de estado

	clicks   chan click
	presses  chan click // segunda fase del clic, cuando X ya sabe qué hay bajo el puntero
	captures chan xproto.Window
	restores chan xproto.Window
	titles   chan xproto.Window
	watcher  chan struct{}
}

// Run ocupa la bandeja de X11 de DISPLAY y atiende sus iconos hasta que se
// cierre la conexión con X o otra bandeja la reclame.
func Run(log io.Writer) error {
	x, err := xgb.NewConn()
	if err != nil {
		return fmt.Errorf("no se pudo conectar con X11 (DISPLAY=%q): %w", os.Getenv("DISPLAY"), err)
	}
	defer x.Close()
	for name, init := range map[string]func(*xgb.Conn) error{
		"Composite": composite.Init, "Damage": damage.Init, "XFIXES": xfixes.Init, "XTEST": xtest.Init,
	} {
		if err := init(x); err != nil {
			return fmt.Errorf("X11 sin la extensión %s: %w", name, err)
		}
	}
	// Damage necesita que se declare la versión de XFIXES que se usa.
	xfixes.QueryVersion(x, 5, 0).Reply()
	damage.QueryVersion(x, 1, 1).Reply()

	setup := xproto.Setup(x)
	screen := setup.DefaultScreen(x)
	p := &Proxy{
		x: x, root: screen.Root, depth: screen.RootDepth, visual: screen.RootVisual,
		lsbFirst: setup.ImageByteOrder == xproto.ImageOrderLSBFirst,
		atoms:    map[string]xproto.Atom{}, icons: map[xproto.Window]*icon{}, log: log,
		verbose: os.Getenv("NNDSK_TRAY_DEBUG") == "1",
		clicks:  make(chan click, 16), presses: make(chan click, 16), captures: make(chan xproto.Window, 64),
		restores: make(chan xproto.Window, 16), titles: make(chan xproto.Window, 16), watcher: make(chan struct{}, 1),
	}
	for _, name := range []string{
		fmt.Sprintf("_NET_SYSTEM_TRAY_S%d", x.DefaultScreen), "_NET_SYSTEM_TRAY_OPCODE",
		"_NET_SYSTEM_TRAY_ORIENTATION", "_NET_SYSTEM_TRAY_VISUAL", "MANAGER", "_XEMBED",
		"_XEMBED_INFO", "_NET_WM_PID", "WM_CLASS", "_NET_WM_NAME", "UTF8_STRING",
	} {
		reply, err := xproto.InternAtom(x, false, uint16(len(name)), name).Reply()
		if err != nil {
			return err
		}
		p.atoms[strings.TrimSuffix(name, fmt.Sprint(x.DefaultScreen))] = reply.Atom
	}
	p.findARGB(screen)
	if err := p.claim(); err != nil {
		return err
	}
	stopWatcher := p.watchWatcher()
	defer stopWatcher()
	fmt.Fprintln(log, "Bandeja de X11 lista: los iconos de Wine y de apps antiguas se publican en la barra.")
	return p.loop()
}

// findARGB busca un visual TrueColor de 32 bits para que los iconos tengan
// transparencia (se anuncia en _NET_SYSTEM_TRAY_VISUAL).
func (p *Proxy) findARGB(screen *xproto.ScreenInfo) {
	for _, depth := range screen.AllowedDepths {
		if depth.Depth != 32 {
			continue
		}
		for _, visual := range depth.Visuals {
			if visual.Class == xproto.VisualClassTrueColor {
				colormap, err := xproto.NewColormapId(p.x)
				if err != nil {
					return
				}
				if xproto.CreateColormapChecked(p.x, xproto.ColormapAllocNone, colormap, p.root, visual.VisualId).Check() != nil {
					return
				}
				p.visual, p.depth, p.colormap = visual.VisualId, 32, colormap
				return
			}
		}
	}
}

// claim toma la selección _NET_SYSTEM_TRAY_S<n> y lo anuncia (MANAGER).
func (p *Proxy) claim() error {
	selection := p.atoms["_NET_SYSTEM_TRAY_S"]
	if owner, err := xproto.GetSelectionOwner(p.x, selection).Reply(); err == nil && owner.Owner != 0 {
		return ErrTrayTaken
	}
	var err error
	if p.manager, err = xproto.NewWindowId(p.x); err != nil {
		return err
	}
	err = xproto.CreateWindowChecked(p.x, p.depth, p.manager, p.root, offscreen, offscreen, 1, 1, 0,
		xproto.WindowClassInputOutput, p.visual,
		xproto.CwBackPixel|xproto.CwBorderPixel|xproto.CwOverrideRedirect|xproto.CwEventMask|xproto.CwColormap,
		[]uint32{0, 0, 1, xproto.EventMaskStructureNotify | xproto.EventMaskPropertyChange, uint32(p.colormapOrRoot())}).Check()
	if err != nil {
		return err
	}
	cardinal := func(value uint32) []byte { return binary.LittleEndian.AppendUint32(nil, value) }
	xproto.ChangeProperty(p.x, xproto.PropModeReplace, p.manager, p.atoms["_NET_SYSTEM_TRAY_ORIENTATION"],
		xproto.AtomCardinal, 32, 1, cardinal(0))
	xproto.ChangeProperty(p.x, xproto.PropModeReplace, p.manager, p.atoms["_NET_SYSTEM_TRAY_VISUAL"],
		xproto.AtomVisualid, 32, 1, cardinal(uint32(p.visual)))
	xproto.SetSelectionOwner(p.x, p.manager, selection, xproto.TimeCurrentTime)
	owner, err := xproto.GetSelectionOwner(p.x, selection).Reply()
	if err != nil || owner.Owner != p.manager {
		return ErrTrayTaken
	}
	p.clientMessage(p.root, p.atoms["MANAGER"], xproto.EventMaskStructureNotify,
		[5]uint32{uint32(xproto.TimeCurrentTime), uint32(selection), uint32(p.manager)})
	return nil
}

func (p *Proxy) debug(format string, args ...any) {
	if p.verbose {
		fmt.Fprintf(p.log, "[debug %s] "+format+"\n", append([]any{time.Now().Format("15:04:05.000")}, args...)...)
	}
}

func (p *Proxy) colormapOrRoot() xproto.Colormap {
	if p.colormap != 0 {
		return p.colormap
	}
	return xproto.Setup(p.x).DefaultScreen(p.x).DefaultColormap
}

func (p *Proxy) clientMessage(to xproto.Window, kind xproto.Atom, mask uint32, data [5]uint32) {
	event := xproto.ClientMessageEvent{Format: 32, Window: to, Type: kind,
		Data: xproto.ClientMessageDataUnionData32New(data[:])}
	xproto.SendEvent(p.x, false, to, mask, string(event.Bytes()))
}

// loop atiende, en un solo hilo, los eventos de X y lo que llega de D-Bus.
func (p *Proxy) loop() error {
	events := make(chan xgb.Event, 64)
	go func() {
		defer close(events)
		for {
			event, err := p.x.WaitForEvent()
			if event == nil && err == nil {
				return // conexión cerrada
			}
			if event != nil {
				events <- event
			}
		}
	}()
	for {
		select {
		case event, ok := <-events:
			if !ok {
				return errors.New("se cerró la conexión con X11")
			}
			if done := p.handle(event); done != nil {
				return done
			}
		case c := <-p.clicks:
			p.click(c)
		case c := <-p.presses:
			p.press(c)
		case window := <-p.captures:
			if icon := p.icons[window]; icon != nil {
				icon.pending = false
				p.capture(icon)
			}
		case window := <-p.titles:
			if icon := p.icons[window]; icon != nil {
				p.refreshTitle(icon)
			}
		case window := <-p.restores:
			if icon := p.icons[window]; icon != nil {
				p.move(icon.container, offscreen, offscreen)
			}
		case <-p.watcher:
			for _, icon := range p.icons {
				icon.item.register()
			}
		}
	}
}

func (p *Proxy) handle(event xgb.Event) error {
	switch e := event.(type) {
	case xproto.ClientMessageEvent:
		if e.Window == p.manager && e.Type == p.atoms["_NET_SYSTEM_TRAY_OPCODE"] && e.Format == 32 &&
			e.Data.Data32[1] == systemTrayRequestDock {
			p.dock(xproto.Window(e.Data.Data32[2]))
		}
	case damage.NotifyEvent:
		window := xproto.Window(e.Drawable)
		damage.Subtract(p.x, e.Damage, 0, 0)
		if icon := p.icons[window]; icon != nil && !icon.pending {
			icon.pending = true
			time.AfterFunc(40*time.Millisecond, func() { p.captures <- window })
		}
	case xproto.DestroyNotifyEvent:
		p.undock(e.Window)
	case xproto.ReparentNotifyEvent:
		if icon := p.icons[e.Window]; icon != nil && e.Parent != icon.container {
			p.undock(e.Window)
		}
	case xproto.PropertyNotifyEvent:
		if icon := p.icons[e.Window]; icon != nil && e.Atom == p.atoms["_XEMBED_INFO"] {
			p.applyMapped(icon)
		}
	case xproto.ConfigureNotifyEvent:
		// La app cambió el tamaño de su icono: se devuelve al acordado.
		if icon := p.icons[e.Window]; icon != nil && (e.Width != iconSize || e.Height != iconSize) {
			xproto.ConfigureWindow(p.x, icon.window, xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
				[]uint32{iconSize, iconSize})
		}
	case xproto.SelectionClearEvent:
		return errors.New("otra bandeja del sistema reclamó X11")
	}
	return nil
}

// dock acopla el icono de una app en un contenedor propio y lo publica.
func (p *Proxy) dock(window xproto.Window) {
	if _, known := p.icons[window]; known || window == 0 {
		return
	}
	container, err := xproto.NewWindowId(p.x)
	if err != nil {
		return
	}
	err = xproto.CreateWindowChecked(p.x, p.depth, container, p.root, offscreen, offscreen, iconSize, iconSize, 0,
		xproto.WindowClassInputOutput, p.visual,
		xproto.CwBackPixel|xproto.CwBorderPixel|xproto.CwOverrideRedirect|xproto.CwEventMask|xproto.CwColormap,
		[]uint32{0, 0, 1, xproto.EventMaskSubstructureNotify, uint32(p.colormapOrRoot())}).Check()
	if err != nil {
		fmt.Fprintln(p.log, "No se pudo crear el contenedor del icono:", err)
		return
	}
	xproto.ChangeWindowAttributes(p.x, window, xproto.CwEventMask,
		[]uint32{xproto.EventMaskStructureNotify | xproto.EventMaskPropertyChange})
	// Si nndsk tray termina, X devuelve el icono a la raíz en vez de destruirlo.
	xproto.ChangeSaveSet(p.x, xproto.SetModeInsert, window)
	xproto.ReparentWindow(p.x, window, container, 0, 0)
	xproto.ConfigureWindow(p.x, window, xproto.ConfigWindowWidth|xproto.ConfigWindowHeight, []uint32{iconSize, iconSize})
	p.clientMessage(window, p.atoms["_XEMBED"], xproto.EventMaskNoEvent,
		[5]uint32{uint32(xproto.TimeCurrentTime), xembedEmbeddedNotify, 0, uint32(container), 0})
	xproto.MapWindow(p.x, container)

	icon := &icon{window: window, container: container, direct: p.wantsButtons(window, 4)}
	icon.name, icon.pid = p.appNameOf(window)
	_, icon.wine = environValue(icon.pid, "WINEPREFIX")
	if title := wineAppTitle(icon.pid); title != "" {
		icon.name = title
	}
	if icon.damage, err = damage.NewDamageId(p.x); err == nil {
		damage.Create(p.x, icon.damage, xproto.Drawable(window), damage.ReportLevelNonEmpty)
	}
	if icon.item, err = publish(uint32(window), itemID(icon.name), icon.name, p.clicks); err != nil {
		fmt.Fprintln(p.log, "No se pudo publicar el icono en D-Bus:", err)
		xproto.DestroyWindow(p.x, container)
		return
	}
	p.icons[window] = icon
	p.applyMapped(icon)
	fmt.Fprintf(p.log, "Icono acoplado: %s (ventana 0x%x)\n", icon.name, window)
	p.debug("%s: clics %s", icon.name, map[bool]string{true: "directos", false: "con XTest"}[icon.direct])
	time.AfterFunc(80*time.Millisecond, func() { p.captures <- window })
	if icon.wine {
		time.AfterFunc(2*time.Second, func() { p.titles <- window })
	}
}

// applyMapped sigue _XEMBED_INFO: la app decide si su icono se ve.
func (p *Proxy) applyMapped(icon *icon) {
	mapped := true
	if reply, err := xproto.GetProperty(p.x, false, icon.window, p.atoms["_XEMBED_INFO"],
		xproto.GetPropertyTypeAny, 0, 2).Reply(); err == nil && reply.ValueLen >= 2 && len(reply.Value) >= 8 {
		mapped = binary.LittleEndian.Uint32(reply.Value[4:8])&xembedMapped != 0
		p.debug("_XEMBED_INFO de 0x%x: %x", icon.window, reply.Value)
	}
	if mapped {
		xproto.MapWindow(p.x, icon.window)
	} else {
		xproto.UnmapWindow(p.x, icon.window)
	}
	if icon.hidden == !mapped {
		return
	}
	icon.hidden = !mapped
	p.debug("%s: visible=%v", icon.name, mapped)
	if icon.hidden {
		icon.item.setStatus("Passive")
	} else {
		icon.item.setStatus("Active")
	}
}

func (p *Proxy) undock(window xproto.Window) {
	icon := p.icons[window]
	if icon == nil {
		return
	}
	delete(p.icons, window)
	icon.item.close()
	xproto.DestroyWindow(p.x, icon.container)
	fmt.Fprintf(p.log, "Icono retirado: %s\n", icon.name)
}

// capture lee la imagen del icono y la publica. XWayland (sin raíz) redirige
// las ventanas de primer nivel, como el contenedor: su pixmap ya tiene el icono
// dibujado aunque esté fuera de la pantalla. En un servidor X sin redirección
// se lee la ventana del icono directamente.
func (p *Proxy) capture(icon *icon) {
	drawable := xproto.Drawable(icon.window)
	if pixmap, err := xproto.NewPixmapId(p.x); err == nil {
		named := composite.NameWindowPixmapChecked(p.x, icon.container, pixmap).Check() == nil
		if !named && !icon.redirected {
			// Un servidor X sin compositor (X11 clásico, Xvfb): se redirige aquí.
			icon.redirected = composite.RedirectWindowChecked(p.x, icon.container, composite.RedirectManual).Check() == nil
			named = icon.redirected && composite.NameWindowPixmapChecked(p.x, icon.container, pixmap).Check() == nil
		}
		if named {
			drawable = xproto.Drawable(pixmap)
			defer xproto.FreePixmap(p.x, pixmap)
		}
	}
	geometry, err := xproto.GetGeometry(p.x, drawable).Reply()
	if err != nil || geometry.Width == 0 || geometry.Height == 0 {
		return
	}
	image, err := xproto.GetImage(p.x, xproto.ImageFormatZPixmap, drawable, 0, 0,
		geometry.Width, geometry.Height, 0xffffffff).Reply()
	if err != nil {
		p.debug("%s: GetImage falló: %v", icon.name, err)
		return
	}
	// La transparencia depende de la ventana del icono, no del contenedor: una
	// ventana de 24 bits dentro del contenedor de 32 deja el alfa indefinido.
	depth := image.Depth
	if own, err := xproto.GetGeometry(p.x, xproto.Drawable(icon.window)).Reply(); err == nil && own.Depth < depth {
		depth = own.Depth
	}
	p.debug("%s: imagen %dx%d profundidad %d (icono %d), %d bytes", icon.name, geometry.Width, geometry.Height, image.Depth, depth, len(image.Data))
	if pixels, visible := pixmapFromImage(image.Data, int(geometry.Width), int(geometry.Height),
		depth, p.lsbFirst); visible {
		icon.item.setIcon(cropToContent(pixels))
	}
}

// refreshTitle sigue el nombre de una app de Wine: su icono suele llegar antes
// que su ventana principal, y el título cambia («Battle.net Login» y luego
// «Battle.net»). Se revisa cada 5 s mientras el icono exista: un solo ciclo
// por icono, que se corta cuando se retira (el canal ya no lo encuentra).
func (p *Proxy) refreshTitle(icon *icon) {
	if !icon.wine {
		return
	}
	if title := wineAppTitle(icon.pid); title != "" && title != icon.name {
		p.debug("nombre de la app: %s -> %s", icon.name, title)
		icon.name = title
		icon.item.setTitle(title)
	}
	window := icon.window
	time.AfterFunc(5*time.Second, func() { p.titles <- window })
}

// click lleva el contenedor bajo el cursor y mueve allí el puntero de X; el
// botón se inyecta un momento después (press): si va enseguida, X aún no sabe
// que el contenedor está bajo el puntero y el primer clic se pierde. Las apps
// abren sus menús donde está el puntero.
func (p *Proxy) click(c click) {
	icon := p.icons[xproto.Window(c.icon)]
	if icon == nil || icon.hidden {
		return
	}
	x, y, ok := clickPosition()
	if !ok {
		if pointer, err := xproto.QueryPointer(p.x, p.root).Reply(); err == nil {
			x, y = int(pointer.RootX), int(pointer.RootY)
		}
	}
	p.move(icon.container, x-iconSize/2, y-iconSize/2)
	xproto.ConfigureWindow(p.x, icon.container, xproto.ConfigWindowStackMode, []uint32{xproto.StackModeAbove})
	xproto.GetInputFocus(p.x).Reply() // espera a que X aplique lo anterior
	if icon.direct {
		p.sendButton(icon, c.button, x, y)
		window := icon.window
		time.AfterFunc(250*time.Millisecond, func() { p.restores <- window })
		return
	}
	xtest.FakeInput(p.x, xproto.MotionNotify, 0, 0, p.root, int16(x), int16(y), 0)
	xproto.GetInputFocus(p.x).Reply()
	time.AfterFunc(60*time.Millisecond, func() { p.presses <- c })
}

func (p *Proxy) press(c click) {
	icon := p.icons[xproto.Window(c.icon)]
	if icon == nil {
		return
	}
	xtest.FakeInput(p.x, xproto.ButtonPress, c.button, 0, p.root, 0, 0, 0)
	xtest.FakeInput(p.x, xproto.ButtonRelease, c.button, 0, p.root, 0, 0, 0)
	xproto.GetInputFocus(p.x).Reply()
	window := icon.window
	time.AfterFunc(250*time.Millisecond, func() { p.restores <- window })
}

// sendButton envía el clic (pulsar y soltar) directamente a la ventana del
// icono, en su centro: no depende de dónde esté el puntero.
func (p *Proxy) sendButton(icon *icon, button byte, x, y int) {
	for _, press := range []bool{true, false} {
		event := xproto.ButtonPressEvent{
			Detail: xproto.Button(button), Time: xproto.TimeCurrentTime, Root: p.root, Event: icon.window,
			RootX: int16(x), RootY: int16(y), EventX: iconSize / 2, EventY: iconSize / 2, SameScreen: true,
		}
		mask := uint32(xproto.EventMaskButtonPress)
		data := event.Bytes()
		if !press {
			event.State = uint16(xproto.ButtonMask1) << (button - 1) // el botón seguía pulsado
			release := xproto.ButtonReleaseEvent(event)
			data, mask = release.Bytes(), xproto.EventMaskButtonRelease
		}
		xproto.SendEvent(p.x, false, icon.window, mask, string(data))
	}
	xproto.GetInputFocus(p.x).Reply()
}

// wantsButtons dice si la ventana (o alguna hija, hasta depth niveles) pide
// eventos de botón: entonces acepta clics enviados directamente.
func (p *Proxy) wantsButtons(window xproto.Window, depth int) bool {
	const buttons = xproto.EventMaskButtonPress | xproto.EventMaskButtonRelease
	if attributes, err := xproto.GetWindowAttributes(p.x, window).Reply(); err == nil &&
		attributes.AllEventMasks&buttons != 0 {
		return true
	}
	if depth == 0 {
		return false
	}
	tree, err := xproto.QueryTree(p.x, window).Reply()
	if err != nil {
		return false
	}
	for _, child := range tree.Children {
		if p.wantsButtons(child, depth-1) {
			return true
		}
	}
	return false
}

// clickPosition es donde está el cursor; NNDSK_TRAY_CLICK_AT="x,y" la fija
// (para pruebas, sin mover el ratón de nadie).
func clickPosition() (int, int, bool) {
	if fixed := os.Getenv("NNDSK_TRAY_CLICK_AT"); fixed != "" {
		var x, y int
		if _, err := fmt.Sscanf(fixed, "%d,%d", &x, &y); err == nil {
			return x, y, true
		}
	}
	return hyprlandCursor()
}

func (p *Proxy) move(window xproto.Window, x, y int) {
	xproto.ConfigureWindow(p.x, window, xproto.ConfigWindowX|xproto.ConfigWindowY,
		[]uint32{uint32(int32(x)), uint32(int32(y))})
}

// appNameOf: el nombre de la app, por el título de la ventana, su proceso
// (_NET_WM_PID) o su WM_CLASS; y el proceso.
func (p *Proxy) appNameOf(window xproto.Window) (string, uint32) {
	class := ""
	if reply, err := xproto.GetProperty(p.x, false, window, xproto.AtomWmClass, xproto.AtomString, 0, 64).Reply(); err == nil {
		if parts := strings.Split(strings.TrimRight(string(reply.Value), "\x00"), "\x00"); len(parts) == 2 {
			class = parts[1]
		}
	}
	var cmdline []byte
	var pid uint32
	if reply, err := xproto.GetProperty(p.x, false, window, p.atoms["_NET_WM_PID"], xproto.AtomCardinal, 0, 1).Reply(); err == nil &&
		len(reply.Value) >= 4 {
		pid = binary.LittleEndian.Uint32(reply.Value)
		cmdline, _ = os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	}
	title := p.windowName(window)
	p.debug("0x%x: título %q, clase %q, proceso %q", window, title, class,
		strings.ReplaceAll(strings.TrimRight(string(cmdline), "\x00"), "\x00", " "))
	return iconTitle(title, cmdline, class), pid
}

// windowName lee _NET_WM_NAME (UTF-8) o, si falta, WM_NAME.
func (p *Proxy) windowName(window xproto.Window) string {
	for _, atom := range []xproto.Atom{p.atoms["_NET_WM_NAME"], xproto.AtomWmName} {
		if reply, err := xproto.GetProperty(p.x, false, window, atom, xproto.GetPropertyTypeAny, 0, 256).Reply(); err == nil &&
			len(reply.Value) > 0 {
			return string(reply.Value)
		}
	}
	return ""
}

// watchWatcher avisa cuando la barra (StatusNotifierWatcher) aparece de nuevo,
// por ejemplo tras reiniciar el shell, para volver a registrar los iconos.
func (p *Proxy) watchWatcher() func() {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return func() {}
	}
	conn.AddMatchSignal(dbus.WithMatchInterface("org.freedesktop.DBus"),
		dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, watcherService))
	signals := make(chan *dbus.Signal, 8)
	conn.Signal(signals)
	go func() {
		for signal := range signals {
			if len(signal.Body) == 3 {
				if owner, _ := signal.Body[2].(string); owner != "" {
					select {
					case p.watcher <- struct{}{}:
					default:
					}
				}
			}
		}
	}()
	return func() { conn.Close() }
}
