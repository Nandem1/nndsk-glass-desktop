import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland
import Quickshell.Widgets

// Todas las ventanas del escritorio actual (Super+Ctrl+↑), como Mission Control:
// cada ventana vuela desde su sitio a una cuadrícula sobre el velo, con su imagen
// en vivo. Un clic o Intro la enfoca; flechas o Tab mueven la selección; Esc o
// un clic en el fondo vuelven. La posición de cada una la da OverviewLayout.
PanelWindow {
    id: overview

    required property Theme palette
    property HyprlandMonitor monitor: null
    property var windows: []
    property bool arranged: false
    property int selectedIndex: -1
    property string pendingAddress: ""
    readonly property var area: ({
        x: 60,
        y: palette.barHeight + 60,
        width: Math.max(1, width - 120),
        height: Math.max(1, height - palette.barHeight - 60 - 140)   // sobre el Dock
    })
    readonly property var targets: layout.arrange(windows.map(geometry), area)

    function toggle(requestedScreen) {
        if (visible) {
            close("")
            return
        }
        const destination = requestedScreen ?? FocusedScreen.find()
        if (!destination)
            return
        Hyprland.refreshToplevels()
        screen = destination
        monitor = Hyprland.monitorFor(destination)
        const workspace = monitor?.activeWorkspace
        // De arriba abajo y de izquierda a derecha, como están en pantalla.
        windows = (workspace?.toplevels.values ?? []).slice().sort((a, b) =>
            (geometry(a).y - geometry(b).y) || (geometry(a).x - geometry(b).x))
        selectedIndex = windows.findIndex(toplevel => toplevel.activated)
        arranged = false
        visible = true
        keys.forceActiveFocus()
        settle.restart()
    }

    // Vuelve con la animación inversa y, si se eligió una, la enfoca.
    function close(address) {
        if (!visible || closing.running)
            return
        pendingAddress = address
        arranged = false
        closing.restart()
    }

    // Rectángulo actual de la ventana, relativo a esta pantalla.
    function geometry(toplevel) {
        const ipc = toplevel?.lastIpcObject ?? {}
        const at = ipc.at ?? [0, 0]
        const size = ipc.size ?? [800, 600]
        return {
            x: at[0] - (monitor?.x ?? 0),
            y: at[1] - (monitor?.y ?? 0),
            width: Math.max(1, size[0]),
            height: Math.max(1, size[1])
        }
    }

    // appId de Wayland está desde que se abre la ventana; class de Hyprland puede tardar.
    function iconFor(toplevel) {
        const appId = toplevel?.wayland?.appId || toplevel?.lastIpcObject?.class || ""
        const entry = appId ? DesktopEntries.heuristicLookup(appId) : null
        return Quickshell.iconPath(entry?.icon || appId.toLowerCase() || "application-x-executable",
                                   "application-x-executable")
    }

    function move(step) {
        if (windows.length > 0)
            selectedIndex = ((selectedIndex < 0 ? 0 : selectedIndex) + step + windows.length) % windows.length
    }

    OverviewLayout { id: layout }

    Timer {
        id: settle
        interval: 16
        onTriggered: overview.arranged = true
    }
    Timer {
        id: closing
        interval: 240
        onTriggered: {
            overview.visible = false
            overview.windows = []
            // El panel tenía el teclado en exclusiva: se enfoca después de cerrarlo.
            if (overview.pendingAddress)
                focusLater.restart()
        }
    }
    Timer {
        id: focusLater
        interval: 40
        onTriggered: Hyprland.dispatch("hl.dsp.focus({ window = \"address:0x" + overview.pendingAddress + "\" })")
    }

    visible: false
    color: "transparent"
    anchors { top: true; bottom: true; left: true; right: true }
    exclusionMode: ExclusionMode.Ignore
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-overview"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    // Velo: el mismo del centro de notificaciones (nndsk-veil). Un clic vuelve.
    Rectangle {
        anchors.fill: parent
        color: overview.palette.scrim
        opacity: overview.arranged ? 1 : 0
        Behavior on opacity { NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
        TapHandler { onTapped: overview.close("") }
    }

    Item {
        id: keys
        focus: true
        Keys.onEscapePressed: overview.close("")
        Keys.onLeftPressed: overview.move(-1)
        Keys.onRightPressed: overview.move(1)
        Keys.onTabPressed: overview.move(1)
        Keys.onBacktabPressed: overview.move(-1)
        Keys.onReturnPressed: overview.close(overview.windows[overview.selectedIndex]?.address ?? "")
        Keys.onEnterPressed: overview.close(overview.windows[overview.selectedIndex]?.address ?? "")
    }

    Text {
        anchors.centerIn: parent
        visible: overview.windows.length === 0
        opacity: overview.arranged ? 1 : 0
        text: qsTr("No hay ventanas en este escritorio")
        color: overview.palette.textSecondary
        font.family: overview.palette.fontFamily
        font.pixelSize: 15
    }

    Repeater {
        model: overview.windows

        delegate: Item {
            id: thumb

            required property int index
            required property HyprlandToplevel modelData
            readonly property var from: overview.geometry(modelData)
            readonly property var to: overview.targets[index] ?? from
            readonly property bool selected: index === overview.selectedIndex || hover.hovered

            x: overview.arranged ? to.x : from.x
            y: overview.arranged ? to.y : from.y
            width: overview.arranged ? to.width : from.width
            height: overview.arranged ? to.height : from.height
            Behavior on x { NumberAnimation { duration: 300; easing.type: Easing.OutCubic } }
            Behavior on y { NumberAnimation { duration: 300; easing.type: Easing.OutCubic } }
            Behavior on width { NumberAnimation { duration: 300; easing.type: Easing.OutCubic } }
            Behavior on height { NumberAnimation { duration: 300; easing.type: Easing.OutCubic } }
            Accessible.role: Accessible.Button
            Accessible.name: modelData.title

            // Borde de selección, por fuera de la imagen.
            Rectangle {
                anchors.fill: parent
                anchors.margins: -4
                radius: overview.palette.menuRadius + 4
                color: "transparent"
                border.width: 3
                border.color: overview.palette.accent
                opacity: thumb.selected && overview.arranged ? 1 : 0
                Behavior on opacity { NumberAnimation { duration: 120 } }
            }

            ClippingRectangle {
                anchors.fill: parent
                radius: overview.palette.menuRadius
                color: overview.palette.surface

                Image {
                    anchors.centerIn: parent
                    width: 64
                    height: 64
                    visible: !capture.hasContent
                    sourceSize.width: 128
                    sourceSize.height: 128
                    source: overview.iconFor(thumb.modelData)
                }
                ScreencopyView {
                    id: capture
                    anchors.fill: parent
                    captureSource: overview.visible ? thumb.modelData.wayland : null
                    live: true
                }
            }

            // Icono y título, debajo de la ventana bajo el puntero o elegida.
            Rectangle {
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.top: parent.bottom
                anchors.topMargin: 10
                width: Math.min(label.implicitWidth + 54, Math.max(120, thumb.width))
                height: 28
                radius: height / 2
                color: overview.palette.controlGlass
                border.width: 1
                border.color: overview.palette.glassEdge
                opacity: thumb.selected && overview.arranged ? 1 : 0
                Behavior on opacity { NumberAnimation { duration: 120 } }

                Image {
                    id: badge
                    x: 10
                    anchors.verticalCenter: parent.verticalCenter
                    width: 16
                    height: 16
                    sourceSize.width: 32
                    sourceSize.height: 32
                    source: overview.iconFor(thumb.modelData)
                }
                Text {
                    id: label
                    anchors.left: badge.right
                    anchors.leftMargin: 8
                    anchors.right: parent.right
                    anchors.rightMargin: 12
                    anchors.verticalCenter: parent.verticalCenter
                    text: thumb.modelData.title
                    elide: Text.ElideRight
                    color: overview.palette.textPrimary
                    font.family: overview.palette.fontFamily
                    font.pixelSize: 12
                }
            }

            HoverHandler {
                id: hover
                onHoveredChanged: if (hovered) overview.selectedIndex = thumb.index
            }
            TapHandler { onTapped: overview.close(thumb.modelData.address) }
        }
    }
}
