import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland

PanelWindow {
    id: bar

    signal searchRequested()
    signal sessionRequested()
    signal controlRequested()
    signal notificationsRequested()
    signal trayMenuRequested(var menu, real x)

    required property Theme palette
    required property date time
    required property string dateText
    required property AudioState audioState
    required property SystemStats systemStats
    readonly property HyprlandMonitor monitor: screen ? Hyprland.monitorFor(screen) : null

    anchors {
        top: true
        left: true
        right: true
    }
    implicitHeight: palette.barHeight
    color: "transparent"
    WlrLayershell.namespace: "minimal-desktop-bar"

    Row {
        anchors.left: parent.left
        anchors.leftMargin: bar.palette.inset
        anchors.verticalCenter: parent.verticalCenter
        spacing: 18

        // Lupa de Spotlight: abre el lanzador, como Super+Espacio.
        Canvas {
            anchors.verticalCenter: parent.verticalCenter
            width: 15
            height: 15
            readonly property color ink: bar.palette.barForeground
            Accessible.role: Accessible.Button
            Accessible.name: qsTr("Buscar")
            onInkChanged: requestPaint()
            onPaint: {
                const ctx = getContext("2d")
                ctx.clearRect(0, 0, width, height)
                ctx.strokeStyle = ink
                ctx.lineWidth = 1.5
                ctx.lineCap = "round"
                ctx.beginPath()
                ctx.arc(6.2, 6.2, 4.6, 0, 2 * Math.PI)
                ctx.moveTo(9.6, 9.6)
                ctx.lineTo(13.6, 13.6)
                ctx.stroke()
            }

            TapHandler { onTapped: bar.searchRequested() }
        }

        SystemMonitor {
            id: systemMonitor
            anchors.verticalCenter: parent.verticalCenter
            stats: bar.systemStats
            ink: bar.palette.barForeground
            fontFamily: bar.palette.fontFamily
        }
    }

    BarTooltip {
        readonly property Item target: systemMonitor.hoveredItem
                                       ?? (networkIndicator.hovered ? networkIndicator : null)
        screen: bar.screen
        palette: bar.palette
        wanted: target !== null
        text: systemMonitor.hoveredItem ? systemMonitor.hoveredDetails
            : target === networkIndicator ? networkIndicator.description : ""
        anchorX: target ? target.mapToItem(null, target.width / 2, 0).x : 0
    }

    // Los datos detallados solo se leen mientras algún globo de la barra los muestra.
    Binding {
        target: bar.systemStats
        property: "detailed"
        value: systemMonitor.hoveredItem !== null
        when: systemMonitor.hoveredItem !== null
        restoreMode: Binding.RestoreValue
    }

    // Espacios de este monitor, numerados 1..N aunque Hyprland use otros ids.
    Row {
        id: workspaces
        anchors.centerIn: parent
        spacing: 4

        WheelHandler {
            acceptedDevices: PointerDevice.Mouse | PointerDevice.TouchPad
            onWheel: event => Hyprland.dispatch("hl.dsp.focus({ workspace = \"" + (event.angleDelta.y > 0 ? "m-1" : "m+1") + "\" })")
        }

        Repeater {
            model: Hyprland.workspaces.values
                .filter(workspace => bar.monitor !== null && workspace.id > 0 && workspace.monitor === bar.monitor)
                .sort((first, second) => first.id - second.id)

            delegate: Rectangle {
                id: space
                required property HyprlandWorkspace modelData
                readonly property bool occupied: modelData.toplevels.values.length > 0

                width: 24
                height: 20
                radius: 10
                color: modelData.active ? Qt.alpha(bar.palette.barForeground, 0.16) : "transparent"
                Accessible.role: Accessible.Button
                Accessible.name: qsTr("Espacio %1").arg(label.text)

                Text {
                    id: label
                    anchors.centerIn: parent
                    text: (space.modelData.id - 1) % bar.palette.workspacesPerMonitor + 1
                    color: bar.palette.barForeground
                    opacity: space.modelData.active ? 1 : space.occupied ? 0.85 : 0.4
                    font.family: bar.palette.fontFamily
                    font.pixelSize: 13
                    font.bold: space.modelData.active
                    font.features: { "tnum": 1 }
                }

                TapHandler {
                    // Hyprland 0.57 dispatch expects a Lua expression.
                    onTapped: Hyprland.dispatch("hl.dsp.focus({ workspace = " + space.modelData.id + " })")
                }
            }
        }
    }

    Row {
        anchors.right: parent.right
        anchors.rightMargin: bar.palette.inset
        anchors.verticalCenter: parent.verticalCenter
        spacing: bar.palette.inset

        Tray {
            anchors.verticalCenter: parent.verticalCenter
            onMenuRequested: (menu, x) => bar.trayMenuRequested(menu, x)
        }

        NetworkIndicator {
            id: networkIndicator
            anchors.verticalCenter: parent.verticalCenter
            ink: bar.palette.barForeground
        }

        Text {
            anchors.verticalCenter: parent.verticalCenter
            visible: bar.audioState.reading !== null
            text: {
                const reading = bar.audioState.reading
                if (!reading)
                    return ""
                return reading.muted ? qsTr("En silencio") : qsTr("Vol. %1 %").arg(reading.volume)
            }
            color: bar.palette.barForeground
            font.family: bar.palette.fontFamily
            font.pixelSize: 13
            Accessible.role: Accessible.Button

            TapHandler { onTapped: bar.controlRequested() }
        }

        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: bar.dateText + "  " + Qt.formatTime(bar.time, "HH:mm")
            color: bar.palette.barForeground
            font.family: bar.palette.fontFamily
            font.pixelSize: 13
            Accessible.role: Accessible.Button
            Accessible.name: qsTr("Centro de notificaciones")

            TapHandler { onTapped: bar.notificationsRequested() }
        }

        // Símbolo de encendido: abre el menú de sesión.
        Canvas {
            anchors.verticalCenter: parent.verticalCenter
            width: 14
            height: 14
            readonly property color ink: bar.palette.barForeground
            Accessible.role: Accessible.Button
            Accessible.name: qsTr("Sesión")
            onInkChanged: requestPaint()
            onPaint: {
                const ctx = getContext("2d")
                ctx.clearRect(0, 0, width, height)
                ctx.strokeStyle = ink
                ctx.lineWidth = 1.4
                ctx.lineCap = "round"
                ctx.beginPath()
                ctx.arc(7, 7.8, 5.2, -Math.PI / 2 + 0.75, 1.5 * Math.PI - 0.75)
                ctx.moveTo(7, 1.2)
                ctx.lineTo(7, 6.6)
                ctx.stroke()
            }

            TapHandler { onTapped: bar.sessionRequested() }
        }
    }
}
