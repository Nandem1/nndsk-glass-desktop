import QtQuick
import QtQuick.Controls.Basic
import Quickshell
import Quickshell.Hyprland
import Quickshell.Networking
import Quickshell.Services.Pipewire
import Quickshell.Wayland

// Centro de control bajo el extremo derecho de la barra: salida de sonido,
// micrófono y estado de la red. Sin Wi-Fi ni Bluetooth por decisión del usuario.
PanelWindow {
    id: center

    required property Theme palette
    readonly property var nodes: Pipewire.nodes.values.filter(node => node.audio && !node.isStream)
    readonly property var outputs: nodes.filter(node => node.isSink)
    readonly property var inputs: nodes.filter(node => !node.isSink)
    readonly property PwNode sink: Pipewire.defaultAudioSink
    readonly property PwNode source: Pipewire.defaultAudioSource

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
        visible = true
        body.forceActiveFocus()
    }

    function close() {
        visible = false
    }

    function label(node) {
        return node?.nickname || node?.description || node?.name || ""
    }

    PwObjectTracker {
        objects: [center.sink, center.source].filter(Boolean)
    }

    visible: false
    color: "transparent"
    anchors.top: true
    anchors.right: true
    margins.top: palette.barHeight + 6
    margins.right: palette.inset - 4
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: 320
    implicitHeight: body.implicitHeight + 24
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-control"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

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

    HyprlandFocusGrab {
        windows: [center]
        active: center.visible && center.grabArmed
        onCleared: center.close()
    }

    Rectangle {
        anchors.fill: parent
        radius: 16
        color: center.palette.floatingGlass
        border.width: 1
        border.color: center.palette.glassEdge
    }

    component SectionTitle: Text {
        color: center.palette.textSecondary
        font.family: center.palette.fontFamily
        font.pixelSize: 12
        leftPadding: 4
    }

    // Fila con volumen y botón de silencio para un nodo de PipeWire.
    component VolumeRow: Item {
        id: row
        required property PwNode node
        property bool microphone: false
        readonly property PwNodeAudio audio: node?.audio ?? null
        width: parent.width
        height: 30
        visible: audio !== null

        Rectangle {
            id: muteButton
            anchors.left: parent.left
            anchors.verticalCenter: parent.verticalCenter
            width: 30
            height: 30
            radius: 15
            color: row.audio?.muted ? center.palette.accentRose : center.palette.stroke
            Accessible.role: Accessible.Button
            Accessible.name: row.audio?.muted ? qsTr("Activar") : qsTr("Silenciar")

            Canvas {
                anchors.centerIn: parent
                width: 16
                height: 16
                readonly property color ink: row.audio?.muted ? center.palette.surface : center.palette.textPrimary
                readonly property bool muted: row.audio?.muted ?? false
                onInkChanged: requestPaint()
                onMutedChanged: requestPaint()
                onPaint: {
                    const ctx = getContext("2d")
                    ctx.clearRect(0, 0, width, height)
                    ctx.strokeStyle = ink
                    ctx.fillStyle = ink
                    ctx.lineWidth = 1.4
                    ctx.lineCap = "round"
                    ctx.lineJoin = "round"
                    ctx.beginPath()
                    if (row.microphone) {
                        ctx.moveTo(6, 3); ctx.lineTo(6, 8)
                        ctx.arc(8, 8, 2, Math.PI, 0, true)
                        ctx.lineTo(10, 3)
                        ctx.arc(8, 3, 2, 0, Math.PI, true)
                        ctx.moveTo(4, 8)
                        ctx.quadraticCurveTo(4, 12, 8, 12)
                        ctx.quadraticCurveTo(12, 12, 12, 8)
                        ctx.moveTo(8, 12); ctx.lineTo(8, 14.5)
                    } else {
                        ctx.moveTo(2.5, 6); ctx.lineTo(5, 6); ctx.lineTo(8.5, 3)
                        ctx.lineTo(8.5, 13); ctx.lineTo(5, 10); ctx.lineTo(2.5, 10)
                        ctx.closePath()
                        if (!muted) {
                            ctx.moveTo(11, 5.5); ctx.quadraticCurveTo(13, 8, 11, 10.5)
                        }
                    }
                    ctx.stroke()
                    if (muted) {
                        ctx.beginPath()
                        ctx.moveTo(2, 2); ctx.lineTo(14, 14)
                        ctx.stroke()
                    }
                }
            }
            TapHandler { onTapped: if (row.audio) row.audio.muted = !row.audio.muted }
        }

        Text {
            id: percent
            anchors.right: parent.right
            anchors.verticalCenter: parent.verticalCenter
            width: 38
            horizontalAlignment: Text.AlignRight
            text: Math.round((row.audio?.volume ?? 0) * 100) + " %"
            color: center.palette.textSecondary
            font.family: center.palette.fontFamily
            font.pixelSize: 12
            font.features: { "tnum": 1 }
        }

        Slider {
            id: slider
            anchors.left: muteButton.right
            anchors.leftMargin: 10
            anchors.right: percent.left
            anchors.rightMargin: 8
            anchors.verticalCenter: parent.verticalCenter
            from: 0
            to: 1
            stepSize: 0.01
            value: row.audio?.volume ?? 0
            onMoved: if (row.audio) row.audio.volume = value
            Accessible.name: qsTr("Volumen de %1").arg(center.label(row.node))

            background: Rectangle {
                x: slider.leftPadding
                y: slider.topPadding + slider.availableHeight / 2 - height / 2
                width: slider.availableWidth
                height: 6
                radius: 3
                color: center.palette.stroke

                Rectangle {
                    width: slider.visualPosition * parent.width
                    height: parent.height
                    radius: 3
                    color: center.palette.textPrimary
                    opacity: row.audio?.muted ? 0.35 : 0.9
                }
            }
            handle: Rectangle {
                x: slider.leftPadding + slider.visualPosition * (slider.availableWidth - width)
                y: slider.topPadding + slider.availableHeight / 2 - height / 2
                width: 16
                height: 16
                radius: 8
                color: center.palette.textPrimary
            }
        }
    }

    // Lista de dispositivos; el marcado es el predeterminado.
    component DeviceList: Column {
        id: list
        required property var devices
        required property PwNode current
        required property bool sinks
        width: parent.width
        spacing: 2
        visible: devices.length > 1

        Repeater {
            model: list.devices

            delegate: Rectangle {
                id: device
                required property PwNode modelData
                readonly property bool active: modelData === list.current
                width: list.width
                height: 30
                radius: 8
                color: hover.hovered ? center.palette.stroke : "transparent"
                Accessible.role: Accessible.RadioButton
                Accessible.name: center.label(modelData)
                Accessible.checked: active

                Rectangle {
                    id: dot
                    anchors.left: parent.left
                    anchors.leftMargin: 10
                    anchors.verticalCenter: parent.verticalCenter
                    width: 8
                    height: 8
                    radius: 4
                    color: device.active ? center.palette.accent : "transparent"
                    border.width: device.active ? 0 : 1
                    border.color: center.palette.textSecondary
                }
                Text {
                    anchors.left: dot.right
                    anchors.leftMargin: 10
                    anchors.right: parent.right
                    anchors.rightMargin: 10
                    anchors.verticalCenter: parent.verticalCenter
                    text: center.label(device.modelData)
                    elide: Text.ElideRight
                    color: device.active ? center.palette.textPrimary : center.palette.textSecondary
                    font.family: center.palette.fontFamily
                    font.pixelSize: 13
                }
                HoverHandler { id: hover }
                TapHandler {
                    onTapped: {
                        if (list.sinks)
                            Pipewire.preferredDefaultAudioSink = device.modelData
                        else
                            Pipewire.preferredDefaultAudioSource = device.modelData
                    }
                }
            }
        }
    }

    Column {
        id: body

        anchors {
            left: parent.left
            right: parent.right
            top: parent.top
            margins: 12
        }
        spacing: 8
        focus: true
        Keys.onEscapePressed: center.close()

        SectionTitle { text: qsTr("Sonido") }
        VolumeRow { node: center.sink }
        DeviceList { devices: center.outputs; current: center.sink; sinks: true }

        Rectangle { width: parent.width; height: 1; color: center.palette.glassEdge }

        SectionTitle { text: qsTr("Micrófono") }
        VolumeRow { node: center.source; microphone: true }
        DeviceList { devices: center.inputs; current: center.source; sinks: false }

        Rectangle { width: parent.width; height: 1; color: center.palette.glassEdge }

        Row {
            width: parent.width
            spacing: 10
            leftPadding: 4
            bottomPadding: 2

            NetworkIndicator {
                id: network
                anchors.verticalCenter: parent.verticalCenter
                ink: center.palette.textPrimary
            }
            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: network.visible ? network.description : qsTr("Red no disponible")
                color: center.palette.textPrimary
                font.family: center.palette.fontFamily
                font.pixelSize: 13
            }
        }
    }
}
