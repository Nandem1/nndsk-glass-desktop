import QtQuick

// Tarjeta de aviso compartida por los avisos emergentes y el centro de
// notificaciones, al estilo de macOS: vidrio, icono, título con la hora a la
// derecha, texto en hasta tres líneas y una × que aparece al pasar el puntero.
Item {
    id: tile

    required property Theme palette
    property string icon: ""
    property string title: ""
    property string body: ""
    property string timeText: ""
    property var actions: []          // [{ text, invoke() }]
    property int layers: 0            // tarjetas asomando debajo (grupo plegado)
    readonly property bool hovered: hover.hovered

    signal tapped()
    signal closeRequested()

    implicitHeight: face.height + layers * 6

    Repeater {
        model: tile.layers
        delegate: Rectangle {
            required property int index
            x: (index + 1) * 8
            y: face.height - 14 + (index + 1) * 6
            width: tile.width - (index + 1) * 16
            height: 20
            radius: 14
            z: -index - 1
            color: tile.palette.notificationGlass
            opacity: 0.95 - index * 0.3
            border.width: 1
            border.color: tile.palette.glassEdge
        }
    }

    Rectangle {
        id: face
        width: tile.width
        height: Math.max(64, details.implicitHeight + 24)
        radius: 20
        color: tile.palette.notificationGlass
        border.width: 1
        border.color: tile.palette.glassEdge

        HoverHandler { id: hover }
        TapHandler { onTapped: tile.tapped() }

        Image {
            id: iconImage
            anchors.left: parent.left
            anchors.leftMargin: 12
            anchors.top: parent.top
            anchors.topMargin: Math.max(12, (Math.min(parent.height, 64) - height) / 2)
            width: 34
            height: 34
            sourceSize.width: 68
            sourceSize.height: 68
            fillMode: Image.PreserveAspectFit
            source: tile.icon
            asynchronous: true
        }

        Column {
            id: details
            anchors.left: iconImage.right
            anchors.leftMargin: 10
            anchors.right: parent.right
            anchors.rightMargin: 14
            anchors.verticalCenter: parent.verticalCenter
            spacing: 2

            Item {
                width: parent.width
                height: titleText.implicitHeight

                Text {
                    id: titleText
                    anchors.left: parent.left
                    anchors.right: timeLabel.left
                    anchors.rightMargin: 8
                    text: tile.title
                    textFormat: Text.PlainText
                    elide: Text.ElideRight
                    color: tile.palette.textPrimary
                    font.family: tile.palette.fontFamily
                    font.pixelSize: 14
                    font.bold: true
                }
                Text {
                    id: timeLabel
                    anchors.right: parent.right
                    text: tile.timeText
                    color: tile.palette.textSecondary
                    font.family: tile.palette.fontFamily
                    font.pixelSize: 12
                }
            }

            Text {
                width: parent.width
                visible: tile.body.length > 0
                text: tile.body
                textFormat: Text.PlainText
                wrapMode: Text.Wrap
                maximumLineCount: 3
                elide: Text.ElideRight
                color: tile.palette.textPrimary
                font.family: tile.palette.fontFamily
                font.pixelSize: 13
            }

            Flow {
                width: parent.width
                visible: tile.actions.length > 0
                topPadding: 6
                spacing: 6

                Repeater {
                    model: tile.actions
                    delegate: Rectangle {
                        required property var modelData
                        width: label.implicitWidth + 22
                        height: 24
                        radius: 12
                        color: actionHover.hovered ? tile.palette.notificationGlass : tile.palette.volumeGlass
                        border.width: 1
                        border.color: tile.palette.glassEdge
                        Accessible.role: Accessible.Button
                        Accessible.name: modelData.text

                        Text {
                            id: label
                            anchors.centerIn: parent
                            text: modelData.text
                            textFormat: Text.PlainText
                            color: tile.palette.textPrimary
                            font.family: tile.palette.fontFamily
                            font.pixelSize: 12
                        }
                        HoverHandler { id: actionHover }
                        TapHandler { onTapped: modelData.invoke() }
                    }
                }
            }
        }

        // × de vidrio en la esquina superior izquierda, visible al pasar el puntero.
        Rectangle {
            opacity: tile.hovered || closeHover.hovered ? 1 : 0
            x: -8
            y: -8
            width: 22
            height: 22
            radius: 11
            color: closeHover.hovered ? tile.palette.notificationGlass : tile.palette.volumeGlass
            border.width: 1
            border.color: tile.palette.glassEdge
            Accessible.role: Accessible.Button
            Accessible.name: qsTr("Cerrar notificación")

            Canvas {
                anchors.centerIn: parent
                width: 8
                height: 8
                onPaint: {
                    const ctx = getContext("2d")
                    ctx.clearRect(0, 0, width, height)
                    ctx.strokeStyle = tile.palette.textPrimary
                    ctx.lineWidth = 1.4
                    ctx.lineCap = "round"
                    ctx.beginPath()
                    ctx.moveTo(0.7, 0.7); ctx.lineTo(7.3, 7.3)
                    ctx.moveTo(7.3, 0.7); ctx.lineTo(0.7, 7.3)
                    ctx.stroke()
                }
            }
            HoverHandler { id: closeHover }
            TapHandler { onTapped: tile.closeRequested() }
        }
    }
}
