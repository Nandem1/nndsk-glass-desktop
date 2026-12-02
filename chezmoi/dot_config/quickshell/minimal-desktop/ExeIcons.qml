import QtQuick
import Quickshell
import Quickshell.Io

// Iconos de programas de Wine (juegos de Faugus, Battle.net…), que no instalan
// su icono en el tema pero lo llevan dentro del .exe. `nndsk exe-icon` lo saca a
// una caché y escribe la ruta del PNG. Una consulta por app, de una en una y en
// segundo plano; el resultado (o su ausencia) se recuerda.
Scope {
    id: icons

    // clave de la app → ruta del PNG, o "" si no tiene icono. Se reemplaza entero
    // en cada resultado para que lo que depende de él se recalcule.
    property var paths: ({})
    property var queue: []
    property var asked: ({})

    // Ruta del icono de la app `key` (la de Wine con el proceso `pid`), o "" si
    // aún no se sabe o no tiene: en ese caso lo pide y avisa al terminar.
    function lookup(key, pid) {
        if (paths[key] !== undefined)
            return paths[key]
        if (!asked[key] && pid > 0) {
            asked[key] = true
            queue.push({ key: key, pid: pid })
            Qt.callLater(next)
        }
        return ""
    }

    function next() {
        if (resolver.running || queue.length === 0)
            return
        resolver.job = queue.shift()
        resolver.command = ["nndsk", "exe-icon", "--pid", String(resolver.job.pid)]
        resolver.running = true
    }

    Process {
        id: resolver
        property var job: null
        stdout: StdioCollector {
            onStreamFinished: {
                const copy = Object.assign({}, icons.paths)
                copy[resolver.job.key] = text.trim()
                icons.paths = copy
            }
        }
        onExited: icons.next()
    }
}
