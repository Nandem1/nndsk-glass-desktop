import QtQuick
import QtQuick.Effects
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland
import Quickshell.Widgets

// Todas las ventanas del escritorio actual (Super+Ctrl+↑), como Mission Control
// en macOS: sobre el fondo de pantalla, sin velo, cada ventana vuela desde su
// sitio a su lugar en la vista, con su imagen en vivo y una sombra suave. Arriba,
// una franja de vidrio esmerilado con los escritorios del monitor y un + para
// uno nuevo. La barra y el Dock siguen a la vista (la capa respeta sus zonas).
// Un clic o Intro enfoca; flechas o Tab mueven; Esc o un clic en el fondo
// vuelven. La posición de cada ventana la da OverviewLayout.
PanelWindow {
    id: overview

    required property Theme palette
    property string wallpaper: ""
    property HyprlandMonitor monitor: null
    property HyprlandWorkspace workspace: null
    property var windows: []
    property bool arranged: false
    property int selectedIndex: -1
    property string pendingAddress: ""
    readonly property int stripHeight: 56
    // Escritorios de este monitor, en orden (los especiales no).
    readonly property var desktops: Hyprland.workspaces.values
        .filter(candidate => candidate.monitor === monitor && candidate.id > 0)
        .sort((a, b) => a.id - b.id)
    readonly property var area: ({
        x: 48,
        y: stripHeight + 36,
        width: Math.max(1, width - 96),
        height: Math.max(1, height - stripHeight - 36 - 48)   // abajo cabe el título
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
        Hyprland.refreshWorkspaces()
        wallpaper = currentWallpaper.read()
        screen = destination
        monitor = Hyprland.monitorFor(destination)
        show(monitor?.activeWorkspace ?? null)
        visible = true
        keys.forceActiveFocus()
    }

    // Muestra las ventanas de un escritorio, de arriba abajo y de izquierda a
    // derecha, como están en pantalla, y las hace volar a su sitio.
    function show(target) {
        workspace = target
        windows = (target?.toplevels.values ?? []).slice().sort((a, b) =>
            (geometry(a).y - geometry(b).y) || (geometry(a).x - geometry(b).x))
        selectedIndex = windows.findIndex(toplevel => toplevel.activated)
        arranged = false
        settle.restart()
    }

    // Otro escritorio sin salir de la vista, como en macOS.
    function switchTo(target) {
        if (!target || target === workspace)
            return
        Hyprland.dispatch("hl.dsp.focus({ workspace = " + target.id + " })")
        show(target)
    }

    // Un escritorio nuevo (el siguiente vacío de este monitor).
    function addDesktop() {
        Hyprland.dispatch("hl.dsp.focus({ workspace = \"emptym\" })")
        afterAdd.restart()
    }

    // Vuelve con la animación inversa y, si se eligió una, la enfoca.
    function close(address) {
        if (!visible || closing.running)
            return
        pendingAddress = address
        arranged = false
        closing.restart()
    }

    // Rectángulo actual de la ventana, relativo a esta capa (bajo la barra).
    function geometry(toplevel) {
        const ipc = toplevel?.lastIpcObject ?? {}
        const at = ipc.at ?? [0, 0]
        const size = ipc.size ?? [800, 600]
        return {
            x: at[0] - (monitor?.x ?? 0),
            y: at[1] - (monitor?.y ?? 0) - palette.barHeight,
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

    OverviewLayout {
        id: layout
        gap: 32
    }
    CurrentWallpaper { id: currentWallpaper }

    Timer {
        id: settle
        interval: 16
        onTriggered: overview.arranged = true
    }
    Timer {
        id: afterAdd
        interval: 120
        onTriggered: {
            Hyprland.refreshWorkspaces()
            overview.show(overview.monitor?.activeWorkspace ?? null)
        }
    }
    Timer {
        id: closing
        interval: 260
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
    exclusionMode: ExclusionMode.Normal
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-overview"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    // El fondo de pantalla, alineado con el de verdad (empieza bajo la barra).
    Rectangle {
        anchors.fill: parent
        color: overview.palette.surface
    }
    Image {
        id: backdrop
        y: -overview.palette.barHeight
        width: overview.width
        height: overview.screen?.height ?? overview.height
        source: overview.wallpaper ? encodeURI("file://" + overview.wallpaper) : ""
        sourceSize.width: width
        sourceSize.height: height
        fillMode: Image.PreserveAspectCrop
        asynchronous: false
        cache: true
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

    // Franja de escritorios: el fondo esmerilado, como el vidrio de macOS.
    Item {
        id: strip
        width: parent.width
        height: overview.stripHeight
        y: overview.arranged ? 0 : -height
        clip: true
        Behavior on y { NumberAnimation { duration: 300; easing.type: Easing.OutCubic } }

        MultiEffect {
            x: 0
            y: backdrop.y - strip.y
            width: backdrop.width
            height: backdrop.height
            source: backdrop
            blurEnabled: true
            blur: 1.0
            blurMax: 48
            autoPaddingEnabled: false
        }
        Rectangle {
            anchors.fill: parent
            color: overview.palette.glassEdge
        }
        Rectangle {
            anchors.bottom: parent.bottom
            width: parent.width
            height: 1
            color: overview.palette.strongGlassEdge
        }

        Row {
            anchors.centerIn: parent
            spacing: 8

            Repeater {
                model: overview.desktops

                delegate: Rectangle {
                    id: pill
                    required property HyprlandWorkspace modelData
                    required property int index
                    readonly property bool current: modelData === overview.workspace
                    width: name.implicitWidth + 28
                    height: 32
                    radius: height / 2
                    color: current || pillHover.hovered ? overview.palette.strongGlassEdge : "transparent"
                    Accessible.role: Accessible.Button
                    Accessible.name: name.text

                    Text {
                        id: name
                        anchors.centerIn: parent
                        // Un nombre propio si lo tiene; si no, su orden en este monitor.
                        text: /^\d+$/.test(pill.modelData.name) || !pill.modelData.name
                              ? (overview.desktops.length > 1 ? qsTr("Escritorio %1").arg(pill.index + 1) : qsTr("Escritorio"))
                              : pill.modelData.name
                        color: overview.palette.textPrimary
                        opacity: pill.current ? 1 : 0.8
                        font.family: overview.palette.fontFamily
                        font.pixelSize: 15
                    }
                    HoverHandler { id: pillHover }
                    TapHandler { onTapped: overview.switchTo(pill.modelData) }
                }
            }
        }

        // + : un escritorio nuevo.
        Item {
            anchors.right: parent.right
            anchors.rightMargin: 16
            anchors.verticalCenter: parent.verticalCenter
            width: 32
            height: 32
            Accessible.role: Accessible.Button
            Accessible.name: qsTr("Escritorio nuevo")

            Rectangle {
                anchors.fill: parent
                radius: width / 2
                color: plusHover.hovered ? overview.palette.strongGlassEdge : "transparent"
            }
            Rectangle { anchors.centerIn: parent; width: 16; height: 2; radius: 1; color: overview.palette.textPrimary }
            Rectangle { anchors.centerIn: parent; width: 2; height: 16; radius: 1; color: overview.palette.textPrimary }
            HoverHandler { id: plusHover }
            TapHandler { onTapped: overview.addDesktop() }
        }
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
            // Las mismas esquinas que la ventana, a la escala de la miniatura.
            readonly property real radius: Math.max(6, overview.palette.windowRadius * width / from.width)

            x: overview.arranged ? to.x : from.x
            y: overview.arranged ? to.y : from.y
            width: overview.arranged ? to.width : from.width
            height: overview.arranged ? to.height : from.height
            Behavior on x { NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }
            Behavior on y { NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }
            Behavior on width { NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }
            Behavior on height { NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }
            Accessible.role: Accessible.Button
            Accessible.name: modelData.title

            RectangularShadow {
                anchors.fill: parent
                offset.y: 10
                radius: thumb.radius
                blur: 36
                spread: 0
                color: Qt.alpha(overview.palette.scrim, 0.45)
                opacity: overview.arranged ? 1 : 0
                Behavior on opacity { NumberAnimation { duration: 320 } }
            }

            ClippingRectangle {
                anchors.fill: parent
                radius: thumb.radius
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

            // Selección: un borde claro, como el resaltado de macOS.
            Rectangle {
                anchors.fill: parent
                anchors.margins: -3
                radius: thumb.radius + 3
                color: "transparent"
                border.width: 3
                border.color: overview.palette.strongGlassEdge
                opacity: thumb.selected && overview.arranged ? 1 : 0
                Behavior on opacity { NumberAnimation { duration: 120 } }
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
