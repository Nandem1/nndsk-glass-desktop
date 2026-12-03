import QtQuick
import Quickshell
import Quickshell.Wayland

// Velo oscuro tras el centro de notificaciones, para que se lea sobre cualquier
// ventana: más denso a la derecha y desvanecido hacia la izquierda y la barra.
// HyprGlass desenfoca en proporción a la opacidad de cada punto (ver
// minimal-hyprglass.lua); sin él solo oscurece. Deja pasar los clics.
PanelWindow {
    id: scrim

    required property Theme palette

    color: "transparent"
    anchors { top: true; right: true; bottom: true }
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: Math.min(620, (screen?.width ?? 1920) / 3)
    mask: Region {}
    // Top queda por debajo del centro, que va en Overlay.
    WlrLayershell.layer: WlrLayer.Top
    WlrLayershell.namespace: "minimal-desktop-notification-scrim"
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.None

    // Se pinta pequeño y se estira: es un degradado suave.
    Canvas {
        width: 155
        height: 135
        // El alto llega después de mostrar la capa. Antes de eso no se pinta: un
        // degradado fuera de rango deja el lienzo inservible.
        readonly property real target: scrim.height
        onTargetChanged: requestPaint()
        transform: Scale { xScale: scrim.width / 155; yScale: scrim.height / 135 }
        onPaint: {
            if (scrim.height < 4 * scrim.palette.barHeight)
                return
            const ctx = getContext("2d")
            ctx.globalCompositeOperation = "source-over"
            ctx.clearRect(0, 0, width, height)
            const across = ctx.createLinearGradient(0, 0, width, 0)
            across.addColorStop(0, Qt.alpha(scrim.palette.scrim, 0))
            across.addColorStop(0.25, Qt.alpha(scrim.palette.scrim, scrim.palette.scrim.a * 0.3))
            across.addColorStop(0.55, scrim.palette.scrim)
            across.addColorStop(1, scrim.palette.scrim)
            ctx.fillStyle = across
            ctx.fillRect(0, 0, width, height)
            ctx.globalCompositeOperation = "destination-in"
            const down = ctx.createLinearGradient(0, 0, 0, height)
            // Nada sobre la barra: el desenfoque la borraría.
            const barEnd = scrim.palette.barHeight / scrim.height
            down.addColorStop(0, "rgba(0,0,0,0)")
            down.addColorStop(barEnd, "rgba(0,0,0,0)")
            down.addColorStop(barEnd + 0.07, "rgba(0,0,0,1)")
            down.addColorStop(1, "rgba(0,0,0,1)")
            ctx.fillStyle = down
            ctx.fillRect(0, 0, width, height)
        }
    }
}
