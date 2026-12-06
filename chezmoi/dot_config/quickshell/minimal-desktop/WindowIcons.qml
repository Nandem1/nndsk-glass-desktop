pragma Singleton
import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Io

// El icono de una ventana, el mismo en el Dock, la vista de ventanas y el selector.
// Primero el de su .desktop o el del tema por su clase. Muchas ventanas no dicen qué
// app son: juegos dentro de gamescope, programas de Wine, juegos de Steam sin acceso
// directo. Para esas, `nndsk window-icon` mira el proceso de la ventana y sus hijos
// (Steam, el .exe…) y escribe la ruta de la imagen. Cada ventana se consulta una vez,
// de una en una y en segundo plano, y cada consulta queda en el registro de Quickshell
// (`qs log -c minimal-desktop`).
Singleton {
    id: icons

    // appId de Wayland está desde que se abre la ventana; class de Hyprland puede tardar.
    function appIdOf(toplevel) {
        return toplevel?.wayland?.appId || toplevel?.lastIpcObject?.class || ""
    }

    function entryFor(appId) {
        return appId ? (DesktopEntries.byId(appId) ?? DesktopEntries.heuristicLookup(appId)) : null
    }

    // Icono de una app por su .desktop, su clase o sus ventanas; "" si aún no se sabe
    // o no tiene: quien lo muestra decide qué poner en su lugar.
    function forApp(appId, entry, windows) {
        // Los juegos de Steam sin gamescope tienen la clase steam_app_<id>.
        const game = /^steam_app_(\d+)$/.exec(appId)
        const name = entry?.icon || (game ? "steam_icon_" + game[1] : appId.toLowerCase())
        return (name ? Quickshell.iconPath(name, true) : "") || fromProcesses(windows)
    }

    function forWindow(toplevel) {
        const appId = appIdOf(toplevel)
        return forApp(appId, entryFor(appId), [toplevel])
    }

    // Ventana → ruta de la imagen ("" si no tiene; null mientras se consulta). La
    // clave es el objeto de la ventana y no su dirección: Hyprland reutiliza las
    // direcciones de las ventanas cerradas, pero cada ventana es un objeto nuevo. Un
    // Map no avisa de sus cambios: `revision` lo hace por él.
    readonly property var known: new Map()
    property int revision: 0
    property var queue: []

    // Por las ventanas de la app, en orden de dirección para que el resultado no
    // cambie con la ventana activa: gana la primera que tenga icono. El proceso de
    // cada una se lo pregunta el binario a Hyprland por su dirección (el PID de
    // Quickshell no siempre llega). Una ventana sin escritorio aún no se ha abierto:
    // Quickshell la crea si su título llega antes que el aviso, y Hyprland todavía no
    // la lista; se consulta cuando lo tenga.
    function fromProcesses(windows) {
        void revision
        const opened = (windows ?? []).filter(toplevel => toplevel?.workspace && toplevel.address)
                                      .sort((first, second) => first.address.localeCompare(second.address))
        for (const toplevel of opened) {
            if (!known.has(toplevel)) {
                request(toplevel)
                return ""
            }
            const icon = known.get(toplevel)
            if (icon === null)
                return ""
            if (icon !== "")
                return icon
        }
        return ""
    }

    function request(toplevel) {
        known.set(toplevel, null)
        queue.push(toplevel)
        Qt.callLater(next)
    }

    function next() {
        if (resolver.running || queue.length === 0)
            return
        resolver.toplevel = queue.shift()
        resolver.address = resolver.toplevel.address
        resolver.command = ["nndsk", "window-icon", "--address", resolver.address]
        resolver.running = true
    }

    // Una ventana cerrada sale de la lista: si su consulta seguía en curso, su
    // resultado ya no se guarda.
    Connections {
        target: Hyprland.toplevels
        function onObjectRemovedPost(toplevel) {
            icons.known.delete(toplevel)
            icons.queue = icons.queue.filter(candidate => candidate !== toplevel)
        }
    }

    Process {
        id: resolver
        property var toplevel: null
        property string address: ""
        stdout: StdioCollector { id: found }
        stderr: StdioCollector { id: reason }
        onExited: {
            const icon = found.text.trim()
            console.info("WindowIcons:", resolver.address, icon || "sin icono (" + reason.text.trim() + ")")
            if (icons.known.has(resolver.toplevel)) {
                icons.known.set(resolver.toplevel, icon)
                icons.revision++
            }
            resolver.toplevel = null
            icons.next()
        }
    }
}
