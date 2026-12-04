import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Wayland

// Hoja de atajos (Super+F1): lo que Hyprland tiene cargado ahora, leído con
// «hyprctl binds -j» al abrir. Sale cada atajo con descripción, también los del
// usuario en user.lua («Grupo: acción»). Esc o un clic fuera la cierran.
PanelWindow {
    id: sheet

    required property Theme palette
    property var groups: []
    readonly property int columnWidth: 330
    readonly property int columnCount: Math.max(1, Math.min(3, Math.floor(((screen?.width ?? 1100) - 120) / (columnWidth + 32))))

    function toggle(requestedScreen) {
        if (visible) {
            close()
            return
        }
        const destination = requestedScreen ?? FocusedScreen.find()
        if (!destination)
            return
        screen = destination
        reader.running = true
    }

    function close() {
        visible = false
    }

    Shortcuts { id: shortcuts }

    Process {
        id: reader
        command: ["hyprctl", "binds", "-j"]
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    sheet.groups = shortcuts.groups(JSON.parse(text))
                } catch (error) {
                    sheet.groups = []
                }
                sheet.visible = true
                body.forceActiveFocus()
            }
        }
    }

    visible: false
    color: "transparent"
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: body.implicitWidth + 56
    implicitHeight: body.implicitHeight + 48
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-shortcuts"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    OutsideClose { panel: sheet }

    GlassSurface {
        palette: sheet.palette
        radius: sheet.palette.cardRadius
    }

    component Keycap: Rectangle {
        required property string modelData
        readonly property bool separator: modelData === "…"
        implicitWidth: separator ? caption.implicitWidth : Math.max(22, caption.implicitWidth + 12)
        implicitHeight: 22
        radius: 6
        color: separator ? "transparent" : sheet.palette.controlGlass
        border.width: separator ? 0 : 1
        border.color: sheet.palette.glassEdge

        Text {
            id: caption
            anchors.centerIn: parent
            text: parent.modelData
            color: sheet.palette.textPrimary
            font.family: sheet.palette.fontFamily
            font.pixelSize: 11
        }
    }

    Column {
        id: body

        x: 28
        y: 24
        spacing: 18
        focus: true
        Keys.onEscapePressed: sheet.close()

        Text {
            text: qsTr("Atajos de teclado")
            color: sheet.palette.textPrimary
            font.family: sheet.palette.fontFamily
            font.pixelSize: 18
            font.weight: Font.DemiBold
        }

        Text {
            visible: sheet.groups.length === 0
            text: qsTr("Hyprland no devolvió atajos con descripción.")
            color: sheet.palette.textSecondary
            font.family: sheet.palette.fontFamily
            font.pixelSize: 13
        }

        Row {
            spacing: 32

            Repeater {
                model: shortcuts.columns(sheet.groups, sheet.columnCount)

                delegate: Column {
                    required property var modelData
                    width: sheet.columnWidth
                    spacing: 16

                    Repeater {
                        model: parent.modelData

                        delegate: Column {
                            id: group
                            required property var modelData
                            width: sheet.columnWidth
                            spacing: 6

                            Text {
                                text: group.modelData.title
                                color: sheet.palette.textSecondary
                                font.family: sheet.palette.fontFamily
                                font.pixelSize: 12
                                font.weight: Font.DemiBold
                            }

                            Repeater {
                                model: group.modelData.rows

                                // Si las teclas ocupan más de media columna, van debajo del texto.
                                delegate: Item {
                                    id: row
                                    required property var modelData
                                    readonly property bool stacked: keys.implicitWidth > sheet.columnWidth / 2
                                    width: sheet.columnWidth
                                    height: stacked ? label.implicitHeight + 4 + keys.implicitHeight
                                                    : Math.max(label.implicitHeight, keys.implicitHeight)

                                    Text {
                                        id: label
                                        width: row.stacked ? row.width : row.width - keys.implicitWidth - 12
                                        y: row.stacked ? 0 : (row.height - implicitHeight) / 2
                                        text: row.modelData.label
                                        wrapMode: Text.Wrap
                                        color: sheet.palette.textPrimary
                                        font.family: sheet.palette.fontFamily
                                        font.pixelSize: 13
                                    }

                                    // Combinaciones de la fila, separadas por «o».
                                    Row {
                                        id: keys
                                        x: row.width - implicitWidth
                                        y: row.stacked ? label.implicitHeight + 4 : (row.height - implicitHeight) / 2
                                        spacing: 8

                                        Repeater {
                                            model: row.modelData.combos

                                            delegate: Row {
                                                id: combo
                                                required property var modelData
                                                required property int index
                                                spacing: 3

                                                Text {
                                                    visible: combo.index > 0
                                                    anchors.verticalCenter: parent.verticalCenter
                                                    rightPadding: 5
                                                    text: qsTr("o")
                                                    color: sheet.palette.textSecondary
                                                    font.family: sheet.palette.fontFamily
                                                    font.pixelSize: 11
                                                }
                                                Repeater {
                                                    model: combo.modelData
                                                    delegate: Keycap {}
                                                }
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
