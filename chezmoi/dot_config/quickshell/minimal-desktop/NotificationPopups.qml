import QtQuick
import Quickshell
import Quickshell.Services.Notifications
import Quickshell.Wayland

PanelWindow {
    id: popups

    required property Theme palette
    required property NotificationHistory history
    property bool centerOpen: false
    readonly property int stackHeight: visible ? stack.implicitHeight : 0
    readonly property int maximumVisible: 3

    NotificationServer {
        id: server

        actionsSupported: true
        keepOnReload: false
        onNotification: notification => {
            if (!popups.visible)
                popups.screen = FocusedScreen.find()
            notification.tracked = true
            popups.history.add(notification)
        }
    }

    anchors { top: true; right: true }
    margins { top: palette.barHeight + 8; right: palette.inset }
    visible: !centerOpen && server.trackedNotifications.values.length > 0
    implicitWidth: Math.max(1, Math.min(360, (screen?.width ?? 384) - 24))
    implicitHeight: stack.implicitHeight + 8
    color: "transparent"
    exclusionMode: ExclusionMode.Ignore
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-notifications"
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.None

    // Margen para la × que sobresale de la esquina de cada tarjeta.
    Column {
        id: stack

        x: 10
        y: 8
        width: parent.width - 10
        spacing: 10

        Repeater {
            // El más reciente arriba; solo los tres últimos. ScriptModel conserva
            // las tarjetas que siguen: con un array se recrean todas en cada
            // aviso y su cuenta atrás vuelve a empezar.
            model: ScriptModel {
                values: server.trackedNotifications.values.slice(-popups.maximumVisible).reverse()
            }

            NotificationCard {
                required property int index
                required property Notification modelData

                width: stack.width
                palette: popups.palette
                notification: modelData
            }
        }
    }
}
