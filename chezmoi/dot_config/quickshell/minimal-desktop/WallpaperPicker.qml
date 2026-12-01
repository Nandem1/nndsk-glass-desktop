import QtQuick
import Qt.labs.folderlistmodel
import Quickshell
import Quickshell.Hyprland
import Quickshell.Io
import Quickshell.Wayland

// Selector de fondos de ~/Pictures/Wallpapers (o $NND_SK_WALLPAPERS).
// Aplica el fondo en vivo con hyprpaper y lo guarda en hyprpaper.conf, que es
// del usuario: el perfil solo lo crea si falta.
PanelWindow {
    id: picker

    required property Theme palette
    readonly property string home: Quickshell.env("HOME") ?? ""
    readonly property string directory: Quickshell.env("NND_SK_WALLPAPERS")
                                        || (home + "/Pictures/Wallpapers")
    readonly property string configFile: (Quickshell.env("XDG_CONFIG_HOME") || (home + "/.config")) + "/hypr/hyprpaper.conf"
    readonly property int columns: 4
    readonly property int thumbWidth: 168
    readonly property int thumbHeight: 95
    property int selectedIndex: 0
    property string current: ""

    onSelectedIndexChanged: grid.positionViewAtIndex(selectedIndex, GridView.Contain)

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
        config.reload()
        config.waitForJob()
        const match = /^\s*path\s*=\s*(.+?)\s*$/m.exec(config.text())
        current = match ? match[1] : ""
        for (let index = 0; index < images.count; index++) {
            if (pathAt(index) === current)
                selectedIndex = index
        }
        visible = true
        grid.forceActiveFocus()
    }

    function close() {
        visible = false
    }

    function pathAt(index) {
        return index >= 0 && index < images.count ? images.get(index, "filePath") : ""
    }

    function move(delta) {
        if (images.count > 0)
            selectedIndex = Math.max(0, Math.min(images.count - 1, selectedIndex + delta))
    }

    // hyprctl separa los argumentos por comas: una ruta con comas no se puede pasar.
    function apply(path) {
        if (!path || path.includes(","))
            return
        Quickshell.execDetached(["hyprctl", "hyprpaper", "wallpaper", "," + path + ",cover"])
        config.setText("splash = false\n\n# Fondo elegido con el selector del perfil (Super+Shift+W).\n"
                       + "wallpaper {\n    monitor =\n    path = " + path + "\n    fit_mode = cover\n}\n")
        current = path
        close()
    }

    FolderListModel {
        id: images
        folder: "file://" + picker.directory
        nameFilters: ["*.jpg", "*.jpeg", "*.png", "*.webp"]
        caseSensitive: false
        showDirs: false
        sortField: FolderListModel.Name
    }

    FileView {
        id: config
        path: picker.configFile
        blockWrites: true
        blockLoading: true
        printErrors: false
    }

    visible: false
    color: "transparent"
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: columns * (thumbWidth + 10) + 30
    implicitHeight: content.implicitHeight + 28
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-wallpapers"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    HyprlandFocusGrab {
        windows: [picker]
        active: picker.visible
        onCleared: picker.close()
    }

    Rectangle {
        anchors.fill: parent
        radius: picker.palette.launcherRadius
        color: picker.palette.floatingGlass
        border.width: 1
        border.color: picker.palette.glassEdge
    }

    Column {
        id: content

        anchors {
            left: parent.left
            right: parent.right
            top: parent.top
            margins: 14
        }
        spacing: 10

        Item {
            width: parent.width
            height: 22

            Text {
                anchors.left: parent.left
                anchors.leftMargin: 6
                anchors.verticalCenter: parent.verticalCenter
                text: qsTr("Fondos")
                color: picker.palette.textPrimary
                font.family: picker.palette.fontFamily
                font.pixelSize: 16
            }

            Text {
                anchors.right: parent.right
                anchors.rightMargin: 6
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width * 0.6
                horizontalAlignment: Text.AlignRight
                elide: Text.ElideLeft
                text: picker.directory.replace(picker.home, "~")
                color: picker.palette.textSecondary
                font.family: picker.palette.fontFamily
                font.pixelSize: 11
            }
        }

        Text {
            visible: images.status === FolderListModel.Ready && images.count === 0
            leftPadding: 6
            bottomPadding: 6
            text: qsTr("Añade imágenes JPG, PNG o WebP a %1").arg(picker.directory.replace(picker.home, "~"))
            color: picker.palette.textSecondary
            font.family: picker.palette.fontFamily
            font.pixelSize: 14
        }

        GridView {
            id: grid

            visible: images.count > 0
            width: parent.width
            height: Math.min(3, Math.ceil(images.count / picker.columns)) * cellHeight
            cellWidth: picker.thumbWidth + 10
            cellHeight: picker.thumbHeight + 10
            clip: true
            focus: true
            model: images
            currentIndex: picker.selectedIndex
            highlightFollowsCurrentItem: false
            boundsBehavior: Flickable.StopAtBounds

            Keys.onEscapePressed: picker.close()
            Keys.onLeftPressed: picker.move(-1)
            Keys.onRightPressed: picker.move(1)
            Keys.onUpPressed: picker.move(-picker.columns)
            Keys.onDownPressed: picker.move(picker.columns)
            Keys.onReturnPressed: picker.apply(picker.pathAt(picker.selectedIndex))
            Keys.onEnterPressed: picker.apply(picker.pathAt(picker.selectedIndex))

            delegate: Item {
                id: cell

                required property int index
                required property string filePath
                required property string fileName
                readonly property bool selected: index === picker.selectedIndex
                readonly property bool isCurrent: filePath === picker.current

                width: grid.cellWidth
                height: grid.cellHeight
                Accessible.role: Accessible.ListItem
                Accessible.name: fileName

                Rectangle {
                    id: frame
                    anchors.centerIn: parent
                    width: picker.thumbWidth
                    height: picker.thumbHeight
                    radius: 10
                    color: picker.palette.surface
                    clip: true

                    Image {
                        anchors.fill: parent
                        source: "file://" + cell.filePath
                        sourceSize.width: picker.thumbWidth * 2
                        sourceSize.height: picker.thumbHeight * 2
                        fillMode: Image.PreserveAspectCrop
                        asynchronous: true
                        cache: false
                        opacity: cell.filePath.includes(",") ? 0.35 : 1
                    }
                }

                Rectangle {
                    anchors.fill: frame
                    anchors.margins: -3
                    radius: 13
                    color: "transparent"
                    border.width: cell.selected ? 2 : cell.isCurrent ? 1 : 0
                    border.color: cell.selected ? picker.palette.accent : picker.palette.strongGlassEdge
                }

                HoverHandler {
                    onHoveredChanged: {
                        if (hovered)
                            picker.selectedIndex = cell.index
                    }
                }

                TapHandler { onTapped: picker.apply(cell.filePath) }
            }
        }
    }
}
