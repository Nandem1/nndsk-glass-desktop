// Package tray lleva a la barra del perfil los iconos de bandeja de X11
// (XEmbed), los que usan Wine y las apps antiguas: ocupa la bandeja del sistema
// de XWayland, guarda cada icono en un contenedor fuera de la pantalla y lo
// publica en D-Bus como StatusNotifierItem, como Steam o Discord.
package tray

import (
	"regexp"
	"strings"
)

// Pixmap es un icono de StatusNotifierItem: ARGB32 en orden de red (A R G B).
type Pixmap struct {
	Width  int32
	Height int32
	Data   []byte
}

// pixmapFromImage convierte una imagen ZPixmap de 32 bits por píxel (la de
// GetImage) al formato de StatusNotifierItem. lsbFirst es el orden de bytes de
// las imágenes del servidor X: en x86, B G R A. Con profundidad 24 no hay
// canal alfa y el icono es opaco. visible es falso si el icono es del todo
// transparente (aún no se dibujó).
func pixmapFromImage(data []byte, width, height int, depth byte, lsbFirst bool) (Pixmap, bool) {
	count := width * height
	if width <= 0 || height <= 0 || len(data) < count*4 {
		return Pixmap{}, false
	}
	out := make([]byte, count*4)
	visible := false
	for i := 0; i < count; i++ {
		p := data[i*4 : i*4+4]
		var a, r, g, b byte
		if lsbFirst {
			b, g, r, a = p[0], p[1], p[2], p[3]
		} else {
			a, r, g, b = p[0], p[1], p[2], p[3]
		}
		if depth < 32 {
			a = 255
		}
		if a != 0 {
			visible = true
		}
		out[i*4], out[i*4+1], out[i*4+2], out[i*4+3] = a, r, g, b
	}
	return Pixmap{Width: int32(width), Height: int32(height), Data: out}, visible
}

// cropToContent recorta el icono a la zona con dibujo y la centra en un
// cuadrado: Wine dibuja su icono pequeño (16×16) en una esquina de la ventana
// de 32×32, y sin recortar quedaría diminuto y desplazado en la barra.
func cropToContent(p Pixmap) Pixmap {
	width, height := int(p.Width), int(p.Height)
	left, top, right, bottom := width, height, -1, -1
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if p.Data[(y*width+x)*4] > 8 { // alfa: casi transparente no cuenta
				left, right = min(left, x), max(right, x)
				top, bottom = min(top, y), max(bottom, y)
			}
		}
	}
	if right < 0 {
		return p
	}
	contentWidth, contentHeight := right-left+1, bottom-top+1
	side := max(contentWidth, contentHeight)
	if side == width && side == height {
		return p
	}
	out := make([]byte, side*side*4)
	offsetX, offsetY := (side-contentWidth)/2, (side-contentHeight)/2
	for y := 0; y < contentHeight; y++ {
		from := ((top+y)*width + left) * 4
		to := ((offsetY+y)*side + offsetX) * 4
		copy(out[to:to+contentWidth*4], p.Data[from:from+contentWidth*4])
	}
	return Pixmap{Width: int32(side), Height: int32(side), Data: out}
}

// iconTitle elige el nombre visible del icono: el título de su ventana (Wine
// pone ahí el texto de ayuda de la app), o si no, el de su proceso. En Wine el
// proceso es explorer.exe, que no dice nada de la app.
func iconTitle(windowName string, cmdline []byte, class string) string {
	if name := strings.TrimSpace(windowName); name != "" {
		return name
	}
	return appName(cmdline, class)
}

// appName saca el nombre de la app del proceso dueño del icono. Wine deja en
// argv[0] la ruta de Windows del programa («C:\…\Battle.net.exe»).
func appName(cmdline []byte, class string) string {
	args := strings.Split(strings.TrimRight(string(cmdline), "\x00"), "\x00")
	if len(args) > 0 {
		first := args[0]
		if index := strings.LastIndexAny(first, `\/`); index >= 0 {
			first = first[index+1:]
		}
		if strings.HasSuffix(strings.ToLower(first), ".exe") {
			return first[:len(first)-4]
		}
	}
	if class != "" {
		return class
	}
	if len(args) > 0 && args[0] != "" {
		first := args[0]
		if index := strings.LastIndex(first, "/"); index >= 0 {
			first = first[index+1:]
		}
		return first
	}
	return "App"
}

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

// itemID es el Id del StatusNotifierItem: la barra lo reconoce por el prefijo.
func itemID(name string) string {
	slug := strings.Trim(notSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if slug == "" {
		slug = "app"
	}
	return IDPrefix + slug
}

// IDPrefix marca los iconos que vienen de la bandeja de X11.
const IDPrefix = "nndsk-xembed-"
