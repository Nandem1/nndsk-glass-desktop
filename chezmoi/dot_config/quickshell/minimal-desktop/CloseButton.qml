import QtQuick

// Botón circular de vidrio con una ×, como el de macOS.
Rectangle {
    id: button

    required property var palette
    readonly property alias hovered: hover.hovered
    signal clicked()

    width: 24
    height: width
    radius: width / 2
    color: hover.hovered ? palette.glass : palette.controlGlass
    border.width: 1
    border.color: palette.glassEdge
    Accessible.role: Accessible.Button

    Canvas {
        anchors.centerIn: parent
        width: 8
        height: 8
        onPaint: {
            const ctx = getContext("2d")
            ctx.clearRect(0, 0, width, height)
            ctx.strokeStyle = button.palette.textPrimary
            ctx.lineWidth = 1.4
            ctx.lineCap = "round"
            ctx.beginPath()
            ctx.moveTo(0.7, 0.7); ctx.lineTo(7.3, 7.3)
            ctx.moveTo(7.3, 0.7); ctx.lineTo(0.7, 7.3)
            ctx.stroke()
        }
    }
    HoverHandler { id: hover }
    TapHandler { onTapped: button.clicked() }
}
