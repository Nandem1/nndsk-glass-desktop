pragma Singleton
import QtQuick
import Quickshell
import Quickshell.Hyprland

// La pantalla con el foco de Hyprland, donde se abren los paneles sin pantalla pedida.
Singleton {
    function find() {
        return Quickshell.screens.find(candidate => Hyprland.monitorFor(candidate)?.focused)
            ?? Quickshell.screens[0] ?? null
    }
}
