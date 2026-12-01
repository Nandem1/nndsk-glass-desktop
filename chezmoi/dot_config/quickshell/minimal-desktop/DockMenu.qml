import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland

// Menú contextual del Dock, como en macOS: ventanas abiertas de la app,
// "Nueva ventana" y las acciones de su .desktop, anclar o quitar, y salir.
PanelWindow {
    id: menu

    required property Theme palette
    required property DockModel model
    property var app: null
    property real anchorX: 0
    property int edgeOffset: 0

    function open(targetApp, targetScreen, x, offset) {
        if (visible && app?.key === targetApp?.key) {
            close()
            return
        }
        app = targetApp
        screen = targetScreen
        anchorX = x
        edgeOffset = offset
        visible = true
        body.forceActiveFocus()
    }

    function close() {
        visible = false
    }

    // Filas del menú: { text, run, muted } o { separator: true }.
    readonly property var rows: {
        if (!app)
            return []
        const list = []
        for (const toplevel of app.windows)
            list.push({ text: toplevel.title || app.name, run: () => model.focusWindow(toplevel), check: toplevel.activated })
        if (list.length > 0)
            list.push({ separator: true })
        if (app.entry) {
            list.push({ text: app.windows.length > 0 ? qsTr("Nueva ventana") : qsTr("Abrir"), run: () => model.launch(app) })
            for (const action of app.entry.actions ?? [])
                list.push({ text: action.name, run: () => model.launch(app, action) })
            list.push({ separator: true })
            list.push(app.pinned ? { text: qsTr("Quitar del Dock"), run: () => model.unpin(app.key) }
                                 : { text: qsTr("Mantener en el Dock"), run: () => model.pin(app.key) })
        }
        if (app.windows.length > 0)
            list.push({ text: qsTr("Salir"), run: () => model.quit(app) })
        return list
    }

    // El cierre al pulsar fuera se arma un poco después de abrir (se abre con un clic).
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

    // La acción va tras cerrar el menú: con el teclado tomado, Hyprland devolvería el foco.
    property var pendingRun: null
    Timer {
        id: runLater
        interval: 40
        onTriggered: {
            const run = menu.pendingRun
            menu.pendingRun = null
            if (run)
                run()
        }
    }

    HyprlandFocusGrab {
        windows: [menu]
        active: menu.visible && menu.grabArmed
        onCleared: menu.close()
    }

    visible: false
    color: "transparent"
    anchors.bottom: true
    anchors.left: true
    margins.bottom: edgeOffset
    margins.left: Math.max(8, Math.min(anchorX - implicitWidth / 2, (screen?.width ?? 1920) - implicitWidth - 8))
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: 240
    implicitHeight: body.implicitHeight + 16
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-dockmenu"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.OnDemand : WlrKeyboardFocus.None

    Rectangle {
        anchors.fill: parent
        radius: 14
        color: menu.palette.floatingGlass
        border.width: 1
        border.color: menu.palette.glassEdge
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
        Keys.onEscapePressed: menu.close()

        Text {
            width: parent.width
            leftPadding: 10
            topPadding: 2
            bottomPadding: 4
            text: menu.app?.name ?? ""
            elide: Text.ElideRight
            color: menu.palette.textSecondary
            font.family: menu.palette.fontFamily
            font.pixelSize: 12
        }

        Repeater {
            model: menu.rows

            delegate: Item {
                id: row
                required property var modelData
                width: body.width
                height: modelData.separator ? 9 : 28

                Rectangle {
                    visible: !!row.modelData.separator
                    anchors.verticalCenter: parent.verticalCenter
                    x: 8
                    width: parent.width - 16
                    height: 1
                    color: menu.palette.glassEdge
                }

                Rectangle {
                    visible: !row.modelData.separator
                    anchors.fill: parent
                    radius: 8
                    color: hover.hovered ? menu.palette.stroke : "transparent"
                    Accessible.role: Accessible.MenuItem
                    Accessible.name: label.text

                    Text {
                        id: mark
                        anchors.left: parent.left
                        anchors.leftMargin: 8
                        anchors.verticalCenter: parent.verticalCenter
                        width: 14
                        text: row.modelData.check ? "•" : ""
                        color: menu.palette.textPrimary
                        font.pixelSize: 13
                    }
                    Text {
                        id: label
                        anchors.left: mark.right
                        anchors.right: parent.right
                        anchors.rightMargin: 10
                        anchors.verticalCenter: parent.verticalCenter
                        text: row.modelData.text ?? ""
                        textFormat: Text.PlainText
                        elide: Text.ElideRight
                        color: menu.palette.textPrimary
                        font.family: menu.palette.fontFamily
                        font.pixelSize: 13
                    }
                    HoverHandler { id: hover }
                    TapHandler {
                        onTapped: {
                            menu.pendingRun = row.modelData.run
                            menu.close()
                            runLater.restart()
                        }
                    }
                }
            }
        }
    }
}
