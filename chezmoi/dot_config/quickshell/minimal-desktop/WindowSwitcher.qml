import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland

// Selector de ventanas con Alt+Tab, como el Cmd+Tab de macOS: una tira de
// vidrio con los iconos por uso reciente. Tab avanza, Shift+Tab retrocede y al
// soltar Alt se enfoca la elegida. Hyprland avisa de la liberación de Alt con
// un atajo que no consume la tecla, por si se suelta antes de que el panel
// tenga el teclado.
PanelWindow {
    id: switcher

    required property Theme palette
    property var windows: []
    // Direcciones por uso reciente, la activa primero. Se mantiene al cambiar el foco.
    property var recent: []
    property int selectedIndex: 0
    readonly property int cell: 92

    // Quickshell carga la lista de ventanas la primera vez que se pide y esa vez
    // la entrega vacía: se pide al arrancar para que el primer Alt+Tab ya la tenga.
    Component.onCompleted: Hyprland.refreshToplevels()

    function open(step) {
        if (visible) {
            move(step)
            return
        }
        // Las ventanas sin historial (abiertas antes que el shell) van al final.
        const rank = toplevel => {
            const index = recent.indexOf(toplevel.address)
            return index < 0 ? recent.length + (toplevel.lastIpcObject?.focusHistoryID ?? 0) : index
        }
        const list = Hyprland.toplevels.values
            .filter(toplevel => toplevel.workspace !== null)
            .sort((first, second) => rank(first) - rank(second))
        if (list.length === 0)
            return
        windows = list
        selectedIndex = list.length > 1 ? (step < 0 ? list.length - 1 : 1) : 0
        screen = Quickshell.screens.find(candidate => Hyprland.monitorFor(candidate)?.focused)
                 ?? Quickshell.screens[0]
        visible = true
        strip.forceActiveFocus()
    }

    Connections {
        target: Hyprland
        function onActiveToplevelChanged() {
            const address = Hyprland.activeToplevel?.address
            if (address)
                switcher.recent = [address, ...switcher.recent.filter(candidate => candidate !== address)].slice(0, 200)
        }
    }

    function move(step) {
        if (windows.length > 0)
            selectedIndex = (selectedIndex + step + windows.length) % windows.length
    }

    function commit() {
        if (!visible)
            return
        pendingAddress = windows[selectedIndex]?.address ?? ""
        visible = false
        // El panel tiene el teclado en exclusiva hasta cerrarse; si se enfoca
        // antes, Hyprland devuelve el foco a la ventana anterior.
        if (pendingAddress)
            focusLater.restart()
    }

    property string pendingAddress: ""

    // Salvaguarda: el panel tiene el teclado en exclusiva. Si no llega la
    // liberación de la tecla, se cancela solo tras 10 s sin actividad.
    Timer {
        id: idle
        interval: 10000
        running: switcher.visible
        onTriggered: switcher.cancel()
    }
    onSelectedIndexChanged: if (visible) idle.restart()

    Timer {
        id: focusLater
        interval: 40
        onTriggered: Hyprland.dispatch("hl.dsp.focus({ window = \"address:0x" + switcher.pendingAddress + "\" })")
    }

    function cancel() {
        visible = false
    }

    // appId de Wayland está desde que se abre la ventana; class de Hyprland puede tardar.
    function iconFor(toplevel) {
        const appId = toplevel?.wayland?.appId || toplevel?.lastIpcObject?.class || ""
        const entry = appId ? DesktopEntries.heuristicLookup(appId) : null
        const name = entry?.icon || appId.toLowerCase()
        return name ? Quickshell.iconPath(name, "application-x-executable")
                    : Quickshell.iconPath("application-x-executable")
    }

    visible: false
    color: "transparent"
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: Math.min(row.implicitWidth + 28, (screen?.width ?? 1920) - 80)
    implicitHeight: cell + 52
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-switcher"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    Rectangle {
        anchors.fill: parent
        radius: 24
        color: switcher.palette.floatingGlass
        border.width: 1
        border.color: switcher.palette.glassEdge
    }

    Item {
        id: strip
        anchors.fill: parent
        focus: true

        // Respaldo dentro del panel; el atajo de liberación de Hyprland es el principal.
        Keys.onReleased: event => {
            if (event.key === Qt.Key_Alt || event.key === Qt.Key_Meta)
                switcher.commit()
        }
        Keys.onPressed: event => {
            if (event.key === Qt.Key_Escape) {
                switcher.cancel()
            } else if (event.key === Qt.Key_Return || event.key === Qt.Key_Enter) {
                switcher.commit()
            } else if (event.key === Qt.Key_Right) {
                switcher.move(1)
            } else if (event.key === Qt.Key_Left) {
                switcher.move(-1)
            } else {
                return
            }
            event.accepted = true
        }

        Flickable {
            id: view
            anchors.top: parent.top
            anchors.topMargin: 14
            anchors.horizontalCenter: parent.horizontalCenter
            width: Math.min(row.implicitWidth, parent.width - 28)
            height: switcher.cell
            contentWidth: row.implicitWidth
            contentX: Math.max(0, Math.min(contentWidth - width,
                                           switcher.selectedIndex * switcher.cell - (width - switcher.cell) / 2))
            interactive: false
            clip: true

            Row {
                id: row

                Repeater {
                    model: switcher.windows

                    delegate: Item {
                        id: item
                        required property int index
                        required property HyprlandToplevel modelData
                        width: switcher.cell
                        height: switcher.cell
                        Accessible.role: Accessible.ListItem
                        Accessible.name: modelData?.title ?? ""

                        Rectangle {
                            anchors.fill: parent
                            anchors.margins: 4
                            radius: 18
                            color: item.index === switcher.selectedIndex
                                   ? Qt.alpha(switcher.palette.textPrimary, 0.16) : "transparent"
                        }
                        Image {
                            anchors.centerIn: parent
                            width: 60
                            height: 60
                            sourceSize.width: 120
                            sourceSize.height: 120
                            fillMode: Image.PreserveAspectFit
                            source: switcher.iconFor(item.modelData)
                            asynchronous: true
                        }
                        TapHandler {
                            onTapped: {
                                switcher.selectedIndex = item.index
                                switcher.commit()
                            }
                        }
                    }
                }
            }
        }

        Text {
            anchors.bottom: parent.bottom
            anchors.bottomMargin: 12
            anchors.horizontalCenter: parent.horizontalCenter
            width: parent.width - 40
            horizontalAlignment: Text.AlignHCenter
            elide: Text.ElideRight
            text: switcher.windows[switcher.selectedIndex]?.title ?? ""
            textFormat: Text.PlainText
            color: switcher.palette.textPrimary
            font.family: switcher.palette.fontFamily
            font.pixelSize: 13
        }
    }
}
