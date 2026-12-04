import QtQuick
import Quickshell
import Quickshell.Io

// El fondo de pantalla elegido: la línea «path =» de hyprpaper.conf, leída al
// pedirla (lo usan el bloqueo, el selector de fondos y la vista de ventanas).
Item {
    id: wallpaper

    readonly property string home: Quickshell.env("HOME") ?? ""
    readonly property string configFile: (Quickshell.env("XDG_CONFIG_HOME") || (home + "/.config")) + "/hypr/hyprpaper.conf"

    function read() {
        config.reload()
        config.waitForJob()
        const match = /^\s*path\s*=\s*(.+?)\s*$/m.exec(config.text())
        return match ? match[1] : ""
    }

    FileView {
        id: config
        path: wallpaper.configFile
        blockWrites: true
        blockLoading: true
        printErrors: false
    }
}
