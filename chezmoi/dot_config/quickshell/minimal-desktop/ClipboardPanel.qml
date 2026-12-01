import QtQuick
import QtQuick.Controls
import Quickshell
import Quickshell.Hyprland
import Quickshell.Io
import Quickshell.Wayland

// Historial del portapapeles con cliphist, con el mismo vidrio que el lanzador.
// Enter copia la entrada elegida y cierra; Supr la borra del historial.
PanelWindow {
    id: panel

    required property Theme palette
    readonly property int resultLimit: 8
    property var entries: []
    readonly property var results: filter(search.text)
    property int selectedIndex: 0
    property bool loaded: false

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
        search.clear()
        selectedIndex = 0
        loaded = false
        reader.running = true
        visible = true
        search.forceActiveFocus()
    }

    function close() {
        visible = false
    }

    // cliphist list: "<id>\t<vista previa>", lo más reciente primero.
    function parse(text) {
        return text.split("\n").filter(line => line.includes("\t")).map(line => {
            const tab = line.indexOf("\t")
            const preview = line.slice(tab + 1)
            const binary = /^\[\[ binary data (.+?) (\w+) (\d+x\d+) \]\]$/.exec(preview)
            return {
                line: line,
                id: line.slice(0, tab),
                text: binary ? qsTr("Imagen %1 · %2 · %3").arg(binary[2].toUpperCase()).arg(binary[3].replace("x", "×")).arg(binary[1])
                             : preview.replace(/\s+/g, " ").trim(),
                image: binary !== null
            }
        })
    }

    function filter(text) {
        const query = text.trim().toLocaleLowerCase()
        const matches = query ? entries.filter(entry => entry.text.toLocaleLowerCase().includes(query)) : entries
        return matches.slice(0, resultLimit)
    }

    function moveSelection(delta) {
        if (results.length > 0)
            selectedIndex = (selectedIndex + delta + results.length) % results.length
    }

    function copy(entry) {
        if (!entry)
            return
        close()
        Quickshell.execDetached(["sh", "-c", "cliphist decode \"$1\" | wl-copy", "nndsk-clipboard", entry.id])
    }

    function remove(entry) {
        if (!entry)
            return
        Quickshell.execDetached(["sh", "-c", "printf '%s\\n' \"$1\" | cliphist delete", "nndsk-clipboard", entry.line])
        entries = entries.filter(candidate => candidate.id !== entry.id)
        selectedIndex = Math.min(selectedIndex, Math.max(0, results.length - 1))
    }

    Process {
        id: reader
        command: ["cliphist", "list"]
        stdout: StdioCollector {
            onStreamFinished: {
                panel.entries = panel.parse(text)
                panel.loaded = true
            }
        }
        onExited: panel.loaded = true
    }

    visible: false
    color: "transparent"
    anchors.top: true
    margins.top: 132
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: Math.max(1, Math.min(580, (screen?.width ?? 608) - 28))
    implicitHeight: content.implicitHeight + 28
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-clipboard"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    HyprlandFocusGrab {
        windows: [panel]
        active: panel.visible
        onCleared: panel.close()
    }

    Rectangle {
        anchors.fill: parent
        radius: panel.palette.launcherRadius
        color: panel.palette.floatingGlass
        border.width: 1
        border.color: panel.palette.glassEdge
    }

    Column {
        id: content

        anchors {
            left: parent.left
            right: parent.right
            top: parent.top
            margins: 14
        }
        spacing: 4

        TextField {
            id: search

            width: parent.width
            height: 44
            background: null
            placeholderText: qsTr("Buscar en el portapapeles")
            placeholderTextColor: panel.palette.textSecondary
            color: panel.palette.textPrimary
            selectionColor: panel.palette.accent
            selectedTextColor: panel.palette.surface
            font.family: panel.palette.fontFamily
            font.pixelSize: 20
            selectByMouse: true
            onTextChanged: panel.selectedIndex = 0

            Keys.onEscapePressed: panel.close()
            Keys.onUpPressed: panel.moveSelection(-1)
            Keys.onDownPressed: panel.moveSelection(1)
            Keys.onReturnPressed: panel.copy(panel.results[panel.selectedIndex])
            Keys.onEnterPressed: panel.copy(panel.results[panel.selectedIndex])
            Keys.onDeletePressed: event => {
                if (search.text.length === 0) {
                    panel.remove(panel.results[panel.selectedIndex])
                    event.accepted = true
                } else {
                    event.accepted = false
                }
            }
        }

        Text {
            visible: panel.loaded && panel.results.length === 0
            leftPadding: 10
            bottomPadding: 8
            text: panel.entries.length === 0 ? qsTr("El portapapeles está vacío") : qsTr("Sin coincidencias")
            color: panel.palette.textSecondary
            font.family: panel.palette.fontFamily
            font.pixelSize: 14
        }

        Repeater {
            model: panel.results

            delegate: Rectangle {
                id: row

                required property int index
                required property var modelData
                width: content.width
                height: 34
                radius: 8
                color: index === panel.selectedIndex ? panel.palette.stroke : "transparent"
                Accessible.name: modelData.text
                Accessible.role: Accessible.ListItem

                Text {
                    anchors.left: parent.left
                    anchors.leftMargin: 12
                    anchors.right: parent.right
                    anchors.rightMargin: 12
                    anchors.verticalCenter: parent.verticalCenter
                    text: row.modelData.text
                    elide: Text.ElideRight
                    color: row.modelData.image ? panel.palette.textSecondary : panel.palette.textPrimary
                    font.family: panel.palette.fontFamily
                    font.pixelSize: 14
                }

                HoverHandler {
                    onHoveredChanged: {
                        if (hovered)
                            panel.selectedIndex = row.index
                    }
                }

                TapHandler { onTapped: panel.copy(row.modelData) }
            }
        }

        Text {
            visible: panel.results.length > 0
            width: content.width
            topPadding: 4
            bottomPadding: 2
            rightPadding: 10
            horizontalAlignment: Text.AlignRight
            text: qsTr("Enter copia · Supr borra")
            color: panel.palette.textSecondary
            font.family: panel.palette.fontFamily
            font.pixelSize: 11
        }
    }
}
