import QtQuick
import Quickshell.Hyprland

// Cierra un panel al pulsar fuera de él. Se arma un poco después de abrir: si se
// abre con un clic en la barra, el puntero aún está fuera del panel y Hyprland lo
// cerraría al instante.
HyprlandFocusGrab {
    id: grab

    required property var panel   // ventana con close()
    property bool armed: false

    windows: [panel]
    active: panel.visible && armed
    onCleared: panel.close()

    property Connections watcher: Connections {
        target: grab.panel
        function onVisibleChanged() {
            grab.armed = false
            if (grab.panel.visible)
                grab.timer.restart()
        }
    }
    property Timer timer: Timer {
        interval: 250
        onTriggered: grab.armed = grab.panel.visible
    }
}
