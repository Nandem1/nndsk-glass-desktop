import QtQuick
import Quickshell.Networking

Item {
    id: indicator

    required property color ink
    readonly property var devices: Networking.devices.values
    readonly property bool wired: devices.some(device => device.type === DeviceType.Wired && device.connected)
    readonly property bool wifi: devices.some(device => device.type === DeviceType.Wifi && device.connected)
    readonly property string description: {
        const connection = wired ? qsTr("Ethernet") : wifi ? qsTr("Wi-Fi") : qsTr("Sin conexión")
        if (!wired && !wifi)
            return connection
        if (Networking.connectivity === NetworkConnectivity.Portal)
            return qsTr("%1 · acceso pendiente").arg(connection)
        if (Networking.connectivity === NetworkConnectivity.Limited
                || Networking.connectivity === NetworkConnectivity.None)
            return qsTr("%1 · acceso limitado").arg(connection)
        return connection
    }

    visible: Networking.backend === NetworkBackendType.NetworkManager
    width: 16
    height: 16
    Accessible.name: description
    Accessible.role: Accessible.Graphic

    // El texto lo muestra BarTooltip desde la barra.
    readonly property bool hovered: visible && hover.hovered
    HoverHandler { id: hover }

    Canvas {
        anchors.fill: parent
        readonly property color ink: indicator.ink
        readonly property bool wired: indicator.wired
        readonly property bool wifi: indicator.wifi

        onInkChanged: requestPaint()
        onWiredChanged: requestPaint()
        onWifiChanged: requestPaint()
        onPaint: {
            const ctx = getContext("2d")
            ctx.clearRect(0, 0, width, height)
            ctx.strokeStyle = ink
            ctx.fillStyle = ink
            ctx.lineWidth = 1.4
            ctx.lineCap = "round"
            ctx.lineJoin = "round"

            if (wired) {
                ctx.strokeRect(2.5, 3.5, 11, 7)
                ctx.beginPath()
                ctx.moveTo(8, 10.5)
                ctx.lineTo(8, 13)
                ctx.moveTo(5.5, 13)
                ctx.lineTo(10.5, 13)
                ctx.stroke()
                return
            }

            ctx.beginPath()
            ctx.moveTo(1.5, 6)
            ctx.quadraticCurveTo(8, 0.5, 14.5, 6)
            ctx.moveTo(4, 8.5)
            ctx.quadraticCurveTo(8, 5, 12, 8.5)
            ctx.moveTo(6.3, 11)
            ctx.quadraticCurveTo(8, 9.5, 9.7, 11)
            ctx.stroke()

            if (wifi) {
                ctx.beginPath()
                ctx.arc(8, 13, 0.9, 0, 2 * Math.PI)
                ctx.fill()
            } else {
                ctx.beginPath()
                ctx.moveTo(2, 2)
                ctx.lineTo(14, 14)
                ctx.stroke()
            }
        }
    }
}
