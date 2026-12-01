import QtQuick
import Quickshell
import Quickshell.Services.Notifications

// Aviso emergente: la misma tarjeta que el centro de notificaciones, con su
// propia expiración. Pasar el puntero detiene la cuenta atrás.
NotificationTile {
    id: card

    required property Notification notification
    readonly property var defaultAction: notification.actions.find(action => action.identifier === "default")
    readonly property int timeoutMs: {
        if (notification.urgency === NotificationUrgency.Critical || notification.expireTimeout === 0)
            return 0
        if (notification.expireTimeout < 0)
            return 5200
        // Quickshell 0.3.2 expone el tiempo de D-Bus en milisegundos.
        return Math.max(1, Math.round(notification.expireTimeout))
    }

    icon: {
        const appIcon = notification.appIcon || notification.image
        if (!appIcon)
            return Quickshell.iconPath("dialog-information", "dialog-information")
        if (appIcon.startsWith("/"))
            return "file://" + appIcon
        if (appIcon.startsWith("file:") || appIcon.startsWith("image:"))
            return appIcon
        return Quickshell.iconPath(appIcon, "dialog-information")
    }
    title: notification.summary || notification.appName
    body: notification.body
    timeText: qsTr("Ahora")
    actions: notification.actions.filter(action => action.identifier !== "default")
                                 .map(action => ({ text: action.text, invoke: () => action.invoke() }))

    onTapped: if (defaultAction) defaultAction.invoke()
    onCloseRequested: notification.dismiss()

    Timer {
        id: expiry
        interval: card.timeoutMs
        running: card.visible && !card.hovered && interval > 0
        onTriggered: card.notification.expire()
    }

    Connections {
        target: card.notification

        function onSummaryChanged() {
            if (expiry.running)
                expiry.restart()
        }

        function onBodyChanged() {
            if (expiry.running)
                expiry.restart()
        }
    }
}
