import QtQuick
import QtQuick.Controls
import Quickshell
import Quickshell.Wayland

// Todas las aplicaciones (Super+G), como la vista de apps de macOS: una cápsula
// de vidrio para buscar y, debajo, un panel de vidrio con las categorías en
// píldoras, las abiertas hace poco y todas en orden alfabético. Escribir filtra
// con la búsqueda de Spotlight; una píldora, por categoría; flechas e Intro
// eligen; Esc o un clic fuera cierran; clic derecho ancla al Dock.
PanelWindow {
    id: grid

    required property Theme palette
    required property Launcher launcher
    property DockModel dock: null
    property string category: ""
    property int selectedIndex: 0
    readonly property int columns: 7
    readonly property int cellWidth: 100
    readonly property int cellHeight: 104
    readonly property bool browsing: search.text.trim() === "" && category === ""
    readonly property var apps: launcher.matching(search.text).filter(entry => inCategory(entry, category))
    // Las abiertas hace poco que siguen instaladas: una fila, solo sin filtro.
    readonly property var recent: launcher.recent
        .map(id => DesktopEntries.applications.values.find(entry => entry.id === id))
        .filter(Boolean).slice(0, columns)

    // Categorías de freedesktop.org, agrupadas como en macOS. Solo salen las que
    // tienen alguna app.
    readonly property var groups: [
        { name: qsTr("Productividad"), match: ["Office"] },
        { name: qsTr("Internet"), match: ["Network", "WebBrowser", "Email", "Chat", "InstantMessaging"] },
        { name: qsTr("Multimedia"), match: ["AudioVideo", "Audio", "Video"] },
        { name: qsTr("Gráficos"), match: ["Graphics"] },
        { name: qsTr("Juegos"), match: ["Game"] },
        { name: qsTr("Desarrollo"), match: ["Development"] },
        { name: qsTr("Utilidades"), match: ["Utility"] },
        { name: qsTr("Sistema"), match: ["System", "Settings"] },
        { name: qsTr("Educación"), match: ["Education", "Science"] }
    ]
    readonly property var shownGroups: groups.filter(group =>
        DesktopEntries.applications.values.some(entry => inCategory(entry, group.name)))

    function inCategory(entry, name) {
        if (!name)
            return true
        const group = groups.find(candidate => candidate.name === name)
        return (entry.categories ?? []).some(value => group?.match.includes(value))
    }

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
        category = ""
        selectedIndex = 0
        grid.toTop()
        chips.positionViewAtBeginning()
        visible = true
        search.forceActiveFocus()
        appear.restart()
    }

    function close() {
        visible = false
    }

    // Arriba del todo, cabecera incluida (positionViewAtBeginning la salta). Tras
    // maquetar: la cabecera cambia de alto al mostrarse o al filtrar.
    function toTop() {
        Qt.callLater(() => view.contentY = view.originY)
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
    implicitWidth: panel.width
    implicitHeight: panel.y + panel.height
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-apps"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    OutsideClose { panel: grid }

    // Celda de una app: icono y nombre.
    component AppCell: Item {
        id: cell
        required property DesktopEntry modelData
        property bool selected: false
        width: grid.cellWidth
        height: grid.cellHeight
        Accessible.name: modelData.name
        Accessible.role: Accessible.Button

        Rectangle {
            anchors.fill: parent
            anchors.margins: 4
            radius: grid.palette.menuRadius
            color: grid.palette.glassEdge
            opacity: cell.selected || hover.hovered ? 1 : 0
            Behavior on opacity { NumberAnimation { duration: 120 } }
        }
        Image {
            id: icon
            anchors.horizontalCenter: parent.horizontalCenter
            y: 12
            width: 54
            height: 54
            sourceSize.width: width * 2
            sourceSize.height: height * 2
            fillMode: Image.PreserveAspectFit
            asynchronous: true
            source: Quickshell.iconPath(cell.modelData.icon, "application-x-executable")
        }
        Text {
            anchors.top: icon.bottom
            anchors.topMargin: 8
            anchors.horizontalCenter: parent.horizontalCenter
            width: parent.width - 8
            horizontalAlignment: Text.AlignHCenter
            text: cell.modelData.name
            elide: Text.ElideRight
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

    Item {
        id: content
        anchors.fill: parent

        ParallelAnimation {
            id: appear
            NumberAnimation { target: content; property: "opacity"; from: 0; to: 1; duration: 180; easing.type: Easing.OutCubic }
            NumberAnimation { target: content; property: "scale"; from: 0.97; to: 1; duration: 240; easing.type: Easing.OutCubic }
        }

        // Cápsula de búsqueda.
        Item {
            id: capsule
            anchors.horizontalCenter: parent.horizontalCenter
            width: Math.round(panel.width * 0.62)
            height: 60

            GlassSurface {
                palette: grid.palette
                radius: height / 2
            }

            // Cuadrícula de apps, el icono de esta vista.
            Canvas {
                id: glyph
                x: 24
                anchors.verticalCenter: parent.verticalCenter
                width: 22
                height: 22
                onPaint: {
                    const ctx = getContext("2d")
                    ctx.clearRect(0, 0, width, height)
                    ctx.strokeStyle = grid.palette.textSecondary
                    ctx.lineWidth = 1.6
                    for (const [x, y] of [[1, 1], [12, 1], [1, 12], [12, 12]]) {
                        ctx.beginPath()
                        ctx.roundedRect(x, y, 9, 9, 2.5, 2.5)
                        ctx.stroke()
                    }
                }
            }

            TextField {
                id: search
                anchors.left: glyph.right
                anchors.leftMargin: 14
                anchors.right: parent.right
                anchors.rightMargin: 24
                anchors.verticalCenter: parent.verticalCenter
                leftPadding: 0
                background: null
                color: grid.palette.textPrimary
                selectionColor: grid.palette.accent
                selectedTextColor: grid.palette.surface
                font.family: grid.palette.fontFamily
                font.pixelSize: 22
                onTextChanged: {
                    grid.selectedIndex = 0
                    grid.toTop()
                }

                Keys.onEscapePressed: grid.close()
                Keys.onLeftPressed: grid.moveSelection(-1)
                Keys.onRightPressed: grid.moveSelection(1)
                Keys.onUpPressed: grid.moveSelection(-grid.columns)
                Keys.onDownPressed: grid.moveSelection(grid.columns)
                Keys.onReturnPressed: grid.launch(grid.apps[grid.selectedIndex])
                Keys.onEnterPressed: grid.launch(grid.apps[grid.selectedIndex])

                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    visible: search.text.length === 0
                    text: qsTr("Apps")
                    color: grid.palette.textSecondary
                    font: search.font
                }
            }
        }

        // Panel con las apps.
        Item {
            id: panel
            y: capsule.height + 14
            width: grid.columns * grid.cellWidth + 48
            height: view.y + view.height + 12

            GlassSurface {
                palette: grid.palette
                radius: grid.palette.cardRadius + 8
            }

            ListView {
                id: chips
                x: 20
                y: 16
                width: panel.width - 40
                height: 34
                orientation: ListView.Horizontal
                spacing: 8
                clip: true
                boundsBehavior: Flickable.StopAtBounds
                model: grid.shownGroups

                delegate: Rectangle {
                    id: chip
                    required property var modelData
                    readonly property bool active: grid.category === modelData.name
                    width: chipLabel.implicitWidth + 28
                    height: chips.height
                    radius: height / 2
                    color: active || chipHover.hovered ? grid.palette.strongGlassEdge : grid.palette.glassEdge
                    Accessible.role: Accessible.Button
                    Accessible.name: modelData.name

                    Text {
                        id: chipLabel
                        anchors.centerIn: parent
                        text: chip.modelData.name
                        color: grid.palette.textPrimary
                        opacity: chip.active ? 1 : 0.85
                        font.family: grid.palette.fontFamily
                        font.pixelSize: 14
                    }
                    HoverHandler { id: chipHover }
                    TapHandler {
                        onTapped: {
                            grid.category = chip.active ? "" : chip.modelData.name
                            grid.selectedIndex = 0
                            grid.toTop()
                        }
                    }
                }
            }

            Text {
                anchors.horizontalCenter: parent.horizontalCenter
                y: view.y + 40
                visible: grid.apps.length === 0
                text: qsTr("Sin aplicaciones encontradas")
                color: grid.palette.textSecondary
                font.family: grid.palette.fontFamily
                font.pixelSize: 15
            }

            GridView {
                id: view
                x: 24
                y: chips.y + chips.height + 12
                width: grid.columns * grid.cellWidth
                // Cuatro filas y media: la mitad avisa de que hay más.
                height: grid.cellHeight * 4.5
                cellWidth: grid.cellWidth
                cellHeight: grid.cellHeight
                clip: true
                boundsBehavior: Flickable.StopAtBounds
                ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                model: grid.apps

                // Sin filtro: arriba, las abiertas hace poco y una línea.
                header: Column {
                    width: view.width
                    visible: grid.browsing && grid.recent.length > 0
                    height: visible ? implicitHeight : 0

                    Row {
                        Repeater {
                            model: grid.recent
                            delegate: AppCell {}
                        }
                    }
                    Rectangle {
                        x: 8
                        width: parent.width - 16
                        height: 1
                        color: grid.palette.glassEdge
                    }
                    Item { width: 1; height: 6 }
                }

                delegate: AppCell {
                    required property int index
                    selected: index === grid.selectedIndex
                }
            }
        }
    }
}
