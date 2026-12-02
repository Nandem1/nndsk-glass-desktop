import QtQuick
import Quickshell
import Quickshell.Io

// Iconos de programas de Wine (juegos de Faugus, Battle.net…), que no instalan
// su icono en el tema pero lo llevan dentro del .exe. `nndsk exe-icon` lo saca a
// una caché y escribe la ruta del PNG. Se consulta de proceso en proceso, de uno
// en uno y en segundo plano; el resultado (o su ausencia) se recuerda por PID.
Scope {
    id: icons

    // PID → ruta del PNG, o "" si ese programa no tiene icono. Se reemplaza entero
    // en cada resultado para que lo que depende de él se recalcule.
    property var byPid: ({})
    property var queue: []
    property var asked: ({})

    // Icono de una app de Wine a partir de los procesos de sus ventanas, de menor a
    // mayor PID: el primero que tenga icono. Los primeros suelen ser el escritorio
    // de Wine (explorer.exe), que no tiene, así que se pasa al siguiente. Devuelve ""
    // si aún no se sabe (pide el siguiente PID sin consultar) o si ninguno tiene.
    function lookup(pids) {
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
        resolver.command = ["nndsk", "exe-icon", "--pid", String(resolver.pid)]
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
