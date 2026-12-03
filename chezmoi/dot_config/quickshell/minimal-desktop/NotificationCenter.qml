import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland

// Centro de notificaciones al estilo de macOS: sin panel de fondo, un título
// sobre el fondo de pantalla y tarjetas de vidrio sueltas. Los avisos de una
// misma aplicación se apilan y se despliegan al pulsarlos.
PanelWindow {
    id: center

    required property Theme palette
    required property NotificationHistory history
    required property date now
    required property CalendarMonth month
    property string expandedApp: ""

    function toggle(requestedScreen) {
        if (visible) {
            close()
            return
        }
        const destination = requestedScreen
                         ?? Quickshell.screens.find(candidate => Hyprland.monitorFor(candidate)?.focused)
                         ?? Quickshell.screens[0]
        if (!destination)
            return
        screen = destination
        expandedApp = ""
        month.offset = 0
        visible = true
        body.forceActiveFocus()
    }

    function close() {
        visible = false
    }

    visible: false
    color: "transparent"
    anchors.top: true
    anchors.right: true
    margins.top: palette.barHeight + 8
    margins.right: palette.inset
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: 360
    implicitHeight: Math.min(body.implicitHeight, (screen?.height ?? 900) - palette.barHeight - 40)
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-notification-center"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.OnDemand : WlrKeyboardFocus.None

    // El cierre al pulsar fuera se arma un poco después de abrir: si se abre con
    // un clic en la barra, el puntero aún está fuera del panel y Hyprland lo
    // cerraría al instante.
    property bool grabArmed: false
    onVisibleChanged: {
        grabArmed = false
        if (visible)
            armGrab.restart()
    }
    Timer {
        id: armGrab
        interval: 250
        onTriggered: center.grabArmed = center.visible
    }

    NotificationScrim {
        palette: center.palette
        screen: center.screen
        visible: center.visible
    }

    HyprlandFocusGrab {
        windows: [center]
        active: center.visible && center.grabArmed
        onCleared: center.close()
    }

    // Botón circular de vidrio con una ×, como el de macOS.
    component CloseButton: Rectangle {
        id: button
        signal clicked()
        width: 24
        height: 24
        radius: 12
        color: hover.hovered ? center.palette.glass : center.palette.controlGlass
        border.width: 1
        border.color: center.palette.glassEdge
        Accessible.role: Accessible.Button

        Canvas {
            anchors.centerIn: parent
            width: 8
            height: 8
            onPaint: {
                const ctx = getContext("2d")
                ctx.clearRect(0, 0, width, height)
                ctx.strokeStyle = center.palette.textPrimary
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

    Flickable {
        anchors.fill: parent
        contentHeight: body.implicitHeight
        clip: true
        boundsBehavior: Flickable.StopAtBounds

        Column {
            id: body
            x: 10
            topPadding: 8
            width: parent.width - 10
            spacing: 10
            focus: true
            Keys.onEscapePressed: center.close()

            CalendarCard {
                width: parent.width
                palette: center.palette
                month: center.month
            }

            Item {
                width: parent.width
                height: 30

                Text {
                    anchors.left: parent.left
                    anchors.leftMargin: 4
                    anchors.verticalCenter: parent.verticalCenter
                    text: qsTr("Centro de notificaciones")
                    color: center.palette.textPrimary
                    opacity: 0.88
                    font.family: center.palette.fontFamily
                    font.pixelSize: 18
                    style: Text.Raised
                    styleColor: center.palette.glassInnerEdge
                }
                CloseButton {
                    anchors.right: parent.right
                    anchors.verticalCenter: parent.verticalCenter
                    visible: center.history.entries.length > 0
                    Accessible.name: qsTr("Borrar todas las notificaciones")
                    onClicked: center.history.clear()
                }
            }

            Text {
                visible: center.history.entries.length === 0
                width: parent.width
                topPadding: 4
                horizontalAlignment: Text.AlignHCenter
                text: qsTr("Sin notificaciones")
                color: center.palette.textPrimary
                opacity: 0.7
                font.family: center.palette.fontFamily
                font.pixelSize: 14
                style: Text.Raised
                styleColor: center.palette.glassInnerEdge
            }

            Repeater {
                model: center.history.groups

                delegate: Column {
                    id: group
                    required property var modelData
                    readonly property bool expanded: center.expandedApp === modelData.appName
                    readonly property bool stacked: modelData.entries.length > 1
                    width: body.width
                    spacing: 8

                    // Cabecera de un grupo desplegado: nombre, "Mostrar menos" y borrar.
                    Item {
                        visible: group.expanded
                        width: parent.width
                        height: 26

                        Text {
                            anchors.left: parent.left
                            anchors.leftMargin: 4
                            anchors.verticalCenter: parent.verticalCenter
                            text: group.modelData.appName
                            color: center.palette.textPrimary
                            font.family: center.palette.fontFamily
                            font.pixelSize: 15
                            font.bold: true
                            style: Text.Raised
                            styleColor: center.palette.glassInnerEdge
                        }
                        Row {
                            anchors.right: parent.right
                            anchors.verticalCenter: parent.verticalCenter
                            spacing: 6

                            Rectangle {
                                width: less.implicitWidth + 20
                                height: 24
                                radius: 12
                                color: center.palette.controlGlass
                                border.width: 1
                                border.color: center.palette.glassEdge
                                Text {
                                    id: less
                                    anchors.centerIn: parent
                                    text: qsTr("Mostrar menos")
                                    color: center.palette.textPrimary
                                    font.family: center.palette.fontFamily
                                    font.pixelSize: 12
                                }
                                TapHandler { onTapped: center.expandedApp = "" }
                            }
                            CloseButton {
                                Accessible.name: qsTr("Borrar las notificaciones de %1").arg(group.modelData.appName)
                                onClicked: {
                                    center.history.removeApp(group.modelData.appName)
                                    center.expandedApp = ""
                                }
                            }
                        }
                    }

                    Repeater {
                        model: group.expanded ? group.modelData.entries : [group.modelData.entries[0]]

                        delegate: NotificationTile {
                            required property var modelData
                            width: group.width
                            palette: center.palette
                            icon: modelData.icon
                            title: modelData.summary || modelData.appName
                            body: modelData.body
                            timeText: center.history.relativeTime(modelData.time, center.now.getTime())
                            layers: group.expanded ? 0 : Math.min(2, group.modelData.entries.length - 1)
                            onCloseRequested: center.history.remove(modelData.key)
                            onTapped: {
                                if (group.stacked && !group.expanded)
                                    center.expandedApp = group.modelData.appName
                                else if (center.history.activate(modelData.key))
                                    center.close()
                            }
                        }
                    }
                }
            }
        }
    }
}
