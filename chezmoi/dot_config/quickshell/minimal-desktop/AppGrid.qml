import QtQuick
import QtQuick.Controls
import Quickshell
import Quickshell.Wayland

// Lista de aplicaciones a pantalla completa (Super+G), como Launchpad: todas las
// apps en orden alfabético sobre el escritorio desenfocado. Escribir filtra con
// la búsqueda de Spotlight; flechas e Intro eligen; Esc o un clic en el fondo
// cierran; clic derecho ancla al Dock. El fondo es el velo del centro de
// notificaciones (nndsk-veil en minimal-hyprglass.lua).
PanelWindow {
    id: grid

    required property Theme palette
    required property Launcher launcher
    property DockModel dock: null
    readonly property var apps: launcher.matching(search.text)
    readonly property int cellWidth: 156
    readonly property int cellHeight: 148
    readonly property int columns: Math.max(1, Math.min(7, Math.floor(((screen?.width ?? 1280) - 160) / cellWidth)))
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
    anchors { top: true; bottom: true; left: true; right: true }
    exclusionMode: ExclusionMode.Ignore
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-apps"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    // Velo; un clic en él cierra.
    Rectangle {
        anchors.fill: parent
        color: grid.palette.scrim
        TapHandler { onTapped: grid.close() }
    }

    Item {
        id: content
        anchors.fill: parent

        ParallelAnimation {
            id: appear
            NumberAnimation { target: content; property: "opacity"; from: 0; to: 1; duration: 200; easing.type: Easing.OutCubic }
            NumberAnimation { target: content; property: "scale"; from: 1.05; to: 1; duration: 260; easing.type: Easing.OutCubic }
        }

        Rectangle {
            id: field
            anchors.horizontalCenter: parent.horizontalCenter
            y: grid.palette.barHeight + 48
            width: 320
            height: 36
            radius: height / 2
            color: grid.palette.controlGlass
            border.width: 1
            border.color: grid.palette.glassEdge

            TextField {
                id: search
                anchors.fill: parent
                leftPadding: 16
                rightPadding: 16
                background: null
                color: grid.palette.textPrimary
                selectionColor: grid.palette.accent
                selectedTextColor: grid.palette.surface
                font.family: grid.palette.fontFamily
                font.pixelSize: 15
                horizontalAlignment: TextInput.AlignHCenter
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

            // «Buscar» con lupa mientras está vacío (Qt oculta el texto de ayuda
            // centrado al tener el foco).
            Row {
                anchors.centerIn: parent
                spacing: 7
                visible: search.text.length === 0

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
            anchors.topMargin: 48
            visible: grid.apps.length === 0
            text: qsTr("Sin aplicaciones encontradas")
            color: grid.palette.textSecondary
            font.family: grid.palette.fontFamily
            font.pixelSize: 15
        }

        GridView {
            id: view
            // Solo filas enteras entre la búsqueda y el Dock.
            readonly property real room: grid.height - (field.y + field.height + 40) - 120
            anchors.top: field.bottom
            anchors.topMargin: 40
            anchors.horizontalCenter: parent.horizontalCenter
            width: grid.columns * grid.cellWidth
            height: Math.max(1, Math.floor(room / grid.cellHeight)) * grid.cellHeight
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
                    radius: grid.palette.cardRadius
                    color: grid.palette.stroke
                    opacity: cell.index === grid.selectedIndex || hover.hovered ? 0.55 : 0
                    Behavior on opacity { NumberAnimation { duration: 120 } }
                }

                Image {
                    id: icon
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: 18
                    width: 72
                    height: 72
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
                    width: parent.width - 20
                    horizontalAlignment: Text.AlignHCenter
                    text: cell.modelData.name
                    elide: Text.ElideRight
                    maximumLineCount: 2
                    wrapMode: Text.Wrap
                    color: grid.palette.textPrimary
                    font.family: grid.palette.fontFamily
                    font.pixelSize: 13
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
