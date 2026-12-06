import QtQuick
import Quickshell
import Quickshell.Io

// Posición y tamaño de las ventanas, pedidos a Hyprland en el momento: la vista de
// ventanas los pide al abrirse y se muestra cuando llegan. No se usa lastIpcObject:
// Quickshell lo actualiza cuando le llega la respuesta a refreshToplevels() (y
// descarta la petición si ya hay otra en curso), así que al abrir la vista aún
// tenía los datos de antes, o ninguno en las ventanas abiertas después (medido).
Scope {
    id: placements

    property var byAddress: ({})
    property var pending: []

    // Pide los datos y llama a done cuando llegan; también si hyprctl falla (sin datos).
    function fetch(done) {
        pending.push(done)
        clients.running = true
    }

    // { at: [x, y], size: [ancho, alto] } de la ventana, o null si Hyprland no la listó.
    function of(toplevel) {
        return byAddress[toplevel?.address ?? ""] ?? null
    }

    Process {
        id: clients
        command: ["hyprctl", "-j", "clients"]
        stdout: StdioCollector { id: json }
        onExited: exitCode => {
            const found = {}
            try {
                for (const client of exitCode === 0 ? JSON.parse(json.text) : [])
                    found[String(client.address).replace(/^0x/, "")] = { at: client.at, size: client.size }
            } catch (error) {
                // Respuesta que no es JSON: sin datos.
            }
            placements.byAddress = found
            const callbacks = placements.pending
            placements.pending = []
            for (const done of callbacks)
                done()
        }
    }
}
