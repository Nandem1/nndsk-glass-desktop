pragma Singleton
import QtQuick
import Quickshell
import Quickshell.Io

// El único sitio que lanza apps y órdenes: el Dock, Spotlight, la vista de apps y la
// vista previa de capturas. Con uwsm, cada una arranca en su propia unidad de
// systemd; si no, nacería dentro de minimal-desktop-quickshell.service y systemd la
// cerraría al reiniciarse o fallar el shell (pasó con un juego el 29 de noviembre).
// Lleva también Recientes: toda app lanzada cuenta, venga de donde venga.
Singleton {
    id: apps

    readonly property bool uwsm: (Quickshell.env("UWSM_FINALIZE_VARNAMES") ?? "") !== ""

    // Una app del .desktop o una de sus acciones (abrir una ventana nueva…).
    function launch(entry, action) {
        if (!entry)
            return
        remember(entry.id)
        if (uwsm)
            Quickshell.execDetached(["uwsm", "app", "--", entry.id + ".desktop" + (action ? ":" + action.id : "")])
        else if (action)
            action.execute()
        else
            entry.execute()
    }

    // Una orden suelta (abrir un archivo con su app, por ejemplo).
    function run(command) {
        Quickshell.execDetached(uwsm ? ["uwsm", "app", "--", ...command] : command)
    }

    // Apps abiertas hace poco, la última primero. Se guardan en
    // ~/.local/state/nndsk/recent-apps.json.
    property var recent: []
    readonly property string recentFile: (Quickshell.env("XDG_STATE_HOME")
                                          || (Quickshell.env("HOME") + "/.local/state")) + "/nndsk/recent-apps.json"

    function remember(id) {
        recent = [id, ...recent.filter(candidate => candidate !== id)].slice(0, 14)
        store.setText(JSON.stringify({ recent: recent }) + "\n")
    }

    // FileView escribe de forma atómica y crea la carpeta si falta.
    FileView {
        id: store
        path: apps.recentFile
        blockLoading: true
        printErrors: false
        onLoaded: {
            try {
                const data = JSON.parse(text())
                if (Array.isArray(data.recent))
                    apps.recent = data.recent.filter(id => typeof id === "string")
            } catch (error) {
                // Archivo dañado: se empieza de cero.
            }
        }
    }
}
