package tray

import (
	"fmt"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	sniInterface     = "org.kde.StatusNotifierItem"
	sniPath          = dbus.ObjectPath("/StatusNotifierItem")
	watcherService   = "org.kde.StatusNotifierWatcher"
	watcherPath      = dbus.ObjectPath("/StatusNotifierWatcher")
	watcherInterface = "org.kde.StatusNotifierWatcher"
)

// Botones de X11 que se envían al icono.
const (
	buttonLeft        = 1
	buttonMiddle      = 2
	buttonRight       = 3
	buttonScrollUp    = 4
	buttonScrollDown  = 5
	buttonScrollLeft  = 6
	buttonScrollRight = 7
)

// click es un clic que la barra pidió sobre un icono.
type click struct {
	icon   uint32
	button byte
}

// item es un icono publicado. Cada uno tiene su propia conexión al bus: la
// barra solo sabe que un icono se fue cuando se cierra la conexión que lo
// registró.
type item struct {
	conn  *dbus.Conn
	props *prop.Properties
}

// sniObject atiende los métodos que llama la barra (StatusNotifierItem).
// Quickshell no tiene un "menú contextual" para estos iconos: su clic derecho
// llega como SecondaryActivate y aquí es el clic derecho de X11, que abre el
// menú propio de la app.
type sniObject struct {
	icon   uint32
	clicks chan<- click
}

func (o *sniObject) send(button byte) *dbus.Error {
	select {
	case o.clicks <- click{o.icon, button}:
	default: // la cola está llena: se descarta el clic, no se bloquea el bus
	}
	return nil
}

func (o *sniObject) Activate(x, y int32) *dbus.Error          { return o.send(buttonLeft) }
func (o *sniObject) SecondaryActivate(x, y int32) *dbus.Error { return o.send(buttonRight) }
func (o *sniObject) ContextMenu(x, y int32) *dbus.Error       { return o.send(buttonRight) }
func (o *sniObject) Scroll(delta int32, orientation string) *dbus.Error {
	switch {
	case orientation == "horizontal" && delta > 0:
		return o.send(buttonScrollRight)
	case orientation == "horizontal":
		return o.send(buttonScrollLeft)
	case delta > 0:
		return o.send(buttonScrollUp)
	default:
		return o.send(buttonScrollDown)
	}
}

// toolTip es la firma (sa(iiay)ss) de la propiedad ToolTip.
type toolTip struct {
	IconName    string
	Pixmaps     []Pixmap
	Title       string
	Description string
}

// publish abre una conexión, exporta el icono y lo registra en la barra.
func publish(icon uint32, id, title string, clicks chan<- click) (*item, error) {
	conn, err := dbus.SessionBusPrivate()
	if err != nil {
		return nil, err
	}
	if err := conn.Auth(nil); err != nil {
		conn.Close()
		return nil, err
	}
	if err := conn.Hello(); err != nil {
		conn.Close()
		return nil, err
	}
	object := &sniObject{icon: icon, clicks: clicks}
	if err := conn.Export(object, sniPath, sniInterface); err != nil {
		conn.Close()
		return nil, err
	}
	properties, err := prop.Export(conn, sniPath, prop.Map{sniInterface: {
		"Category":            {Value: "ApplicationStatus"},
		"Id":                  {Value: id},
		"Title":               {Value: title},
		"Status":              {Value: "Active"},
		"WindowId":            {Value: int32(0)},
		"IconName":            {Value: ""},
		"IconThemePath":       {Value: ""},
		"IconPixmap":          {Value: []Pixmap{}},
		"OverlayIconName":     {Value: ""},
		"OverlayIconPixmap":   {Value: []Pixmap{}},
		"AttentionIconName":   {Value: ""},
		"AttentionIconPixmap": {Value: []Pixmap{}},
		"AttentionMovieName":  {Value: ""},
		"ToolTip":             {Value: toolTip{Pixmaps: []Pixmap{}, Title: title}},
		"ItemIsMenu":          {Value: false},
		"Menu":                {Value: dbus.ObjectPath("/NO_DBUSMENU")},
	}})
	if err != nil {
		conn.Close()
		return nil, err
	}
	node := &introspect.Node{Name: string(sniPath), Interfaces: []introspect.Interface{
		introspect.IntrospectData, prop.IntrospectData,
	}}
	conn.Export(introspect.NewIntrospectable(node), sniPath, "org.freedesktop.DBus.Introspectable")
	it := &item{conn: conn, props: properties}
	it.register()
	return it, nil
}

// register anuncia el icono a la barra. Si aún no está (o se reinició), se
// repite cuando vuelva (Proxy.watchWatcher).
func (it *item) register() error {
	call := it.conn.Object(watcherService, watcherPath).Call(
		watcherInterface+".RegisterStatusNotifierItem", 0, it.conn.Names()[0])
	return call.Err
}

func (it *item) setIcon(pixmap Pixmap) {
	it.props.SetMust(sniInterface, "IconPixmap", []Pixmap{pixmap})
	it.conn.Emit(sniPath, sniInterface+".NewIcon")
}

func (it *item) setTitle(title string) {
	it.props.SetMust(sniInterface, "Title", title)
	it.props.SetMust(sniInterface, "ToolTip", toolTip{Pixmaps: []Pixmap{}, Title: title})
	it.conn.Emit(sniPath, sniInterface+".NewTitle")
	it.conn.Emit(sniPath, sniInterface+".NewToolTip")
}

func (it *item) setStatus(status string) {
	it.props.SetMust(sniInterface, "Status", status)
	it.conn.Emit(sniPath, sniInterface+".NewStatus", status)
}

func (it *item) close() {
	it.conn.Close()
}

func (it *item) String() string {
	return fmt.Sprint(it.conn.Names())
}
