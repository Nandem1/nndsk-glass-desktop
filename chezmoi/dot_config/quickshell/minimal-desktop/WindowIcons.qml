pragma Singleton
import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Io

// El icono de una ventana, el mismo en el Dock, la vista de ventanas y el selector.
// Primero el de su .desktop o el del tema por su clase. Muchas ventanas no dicen qué
// app son: juegos dentro de gamescope, programas de Wine, juegos de Steam sin acceso
// directo. Para esas, `nndsk window-icon` mira el proceso de la ventana y sus hijos
// (Steam, el .exe…) y escribe la ruta de la imagen. Se consulta de una en una y en
// segundo plano, y el resultado (o su ausencia) se recuerda por PID.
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

    // PID → ruta de la imagen, o "" si no tiene. Se reemplaza entero en cada
    // resultado para que lo que depende de él se recalcule.
    property var byPid: ({})
    property var queue: []
    property var asked: ({})
    property var refreshedWindows: ({})

    // Por los procesos de las ventanas, de menor a mayor PID: el primero que tenga
    // icono (estable aunque cambie la ventana activa). El PID está en lastIpcObject,
    // que Hyprland solo rellena al pedir una actualización: se pide una vez por
    // ventana sin PID (otra vez no, para no entrar en bucle).
    function fromProcesses(windows) {
        const pids = []
        let missing = false
        for (const toplevel of windows ?? []) {
            const pid = toplevel?.lastIpcObject?.pid ?? 0
            if (pid > 0) {
                if (!pids.includes(pid))
                    pids.push(pid)
            } else if (toplevel && !refreshedWindows[toplevel.address]) {
                refreshedWindows[toplevel.address] = true
                missing = true
            }
        }
        if (missing)
            Qt.callLater(Hyprland.refreshToplevels)
        pids.sort((a, b) => a - b)
        for (const pid of pids) {
            const known = byPid[pid]
            if (known === undefined) {
                request(pid)
                return ""
            }
            if (known !== "")
                return known
        }
        return ""
    }

    function request(pid) {
        if (asked[pid])
            return
        asked[pid] = true
        queue.push(pid)
        Qt.callLater(next)
    }

    function next() {
        if (resolver.running || queue.length === 0)
            return
        resolver.pid = queue.shift()
        resolver.command = ["nndsk", "window-icon", "--pid", String(resolver.pid)]
        resolver.running = true
    }

    Process {
        id: resolver
        property int pid: 0
        stdout: StdioCollector {
            onStreamFinished: {
                const copy = Object.assign({}, icons.byPid)
                copy[resolver.pid] = text.trim()
                icons.byPid = copy
            }
        }
        onExited: icons.next()
    }
}
