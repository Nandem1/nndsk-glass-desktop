import QtQuick
import Quickshell

// Copia de cada aviso recibido, en memoria, para el centro de notificaciones.
// Los objetos Notification desaparecen al expirar; aquí queda lo que se ve.
// Se pierde al reiniciar el shell: el contenido de los avisos no se escribe en disco.
Scope {
    id: history

    readonly property int limit: 100
    property var entries: []          // más reciente primero
    property int nextId: 1

    function iconSource(appIcon) {
        if (!appIcon)
            return Quickshell.iconPath("dialog-information", "dialog-information")
        if (appIcon.startsWith("/"))
            return "file://" + appIcon
        if (appIcon.startsWith("file:") || appIcon.startsWith("image:"))
            return appIcon
        return Quickshell.iconPath(appIcon, "dialog-information")
    }

    function add(notification) {
        const entry = {
            key: nextId++,
            appName: notification.appName || qsTr("Aviso"),
            icon: iconSource(notification.appIcon || notification.image),
            summary: notification.summary || "",
            body: notification.body || "",
            time: Date.now(),
            notification: notification
        }
        entries = [entry, ...entries].slice(0, limit)
    }

    function remove(key) {
        const entry = entries.find(candidate => candidate.key === key)
        entries = entries.filter(candidate => candidate.key !== key)
        try {
            entry?.notification?.dismiss()
        } catch (error) {
            // El aviso original ya no existe.
        }
    }

    function removeApp(appName) {
        for (const entry of entries.filter(candidate => candidate.appName === appName))
            remove(entry.key)
    }

    function clear() {
        for (const entry of entries)
            remove(entry.key)
    }

    // Acción predeterminada mientras el aviso original siga vivo.
    function activate(key) {
        const entry = entries.find(candidate => candidate.key === key)
        try {
            const action = entry?.notification?.actions.find(candidate => candidate.identifier === "default")
            if (action) {
                action.invoke()
                return true
            }
        } catch (error) {
            // El aviso original ya no existe.
        }
        return false
    }

    // Grupos por aplicación, en el orden del aviso más reciente de cada una.
    readonly property var groups: {
        const order = []
        const byApp = {}
        for (const entry of entries) {
            if (!byApp[entry.appName]) {
                byApp[entry.appName] = []
                order.push(entry.appName)
            }
            byApp[entry.appName].push(entry)
        }
        return order.map(appName => ({ appName: appName, entries: byApp[appName] }))
    }

    function relativeTime(time, now) {
        const minutes = Math.floor((now - time) / 60000)
        if (minutes < 1)
            return qsTr("Ahora")
        if (minutes < 60)
            return qsTr("Hace %1 min").arg(minutes)
        const hours = Math.floor(minutes / 60)
        if (hours < 24)
            return qsTr("Hace %1 h").arg(hours)
        const days = Math.floor(hours / 24)
        return days === 1 ? qsTr("Ayer") : qsTr("Hace %1 días").arg(days)
    }
}
