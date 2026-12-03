import QtQuick

// Calendario del mes, sobre las notificaciones. Las flechas y la rueda cambian de
// mes; un clic en el título vuelve al actual.
Item {
    id: card

    required property Theme palette
    required property CalendarMonth month

    implicitHeight: content.implicitHeight + 26

    GlassSurface {
        palette: card.palette
        tint: card.palette.notificationGlass
        radius: 20
    }

    WheelHandler {
        acceptedDevices: PointerDevice.Mouse | PointerDevice.TouchPad
        property real turned: 0
        onWheel: event => {
            turned += event.angleDelta.y
            const steps = Math.trunc(turned / 120)
            turned -= steps * 120
            card.month.offset -= steps
        }
    }

    component Arrow: Item {
        id: arrow
        property string label
        signal clicked()
        width: 28
        height: 26
        Accessible.role: Accessible.Button
        Rectangle {
            anchors.fill: parent
            radius: 13
            color: card.palette.textPrimary
            opacity: arrowHover.hovered ? 0.12 : 0
        }
        Text {
            anchors.centerIn: parent
            anchors.verticalCenterOffset: -1
            text: arrow.label
            color: card.palette.textPrimary
            font.family: card.palette.fontFamily
            font.pixelSize: 20
        }
        HoverHandler { id: arrowHover }
        TapHandler { onTapped: arrow.clicked() }
    }

    Column {
        id: content
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.top: parent.top
        anchors.margins: 14
        anchors.topMargin: 12
        spacing: 4

        Item {
            width: parent.width
            height: 28

            Text {
                anchors.left: parent.left
                anchors.leftMargin: 10
                anchors.verticalCenter: parent.verticalCenter
                text: card.month.title
                color: card.palette.textPrimary
                font.family: card.palette.fontFamily
                font.pixelSize: 15
                font.bold: true
                Accessible.role: Accessible.Button
                Accessible.name: qsTr("%1, volver al mes actual").arg(text)
                TapHandler { onTapped: card.month.offset = 0 }
            }
            Row {
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                Arrow {
                    label: "‹"
                    Accessible.name: qsTr("Mes anterior")
                    onClicked: card.month.offset--
                }
                Arrow {
                    label: "›"
                    Accessible.name: qsTr("Mes siguiente")
                    onClicked: card.month.offset++
                }
            }
        }

        Row {
            Repeater {
                model: 7
                delegate: Text {
                    required property int index
                    width: content.width / 7
                    height: 20
                    horizontalAlignment: Text.AlignHCenter
                    verticalAlignment: Text.AlignVCenter
                    text: card.month.weekdays[index]
                    color: card.palette.textPrimary
                    opacity: 0.6
                    font.family: card.palette.fontFamily
                    font.pixelSize: 11
                    font.bold: true
                }
            }
        }

        // Las 42 celdas son fijas: al cambiar de mes solo cambia su contenido.
        Grid {
            columns: 7
            Repeater {
                model: 42
                delegate: Item {
                    id: cell
                    required property int index
                    readonly property var day: card.month.days[index]
                    readonly property bool today: card.month.isToday(day)
                    width: content.width / 7
                    height: 30

                    Rectangle {
                        visible: cell.today
                        anchors.centerIn: parent
                        width: 26
                        height: 26
                        radius: 13
                        color: card.palette.accent
                    }
                    Text {
                        anchors.centerIn: parent
                        text: cell.day.day
                        color: cell.today ? card.palette.surface : card.palette.textPrimary
                        opacity: cell.today || cell.day.inMonth ? 1 : 0.35
                        font.family: card.palette.fontFamily
                        font.pixelSize: 13
                        font.bold: cell.today
                        font.features: { "tnum": 1 }
                    }
                }
            }
        }
    }
}
