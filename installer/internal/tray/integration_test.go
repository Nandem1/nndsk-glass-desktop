package tray

// Prueba de punta a punta, sin pantalla: necesita un servidor X de pruebas
// (Xvfb) y un bus de sesión propio. Por ejemplo:
//
//	Xvfb :97 -screen 0 1280x720x24 &
//	NNDSK_TRAY_TEST_DISPLAY=:97 dbus-run-session -- go test ./internal/tray -run Integration -v
//
// Simula la barra (un StatusNotifierWatcher) y una app como Wine: una ventana
// que pide acoplarse a la bandeja, dibuja un icono de color y escucha clics.

import (
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

type fakeWatcher struct {
	mu    sync.Mutex
	items []string
}

func (w *fakeWatcher) RegisterStatusNotifierItem(service string) *dbus.Error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.items = append(w.items, service)
	return nil
}

func (w *fakeWatcher) list() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string(nil), w.items...)
}

// fakeBar simula la barra: un StatusNotifierWatcher en el bus de la prueba.
func fakeBar(t *testing.T) (*dbus.Conn, *fakeWatcher) {
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { bus.Close() })
	watcher := &fakeWatcher{}
	bus.Export(watcher, watcherPath, watcherInterface)
	if reply, err := bus.RequestName(watcherService, dbus.NameFlagDoNotQueue); err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("no se pudo simular la barra: %v", err)
	}
	return bus, watcher
}

func waitFor(t *testing.T, what string, check func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if check() {
			return
		}
	}
	t.Fatalf("no ocurrió: %s", what)
}

func TestIntegrationWineLikeIcon(t *testing.T) {
	display := os.Getenv("NNDSK_TRAY_TEST_DISPLAY")
	if display == "" {
		t.Skip("sin NNDSK_TRAY_TEST_DISPLAY (Xvfb) no se prueba de punta a punta")
	}
	t.Setenv("DISPLAY", display)
	t.Setenv("NNDSK_TRAY_CLICK_AT", "100,100")

	bus, watcher := fakeBar(t)

	// La bandeja.
	go Run(io.Discard)

	// La app: espera a que haya bandeja y pide acoplarse.
	x, err := xgb.NewConnDisplay(display)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	screen := xproto.Setup(x).DefaultScreen(x)
	atom := func(name string) xproto.Atom {
		reply, err := xproto.InternAtom(x, false, uint16(len(name)), name).Reply()
		if err != nil {
			t.Fatal(err)
		}
		return reply.Atom
	}
	selection := atom("_NET_SYSTEM_TRAY_S0")
	var tray xproto.Window
	waitFor(t, "la bandeja ocupa _NET_SYSTEM_TRAY_S0", func() bool {
		owner, err := xproto.GetSelectionOwner(x, selection).Reply()
		tray = owner.Owner
		return err == nil && tray != 0
	})

	window, _ := xproto.NewWindowId(x)
	xproto.CreateWindow(x, screen.RootDepth, window, screen.Root, 0, 0, 32, 32, 0,
		xproto.WindowClassInputOutput, screen.RootVisual, xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{0x2e86de, xproto.EventMaskButtonPress | xproto.EventMaskButtonRelease | xproto.EventMaskExposure})
	class := "prueba\x00Bandeja-Wine\x00"
	xproto.ChangeProperty(x, xproto.PropModeReplace, window, xproto.AtomWmClass, xproto.AtomString, 8,
		uint32(len(class)), []byte(class))
	info := binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(nil, 0), 1) // versión 0, mapeado
	xproto.ChangeProperty(x, xproto.PropModeReplace, window, atom("_XEMBED_INFO"), atom("_XEMBED_INFO"), 32, 2, info)
	dock := xproto.ClientMessageEvent{Format: 32, Window: tray, Type: atom("_NET_SYSTEM_TRAY_OPCODE"),
		Data: xproto.ClientMessageDataUnionData32New([]uint32{0, systemTrayRequestDock, uint32(window), 0, 0})}
	xproto.SendEvent(x, false, tray, xproto.EventMaskNoEvent, string(dock.Bytes()))

	// Los clics que recibe la app.
	var mu sync.Mutex
	var buttons []string
	go func() {
		for {
			event, err := x.WaitForEvent()
			if event == nil && err == nil {
				return
			}
			mu.Lock()
			switch e := event.(type) {
			case xproto.ButtonPressEvent:
				buttons = append(buttons, "pulsar "+string('0'+byte(e.Detail)))
			case xproto.ButtonReleaseEvent:
				buttons = append(buttons, "soltar "+string('0'+byte(e.Detail)))
			}
			mu.Unlock()
		}
	}()

	waitFor(t, "el icono se registra en la barra", func() bool { return len(watcher.list()) == 1 })
	service := watcher.list()[0]
	item := bus.Object(service, sniPath)

	get := func(property string) dbus.Variant {
		value, err := item.GetProperty(sniInterface + "." + property)
		if err != nil {
			t.Fatalf("%s: %v", property, err)
		}
		return value
	}
	if id := get("Id").Value().(string); !strings.HasPrefix(id, IDPrefix) {
		t.Errorf("Id = %q", id)
	}
	if title := get("Title").Value().(string); title != "Bandeja-Wine" {
		t.Errorf("Title = %q", title)
	}
	if menu := get("Menu").Value().(dbus.ObjectPath); menu != "/NO_DBUSMENU" {
		t.Errorf("Menu = %q", menu)
	}

	// La imagen: el azul con que se pintó la ventana, opaco.
	waitFor(t, "el icono tiene imagen", func() bool {
		var pixmaps []Pixmap
		return get("IconPixmap").Store(&pixmaps) == nil && len(pixmaps) == 1 && len(pixmaps[0].Data) > 0
	})
	var pixmaps []Pixmap
	get("IconPixmap").Store(&pixmaps)
	center := pixmaps[0].Data[(16*32+16)*4:][:4]
	if center[0] != 0xff || center[1] != 0x2e || center[2] != 0x86 || center[3] != 0xde {
		t.Errorf("píxel central ARGB %x, se esperaba ff2e86de", center)
	}

	// Los clics llegan a la app: izquierdo, derecho (menú propio) y rueda.
	for _, call := range []struct {
		method string
		args   []any
	}{
		{"Activate", []any{int32(0), int32(0)}},
		{"SecondaryActivate", []any{int32(0), int32(0)}},
		{"Scroll", []any{int32(1), "vertical"}},
	} {
		if err := item.Call(sniInterface+"."+call.method, 0, call.args...).Err; err != nil {
			t.Fatalf("%s: %v", call.method, err)
		}
		time.Sleep(150 * time.Millisecond)
	}
	waitFor(t, "la app recibe los tres clics", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(buttons) >= 6
	})
	mu.Lock()
	got := strings.Join(buttons, ", ")
	mu.Unlock()
	if got != "pulsar 1, soltar 1, pulsar 3, soltar 3, pulsar 4, soltar 4" {
		t.Errorf("clics recibidos: %s", got)
	}

	// Cuando la app cierra, su conexión con el bus se va y el icono desaparece.
	xproto.DestroyWindow(x, window)
	x.Sync()
	waitFor(t, "el icono deja el bus al cerrar la app", func() bool {
		var owner string
		err := bus.BusObject().Call("org.freedesktop.DBus.GetNameOwner", 0, service).Store(&owner)
		return err != nil
	})
}

// Una app GTK (Gtk.StatusIcon) no acepta clics enviados directamente: se usa
// XTest. Necesita Python con GTK 3 y la app de prueba en NNDSK_TRAY_TEST_GTK.
func TestIntegrationGtkIcon(t *testing.T) {
	display, app := os.Getenv("NNDSK_TRAY_TEST_DISPLAY"), os.Getenv("NNDSK_TRAY_TEST_GTK")
	if display == "" || app == "" {
		t.Skip("sin NNDSK_TRAY_TEST_DISPLAY y NNDSK_TRAY_TEST_GTK no se prueba con GTK")
	}
	t.Setenv("DISPLAY", display)
	t.Setenv("NNDSK_TRAY_CLICK_AT", "200,200")
	bus, watcher := fakeBar(t)
	go Run(io.Discard)
	time.Sleep(300 * time.Millisecond)

	logPath := t.TempDir() + "/app.log"
	command := exec.Command("python3", "-I", app, logPath)
	command.Env = append(os.Environ(), "GDK_BACKEND=x11")
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer command.Process.Kill()

	waitFor(t, "el icono GTK se registra", func() bool { return len(watcher.list()) >= 1 })
	item := bus.Object(watcher.list()[0], sniPath)
	time.Sleep(500 * time.Millisecond)
	for _, method := range []string{"Activate", "SecondaryActivate"} {
		if err := item.Call(sniInterface+"."+method, 0, int32(0), int32(0)).Err; err != nil {
			t.Fatal(err)
		}
		time.Sleep(400 * time.Millisecond)
	}
	waitFor(t, "la app GTK recibe clic izquierdo y derecho", func() bool {
		data, _ := os.ReadFile(logPath)
		return strings.Contains(string(data), "activar") && strings.Contains(string(data), "menu")
	})
}
