import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland

PanelWindow {
    id: osd

    required property Theme palette
    property int notificationHeight: 0
    property int volume: 0
    property bool muted: false

    function reveal(reading) {
        const destination = Quickshell.screens.find(candidate => Hyprland.monitorFor(candidate)?.focused)
                         ?? Quickshell.screens[0]
        if (!destination)
            return
        if (visible && screen !== destination)
            visible = false
        screen = destination
        volume = reading.volume
        muted = reading.muted
        visible = true
        dismiss.restart()
    }

    visible: false
    color: "transparent"
    anchors { top: true; right: true }
    margins { top: palette.barHeight + 12 + (notificationHeight > 0 ? notificationHeight + 8 : 0); right: palette.inset }
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: Math.max(1, Math.min(238, (screen?.width ?? 262) - 24))
    implicitHeight: 48
    mask: Region {}
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-volume"
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.None

    Timer {
        id: dismiss
        interval: 1400
        onTriggered: osd.visible = false
    }

    Rectangle {
        anchors.fill: parent
        radius: height / 2
        color: osd.palette.volumeGlass
        border.width: 1
        border.color: osd.palette.strongGlassEdge
    }

    Row {
        anchors {
            fill: parent
            leftMargin: 14
            rightMargin: 14
        }
        spacing: 10
        Accessible.name: osd.muted ? qsTr("En silencio") : qsTr("Volumen: %1 %").arg(osd.volume)

        Canvas {
            id: speaker

            anchors.verticalCenter: parent.verticalCenter
            width: 24
            height: 24
            readonly property color ink: osd.palette.textPrimary
            readonly property bool muted: osd.muted
            onInkChanged: requestPaint()
            onMutedChanged: requestPaint()

            onPaint: {
                const ctx = getContext("2d")
                ctx.clearRect(0, 0, width, height)
                ctx.fillStyle = ink
                ctx.strokeStyle = ink
                ctx.lineWidth = 1.7
                ctx.lineCap = "round"
                ctx.beginPath()
                ctx.moveTo(3, 9)
                ctx.lineTo(7, 9)
                ctx.lineTo(12, 5)
                ctx.lineTo(12, 19)
                ctx.lineTo(7, 15)
                ctx.lineTo(3, 15)
                ctx.closePath()
                ctx.fill()

                ctx.beginPath()
                if (muted) {
                    ctx.moveTo(16, 9)
                    ctx.lineTo(21, 15)
                    ctx.moveTo(21, 9)
                    ctx.lineTo(16, 15)
                } else {
                    ctx.moveTo(15.8, 8.5)
                    ctx.quadraticCurveTo(18.5, 12, 15.8, 15.5)
                    ctx.moveTo(18.8, 6)
                    ctx.quadraticCurveTo(23.5, 12, 18.8, 18)
                }
                ctx.stroke()
            }
        }

        Rectangle {
            id: track

            anchors.verticalCenter: parent.verticalCenter
            width: Math.max(0, parent.width - speaker.width - amount.width - 2 * parent.spacing)
            height: 4
            radius: 2
            color: osd.palette.strongGlassEdge

            Rectangle {
                width: track.width * (osd.muted ? 0 : Math.max(0, Math.min(1, osd.volume / 100)))
                height: track.height
                radius: track.radius
                color: osd.palette.textPrimary
            }
        }

        Text {
            id: amount

            anchors.verticalCenter: parent.verticalCenter
            text: osd.muted ? qsTr("Silencio") : qsTr("%1 %").arg(osd.volume)
            color: osd.palette.textPrimary
            font.family: osd.palette.fontFamily
            font.pixelSize: 12
        }
    }
}
