pragma Singleton
import QtQuick
import Quickshell
import Quickshell.Io

// El icono de una ventana, el mismo en el Dock, la vista de ventanas y el selector.
// Primero el de su .desktop o el del tema por su clase. Muchas ventanas no dicen qué
// app son: juegos dentro de gamescope, programas de Wine, juegos de Steam sin acceso
// directo. Para esas, `nndsk window-icon` mira el proceso de la ventana y sus hijos
// (Steam, el .exe…) y escribe la ruta de la imagen. Se consulta de una en una y en
// segundo plano, y el resultado (o su ausencia) se recuerda por ventana.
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

    // Dirección de la ventana → ruta de la imagen, o "" si no tiene. Se reemplaza
    // entero en cada resultado para que lo que depende de él se recalcule.
    property var byWindow: ({})
    property var queue: []
    property var asked: ({})

    // Por la dirección de cada ventana, que existe desde que se abre (el PID no:
    // Quickshell solo lo rellena si se le pide una actualización, y descarta la
    // petición si ya hay otra en curso; el binario se lo pregunta a Hyprland). Se
    // recorren en orden de dirección para que el resultado no cambie con la ventana
    // activa; gana la primera que tenga icono.
    function fromProcesses(windows) {
        const addresses = (windows ?? []).map(toplevel => toplevel?.address ?? "").filter(address => address !== "").sort()
        for (const address of addresses) {
            const known = byWindow[address]
            if (known === undefined) {
                request(address)
                return ""
            }
            if (known !== "")
                return known
        }
        return ""
    }

    function request(address) {
        if (asked[address])
            return
        asked[address] = true
        queue.push(address)
        Qt.callLater(next)
    }

    function next() {
        if (resolver.running || queue.length === 0)
            return
        resolver.address = queue.shift()
        resolver.command = ["nndsk", "window-icon", "--address", resolver.address]
        resolver.running = true
    }

    Process {
        id: resolver
        property string address: ""
        stdout: StdioCollector {
            onStreamFinished: {
                const copy = Object.assign({}, icons.byWindow)
                copy[resolver.address] = text.trim()
                icons.byWindow = copy
            }
        }
        onExited: icons.next()
    }
}
