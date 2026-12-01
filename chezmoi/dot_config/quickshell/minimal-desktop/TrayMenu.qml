import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland

// Menú de vidrio para los iconos de la bandeja (Steam, Discord…), dibujado por
// el perfil en lugar del menú nativo de Qt. Las entradas llegan por DBusMenu.
// Los submenús se abren dentro del mismo panel, con una fila para volver.
PanelWindow {
    id: trayMenu

    required property Theme palette
    property var stack: []            // menús abiertos, el último es el visible
    readonly property var current: stack.length > 0 ? stack[stack.length - 1] : null
    property real anchorX: 0

    function open(menu, targetScreen, x) {
        if (!menu)
            return
        if (visible && stack[0] === menu) {
            close()
            return
        }
        screen = targetScreen
        anchorX = x
        stack = [menu]
        visible = true
        body.forceActiveFocus()
    }

    function close() {
        visible = false
        stack = []
    }

    function back() {
        if (stack.length > 1)
            stack = stack.slice(0, -1)
        else
            close()
    }

    // DBusMenu marca los atajos con "_"; "__" es un guion bajo literal.
    function cleanText(text) {
        return (text || "").replace(/__/g, "\u0000").replace(/_/g, "").replace(/\u0000/g, "_")
    }

    function choose(entry) {
        if (!entry || entry.isSeparator || !entry.enabled)
            return
        if (entry.hasChildren) {
            stack = [...stack, entry]
            return
        }
        entry.triggered()
        close()
    }

    QsMenuOpener {
        id: opener
        menu: trayMenu.current
    }

    visible: false
    color: "transparent"
    anchors.top: true
    anchors.left: true
    margins.top: palette.barHeight + 6
    margins.left: Math.max(8, Math.min(anchorX - implicitWidth / 2, (screen?.width ?? 1920) - implicitWidth - 8))
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: 250
    implicitHeight: body.implicitHeight + 16
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-traymenu"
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
        onTriggered: trayMenu.grabArmed = trayMenu.visible
    }

    HyprlandFocusGrab {
        windows: [trayMenu]
        active: trayMenu.visible && trayMenu.grabArmed
        onCleared: trayMenu.close()
    }

    Rectangle {
        anchors.fill: parent
        radius: 14
        color: trayMenu.palette.floatingGlass
        border.width: 1
        border.color: trayMenu.palette.glassEdge
    }

    Column {
        id: body

        anchors {
            left: parent.left
            right: parent.right
            top: parent.top
            margins: 8
        }
        spacing: 1
        focus: true
        Keys.onEscapePressed: trayMenu.back()

        // Fila para volver desde un submenú.
        Rectangle {
            visible: trayMenu.stack.length > 1
            width: parent.width
            height: 28
            radius: 8
            color: backHover.hovered ? trayMenu.palette.stroke : "transparent"
            Text {
                anchors.left: parent.left
                anchors.leftMargin: 10
                anchors.verticalCenter: parent.verticalCenter
                text: "‹  " + trayMenu.cleanText(trayMenu.current?.text ?? "")
                color: trayMenu.palette.textSecondary
                font.family: trayMenu.palette.fontFamily
                font.pixelSize: 13
            }
            HoverHandler { id: backHover }
            TapHandler { onTapped: trayMenu.back() }
        }

        Repeater {
            model: opener.children

            delegate: Item {
                id: row
                required property QsMenuEntry modelData
                width: body.width
                height: modelData.isSeparator ? 9 : 28

                Rectangle {
                    visible: row.modelData.isSeparator
                    anchors.verticalCenter: parent.verticalCenter
                    x: 8
                    width: parent.width - 16
                    height: 1
                    color: trayMenu.palette.glassEdge
                }

                Rectangle {
                    visible: !row.modelData.isSeparator
                    anchors.fill: parent
                    radius: 8
                    color: hover.hovered && row.modelData.enabled ? trayMenu.palette.stroke : "transparent"
                    opacity: row.modelData.enabled ? 1 : 0.45
                    Accessible.role: Accessible.MenuItem
                    Accessible.name: label.text

                    // Marca de verificación o de opción elegida.
                    Text {
                        id: check
                        anchors.left: parent.left
                        anchors.leftMargin: 8
                        anchors.verticalCenter: parent.verticalCenter
                        width: 14
                        text: row.modelData.checkState === Qt.Checked ? "✓" : ""
                        color: trayMenu.palette.textPrimary
                        font.pixelSize: 12
                    }
                    Image {
                        id: icon
                        anchors.left: check.right
                        anchors.leftMargin: 2
                        anchors.verticalCenter: parent.verticalCenter
                        width: row.modelData.icon ? 16 : 0
                        height: 16
                        sourceSize.width: 32
                        sourceSize.height: 32
                        source: row.modelData.icon
                        fillMode: Image.PreserveAspectFit
                    }
                    Text {
                        id: label
                        anchors.left: icon.right
                        anchors.leftMargin: icon.width > 0 ? 8 : 0
                        anchors.right: chevron.left
                        anchors.rightMargin: 6
                        anchors.verticalCenter: parent.verticalCenter
                        text: trayMenu.cleanText(row.modelData.text)
                        textFormat: Text.PlainText
                        elide: Text.ElideRight
                        color: trayMenu.palette.textPrimary
                        font.family: trayMenu.palette.fontFamily
                        font.pixelSize: 13
                    }
                    Text {
                        id: chevron
                        anchors.right: parent.right
                        anchors.rightMargin: 10
                        anchors.verticalCenter: parent.verticalCenter
                        text: row.modelData.hasChildren ? "›" : ""
                        color: trayMenu.palette.textSecondary
                        font.pixelSize: 15
                    }
                    HoverHandler { id: hover }
                    TapHandler { onTapped: trayMenu.choose(row.modelData) }
                }
            }
        }
    }
}
