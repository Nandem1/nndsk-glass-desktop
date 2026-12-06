pragma Singleton
import QtQuick
import Quickshell
import Quickshell.Hyprland

// El orden de uso de las ventanas, la última enfocada primero: lo comparten el Dock
// (su clic va a la última ventana usada de la app) y Alt+Tab. Se guarda por ventana
// (su objeto) y no por dirección: Hyprland da a una ventana nueva la dirección de la
// que se acaba de cerrar, y con la dirección como clave la nueva heredaba su puesto.
Singleton {
    id: windows

    property var order: []

    // Puesto de una ventana. Las que no se han enfocado desde que arrancó el shell
    // van al final, en el orden de uso que lleva Hyprland.
    function rank(toplevel) {
        const index = order.indexOf(toplevel)
        return index < 0 ? order.length + (toplevel?.lastIpcObject?.focusHistoryID ?? 0) : index
    }

    function focused(toplevel) {
        if (toplevel)
            order = [toplevel, ...order.filter(candidate => candidate !== toplevel)].slice(0, 200)
    }

    function closed(toplevel) {
        if (order.includes(toplevel))
            order = order.filter(candidate => candidate !== toplevel)
    }

    // Un singleton se crea la primera vez que se usa, quizá después de varios cambios
    // de foco: empieza por la ventana activa; las demás, por el orden de Hyprland.
    Component.onCompleted: focused(Hyprland.activeToplevel)

    Connections {
        target: Hyprland
        function onActiveToplevelChanged() {
            windows.focused(Hyprland.activeToplevel)
        }
    }

    Connections {
        target: Hyprland.toplevels
        function onObjectRemovedPost(toplevel) {
            windows.closed(toplevel)
        }
    }
}
