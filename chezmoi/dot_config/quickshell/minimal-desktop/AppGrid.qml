import QtQuick
import QtQuick.Controls
import Quickshell
import Quickshell.Wayland

// Todas las aplicaciones (Super+G), como la vista de apps del macOS actual: un
// panel de vidrio centrado con las apps en orden alfabético. Escribir filtra con
// la búsqueda de Spotlight; flechas e Intro eligen; Esc o un clic fuera
// cierran; clic derecho ancla al Dock.
PanelWindow {
    id: grid

    required property Theme palette
    required property Launcher launcher
    property DockModel dock: null
    readonly property var apps: launcher.matching(search.text)
    readonly property int cellWidth: 128
    readonly property int cellHeight: 120
    readonly property int columns: Math.max(3, Math.min(6, Math.floor(((screen?.width ?? 1280) - 200) / cellWidth)))
    readonly property int rows: Math.max(2, Math.min(4, Math.floor(((screen?.height ?? 900) - 360) / cellHeight)))
    property int selectedIndex: 0

    function toggle(requestedScreen) {
        if (visible) {
            close()
            return
        }
        const destination = requestedScreen ?? FocusedScreen.find()
        if (!destination)
            return
        screen = destination
        search.clear()
        selectedIndex = 0
        view.positionViewAtBeginning()
        visible = true
        search.forceActiveFocus()
        appear.restart()
    }

    function close() {
        visible = false
    }

    function launch(entry) {
        if (!entry)
            return
        close()
        launcher.launch(entry)
    }

    function moveSelection(delta) {
        if (apps.length === 0)
            return
        selectedIndex = Math.max(0, Math.min(apps.length - 1, selectedIndex + delta))
        view.positionViewAtIndex(selectedIndex, GridView.Contain)
    }

    visible: false
    color: "transparent"
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: columns * cellWidth + 40
    implicitHeight: view.y + view.height + 20
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-apps"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    OutsideClose { panel: grid }

    GlassSurface {
        palette: grid.palette
        radius: grid.palette.cardRadius
    }

    Item {
        id: content
        anchors.fill: parent

        ParallelAnimation {
            id: appear
            NumberAnimation { target: content; property: "opacity"; from: 0; to: 1; duration: 200; easing.type: Easing.OutCubic }
            NumberAnimation { target: content; property: "scale"; from: 0.97; to: 1; duration: 260; easing.type: Easing.OutCubic }
        }

        Rectangle {
            id: field
            anchors.horizontalCenter: parent.horizontalCenter
            y: 20
            width: 320
            height: 36
            radius: height / 2
            color: grid.palette.controlGlass
            border.width: 1
            border.color: grid.palette.glassEdge

            TextField {
                id: search
                anchors.fill: parent
                leftPadding: 36
                rightPadding: 16
                background: null
                color: grid.palette.textPrimary
                selectionColor: grid.palette.accent
                selectedTextColor: grid.palette.surface
                font.family: grid.palette.fontFamily
                font.pixelSize: 15
                onTextChanged: {
                    grid.selectedIndex = 0
                    view.positionViewAtBeginning()
                }

                Keys.onEscapePressed: grid.close()
                Keys.onLeftPressed: grid.moveSelection(-1)
                Keys.onRightPressed: grid.moveSelection(1)
                Keys.onUpPressed: grid.moveSelection(-grid.columns)
                Keys.onDownPressed: grid.moveSelection(grid.columns)
                Keys.onReturnPressed: grid.launch(grid.apps[grid.selectedIndex])
                Keys.onEnterPressed: grid.launch(grid.apps[grid.selectedIndex])
            }

            // Lupa siempre; «Buscar» mientras está vacío.
            Row {
                x: 14
                anchors.verticalCenter: parent.verticalCenter
                spacing: 8

                Canvas {
                    anchors.verticalCenter: parent.verticalCenter
                    width: 14
                    height: 14
                    onPaint: {
                        const ctx = getContext("2d")
                        ctx.clearRect(0, 0, width, height)
                        ctx.strokeStyle = grid.palette.textSecondary
                        ctx.lineWidth = 1.5
                        ctx.lineCap = "round"
                        ctx.beginPath()
                        ctx.arc(5.8, 5.8, 4.3, 0, 2 * Math.PI)
                        ctx.moveTo(9, 9)
                        ctx.lineTo(12.8, 12.8)
                        ctx.stroke()
                    }
                }
                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    visible: search.text.length === 0
                    text: qsTr("Buscar")
                    color: grid.palette.textSecondary
                    font.family: grid.palette.fontFamily
                    font.pixelSize: 15
                }
            }
        }

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            anchors.top: field.bottom
            anchors.topMargin: 40
            visible: grid.apps.length === 0
            text: qsTr("Sin aplicaciones encontradas")
            color: grid.palette.textSecondary
            font.family: grid.palette.fontFamily
            font.pixelSize: 15
        }

        GridView {
            id: view
            anchors.top: field.bottom
            anchors.topMargin: 16
            anchors.horizontalCenter: parent.horizontalCenter
            width: grid.columns * grid.cellWidth
            height: grid.rows * grid.cellHeight
            cellWidth: grid.cellWidth
            cellHeight: grid.cellHeight
            clip: true
            boundsBehavior: Flickable.StopAtBounds
            model: grid.apps

            delegate: Item {
                id: cell
                required property int index
                required property DesktopEntry modelData
                width: grid.cellWidth
                height: grid.cellHeight
                Accessible.name: modelData.name
                Accessible.role: Accessible.Button

                Rectangle {
                    anchors.fill: parent
                    anchors.margins: 6
                    radius: grid.palette.menuRadius
                    color: grid.palette.stroke
                    opacity: cell.index === grid.selectedIndex || hover.hovered ? 0.55 : 0
                    Behavior on opacity { NumberAnimation { duration: 120 } }
                }

                Image {
                    id: icon
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: 14
                    width: 60
                    height: 60
                    sourceSize.width: width * 2
                    sourceSize.height: height * 2
                    fillMode: Image.PreserveAspectFit
                    asynchronous: true
                    source: Quickshell.iconPath(cell.modelData.icon, "application-x-executable")
                }

                Text {
                    anchors.top: icon.bottom
                    anchors.topMargin: 10
                    anchors.horizontalCenter: parent.horizontalCenter
                    width: parent.width - 16
                    horizontalAlignment: Text.AlignHCenter
                    text: cell.modelData.name
                    elide: Text.ElideRight
                    maximumLineCount: 2
                    wrapMode: Text.Wrap
                    color: grid.palette.textPrimary
                    font.family: grid.palette.fontFamily
                    font.pixelSize: 12
                }

                HoverHandler { id: hover }
                TapHandler { onTapped: grid.launch(cell.modelData) }
                TapHandler {
                    acceptedButtons: Qt.RightButton
                    onTapped: grid.dock?.pin(cell.modelData.id)
                }
            }
        }
    }
}
