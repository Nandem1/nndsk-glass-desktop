import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland

// Menú de sesión bajo el extremo derecho de la barra, al estilo del menú Apple.
// Cerrar sesión, reiniciar y apagar piden una segunda pulsación. Con
// NND_SK_SESSION_DRYRUN=1 solo registra el comando, para probarlo sin efectos.
PanelWindow {
    id: menu

    required property Theme palette
    readonly property bool dryRun: Quickshell.env("NND_SK_SESSION_DRYRUN") === "1"
    readonly property var actions: [
        { id: "lock", label: qsTr("Bloquear"), confirm: false, command: ["loginctl", "lock-session"] },
        { id: "suspend", label: qsTr("Suspender"), confirm: false, command: ["systemctl", "suspend"] },
        { id: "logout", label: qsTr("Cerrar sesión"), confirm: true, command: ["uwsm", "stop"] },
        { id: "reboot", label: qsTr("Reiniciar"), confirm: true, command: ["systemctl", "reboot"] },
        { id: "poweroff", label: qsTr("Apagar"), confirm: true, command: ["systemctl", "poweroff"] },
    ]
    property int selectedIndex: 0
    property string pending: ""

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
        selectedIndex = 0
        pending = ""
        visible = true
        list.forceActiveFocus()
    }

    function close() {
        visible = false
        pending = ""
    }

    function choose(index) {
        const action = actions[index]
        if (!action)
            return
        selectedIndex = index
        if (action.confirm && pending !== action.id) {
            pending = action.id
            return
        }
        close()
        if (dryRun) {
            console.info("nndsk-session: " + action.command.join(" "))
            return
        }
        Quickshell.execDetached(action.command)
    }

    function moveSelection(delta) {
        selectedIndex = (selectedIndex + delta + actions.length) % actions.length
        pending = ""
    }

    visible: false
    color: "transparent"
    anchors.top: true
    anchors.right: true
    margins.top: palette.barHeight + 6
    margins.right: palette.inset - 4
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: 220
    implicitHeight: list.implicitHeight + 16
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-session"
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
        onTriggered: menu.grabArmed = menu.visible
    }

    HyprlandFocusGrab {
        windows: [menu]
        active: menu.visible && menu.grabArmed
        onCleared: menu.close()
    }

    Rectangle {
        anchors.fill: parent
        radius: 14
        color: menu.palette.floatingGlass
        border.width: 1
        border.color: menu.palette.glassEdge
    }

    Column {
        id: list

        anchors {
            left: parent.left
            right: parent.right
            top: parent.top
            margins: 8
        }
        spacing: 2
        focus: true

        Keys.onEscapePressed: menu.close()
        Keys.onUpPressed: menu.moveSelection(-1)
        Keys.onDownPressed: menu.moveSelection(1)
        Keys.onReturnPressed: menu.choose(menu.selectedIndex)
        Keys.onEnterPressed: menu.choose(menu.selectedIndex)

        Repeater {
            model: menu.actions

            delegate: Rectangle {
                id: item

                required property int index
                required property var modelData
                readonly property bool confirming: menu.pending === modelData.id

                width: list.width
                height: 32
                radius: 8
                color: index === menu.selectedIndex ? menu.palette.stroke : "transparent"
                Accessible.role: Accessible.MenuItem
                Accessible.name: label.text

                // Separa bloquear y suspender de las acciones que cierran la sesión.
                Rectangle {
                    visible: item.index === 2
                    anchors.bottom: parent.top
                    anchors.bottomMargin: 1
                    x: 8
                    width: parent.width - 16
                    height: 1
                    color: menu.palette.glassEdge
                }

                Text {
                    id: label
                    anchors.left: parent.left
                    anchors.leftMargin: 12
                    anchors.verticalCenter: parent.verticalCenter
                    text: item.confirming ? qsTr("¿%1?").arg(item.modelData.label) : item.modelData.label
                    color: item.confirming ? menu.palette.accentRose : menu.palette.textPrimary
                    font.family: menu.palette.fontFamily
                    font.pixelSize: 14
                }

                Text {
                    visible: item.confirming
                    anchors.right: parent.right
                    anchors.rightMargin: 12
                    anchors.verticalCenter: parent.verticalCenter
                    text: qsTr("otra vez")
                    color: menu.palette.textSecondary
                    font.family: menu.palette.fontFamily
                    font.pixelSize: 12
                }

                HoverHandler {
                    onHoveredChanged: {
                        if (hovered && menu.selectedIndex !== item.index) {
                            menu.selectedIndex = item.index
                            menu.pending = ""
                        }
                    }
                }

                TapHandler { onTapped: menu.choose(item.index) }
            }
        }
    }
}
