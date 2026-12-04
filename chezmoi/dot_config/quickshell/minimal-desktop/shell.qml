import QtQuick
import Quickshell
import Quickshell.Io

ShellRoot {
    Theme { id: theme }

    AudioState {
        id: audio
        onAdjusted: volumeOsd.reveal(reading)
    }

    LazyLoader {
        id: notifications
        active: Quickshell.env("NNDSK_NOTIFICATIONS") === "1"

        NotificationPopups {
            palette: theme
            history: notificationHistory
            centerOpen: notificationCenter.visible
        }
    }

    VolumeOsd {
        id: volumeOsd
        palette: theme
        notificationHeight: notifications.active && notifications.item?.screen === screen
                            ? notifications.item.stackHeight : 0
    }

    Launcher {
        id: launcher
        palette: theme
        dock: dockModel
    }

    // nndsk pide la recarga al terminar de escribir el perfil (ver reloadQuickshell).
    IpcHandler {
        target: "shell"
        function reload(): void { Quickshell.reload(false) }
        // El instalador pausa la recarga automática mientras escribe los archivos.
        // Vuelve con la recarga siguiente o, si el instalador se cortó, al minuto.
        function hold(): void {
            Quickshell.watchFiles = false
            resumeWatching.restart()
        }
    }
    Timer {
        id: resumeWatching
        interval: 60000
        onTriggered: Quickshell.watchFiles = true
    }

    ScreenshotPreview {
        id: screenshotPreview
        palette: theme
    }

    // nndsk-screenshot, después de guardar la captura.
    IpcHandler {
        target: "screenshot"
        function preview(path: string): void { screenshotPreview.show(path) }
    }

    ShortcutSheet {
        id: shortcutSheet
        palette: theme
    }

    IpcHandler {
        target: "shortcuts"
        function toggle(): void { shortcutSheet.toggle() }
    }

    AppGrid {
        id: appGrid
        palette: theme
        launcher: launcher
        dock: dockModel
    }

    IpcHandler {
        target: "apps"
        function toggle(): void { appGrid.toggle() }
    }

    Overview {
        id: overview
        palette: theme
    }

    IpcHandler {
        target: "overview"
        function toggle(): void { overview.toggle() }
    }

    IpcHandler {
        target: "launcher"
        function toggle(): void { launcher.toggle() }
    }

    ClipboardPanel {
        id: clipboardPanel
        palette: theme
    }

    IpcHandler {
        target: "clipboard"
        function toggle(): void { clipboardPanel.toggle() }
    }

    WallpaperPicker {
        id: wallpaperPicker
        palette: theme
    }

    IpcHandler {
        target: "wallpapers"
        function toggle(): void { wallpaperPicker.toggle() }
    }

    ControlCenter {
        id: controlCenter
        palette: theme
    }

    IpcHandler {
        target: "control"
        function toggle(): void { controlCenter.toggle() }
    }

    WindowSwitcher {
        id: windowSwitcher
        palette: theme
    }

    IpcHandler {
        target: "switcher"
        function next(): void { windowSwitcher.open(1) }
        function previous(): void { windowSwitcher.open(-1) }
        function commit(): void { windowSwitcher.commit() }
        function cancel(): void { windowSwitcher.cancel() }
    }

    DockModel {
        id: dockModel
        palette: theme
    }

    DockMenu {
        id: dockMenu
        palette: theme
        model: dockModel
    }

    Variants {
        model: Quickshell.screens

        Dock {
            required property ShellScreen modelData
            screen: modelData
            palette: theme
            model: dockModel
            onMenuRequested: (app, x) => dockMenu.open(app, modelData, x, menuOffset)
        }
    }

    LockScreen {
        id: lockScreen
        palette: theme
    }

    // hypridle (Super+L, inactividad y suspensión) bloquea con esta orden.
    IpcHandler {
        target: "lock"
        function lock(): void { lockScreen.lock() }
        // Solo en pruebas (NNDSK_LOCK_TEST=1): enviar una contraseña sin teclado.
        function testSubmit(password: string): void {
            if (Quickshell.env("NNDSK_LOCK_TEST") === "1")
                lockScreen.submit(password)
        }
        function isLocked(): bool { return lockScreen.locked }
    }

    TrayMenu {
        id: trayMenu
        palette: theme
    }

    SessionMenu {
        id: sessionMenu
        palette: theme
    }

    IpcHandler {
        target: "session"
        function toggle(): void { sessionMenu.toggle() }
    }

    SystemStats { id: sharedStats }

    NotificationHistory { id: notificationHistory }

    NotificationCenter {
        id: notificationCenter
        palette: theme
        history: notificationHistory
        now: clock.date
        month: calendarMonth
    }

    IpcHandler {
        target: "notifications"
        function toggle(): void { notificationCenter.toggle() }
    }

    SystemClock {
        id: clock
        precision: SystemClock.Minutes
    }

    CalendarMonth {
        id: calendarMonth
        now: clock.date
        localeName: regionOf(Quickshell.env("LC_ALL"), Quickshell.env("LC_TIME"), Quickshell.env("LANG"))
    }

    Variants {
        model: Quickshell.screens

        Bar {
            required property ShellScreen modelData

            screen: modelData
            palette: theme
            time: clock.date
            dateText: calendarMonth.shortDate
            audioState: audio
            systemStats: sharedStats
            onSearchRequested: launcher.toggle(modelData)
            onSessionRequested: sessionMenu.toggle(modelData)
            onControlRequested: controlCenter.toggle(modelData)
            onNotificationsRequested: notificationCenter.toggle(modelData)
            onTrayMenuRequested: (menu, x) => trayMenu.open(menu, modelData, x)
        }
    }
}
