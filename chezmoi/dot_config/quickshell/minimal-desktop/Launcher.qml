import QtQuick
import QtQuick.Controls
import Quickshell
import Quickshell.Hyprland
import Quickshell.Wayland

PanelWindow {
    id: launcher

    required property Theme palette
    readonly property bool opaque: Quickshell.env("NND_SK_OPAQUE_LAUNCHER") === "1"
    readonly property int resultLimit: 7
    readonly property var results: findApplications(search.text)
    property int selectedIndex: 0
    // Para anclar al Dock con clic derecho o arrastrando un resultado.
    property DockModel dock: null
    property string notice: ""

    function toggle(requestedScreen) {
        if (visible) {
            closeLauncher()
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
        notice = ""
        visible = true
        search.forceActiveFocus()
    }

    function closeLauncher() {
        visible = false
    }

    function findApplications(text) {
        const query = text.trim().toLocaleLowerCase()
        if (!query)
            return []

        const words = query.split(/\s+/)
        const matches = DesktopEntries.applications.values.filter(entry => {
            const description = [entry.name, entry.genericName, ...entry.keywords].join(" ").toLocaleLowerCase()
            return words.every(word => description.includes(word))
        })
        matches.sort((first, second) => {
            const firstPrefix = first.name.toLocaleLowerCase().startsWith(query)
            const secondPrefix = second.name.toLocaleLowerCase().startsWith(query)
            return Number(secondPrefix) - Number(firstPrefix) || first.name.localeCompare(second.name)
        })
        return matches.slice(0, resultLimit)
    }

    function moveSelection(delta) {
        if (results.length > 0)
            selectedIndex = (selectedIndex + delta + results.length) % results.length
    }

    // Cada aplicación arranca en su propia unidad de systemd. Si no, nacería
    // dentro de minimal-desktop-quickshell.service y systemd la cerraría al
    // reiniciarse o fallar el shell (pasó con un juego el 29 de noviembre).
    readonly property bool uwsm: Quickshell.env("UWSM_FINALIZE_VARNAMES") !== null
                                 && Quickshell.env("UWSM_FINALIZE_VARNAMES") !== ""

    function launch(entry) {
        if (!entry)
            return
        closeLauncher()
        if (uwsm)
            Quickshell.execDetached(["uwsm", "app", "--", entry.id + ".desktop"])
        else
            entry.execute()
    }

    visible: false
    color: "transparent"
    anchors.top: true
    margins.top: 132
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: Math.max(1, Math.min(580, (screen?.width ?? 608) - 28))
    implicitHeight: content.implicitHeight + 28
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-launcher"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    Rectangle {
        anchors.fill: parent
        radius: launcher.palette.launcherRadius
        color: launcher.opaque ? launcher.palette.surface : launcher.palette.floatingGlass
        border.width: 1
        border.color: launcher.palette.glassEdge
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
            placeholderText: qsTr("Buscar aplicaciones")
            placeholderTextColor: launcher.palette.textPrimary
            color: launcher.palette.textPrimary
            selectionColor: launcher.palette.accent
            selectedTextColor: launcher.palette.surface
            font.family: launcher.palette.fontFamily
            font.pixelSize: 20
            selectByMouse: true
            onTextChanged: launcher.selectedIndex = 0

            Keys.onEscapePressed: launcher.closeLauncher()
            Keys.onUpPressed: launcher.moveSelection(-1)
            Keys.onDownPressed: launcher.moveSelection(1)
            Keys.onReturnPressed: launcher.launch(launcher.results[launcher.selectedIndex])
            Keys.onEnterPressed: launcher.launch(launcher.results[launcher.selectedIndex])
        }

        Text {
            visible: launcher.notice.length > 0
            leftPadding: 10
            bottomPadding: 6
            text: launcher.notice
            color: launcher.palette.textSecondary
            font.family: launcher.palette.fontFamily
            font.pixelSize: 13
        }

        Text {
            visible: search.text.trim().length > 0 && launcher.results.length === 0
            leftPadding: 10
            bottomPadding: 8
            text: qsTr("Sin aplicaciones encontradas")
            color: launcher.palette.textSecondary
            font.family: launcher.palette.fontFamily
            font.pixelSize: 14
        }

        Repeater {
            model: launcher.results

            delegate: Rectangle {
                id: result

                required property int index
                required property DesktopEntry modelData
                width: content.width
                height: 38
                radius: 8
                color: index === launcher.selectedIndex ? launcher.palette.stroke : "transparent"
                Accessible.name: modelData.name
                Accessible.role: Accessible.ListItem

                Image {
                    id: icon
                    anchors.left: parent.left
                    anchors.leftMargin: 10
                    anchors.verticalCenter: parent.verticalCenter
                    width: 22
                    height: 22
                    sourceSize.width: width
                    sourceSize.height: height
                    fillMode: Image.PreserveAspectFit
                    source: Quickshell.iconPath(result.modelData.icon, "application-x-executable")
                }

                Text {
                    anchors.left: icon.right
                    anchors.leftMargin: 10
                    anchors.right: parent.right
                    anchors.rightMargin: 10
                    anchors.verticalCenter: parent.verticalCenter
                    text: result.modelData.name
                    elide: Text.ElideRight
                    color: launcher.palette.textPrimary
                    font.family: launcher.palette.fontFamily
                    font.pixelSize: 14
                }

                HoverHandler {
                    onHoveredChanged: {
                        if (hovered)
                            launcher.selectedIndex = result.index
                    }
                }

                TapHandler {
                    onTapped: launcher.launch(result.modelData)
                }

                // Clic derecho: anclar al Dock.
                TapHandler {
                    acceptedButtons: Qt.RightButton
                    onTapped: {
                        if (!launcher.dock)
                            return
                        launcher.dock.pin(result.modelData.id)
                        launcher.notice = qsTr("%1 está en el Dock").arg(result.modelData.name)
                    }
                }

                // Arrastrar el resultado hasta el Dock también lo ancla.
                DragHandler {
                    id: dragHandler
                    target: null
                    enabled: launcher.dock !== null
                }
                Drag.active: dragHandler.active
                Drag.dragType: Drag.Automatic
                Drag.supportedActions: Qt.CopyAction
                Drag.mimeData: ({ "text/x-nndsk-desktop-id": result.modelData.id })
                Drag.imageSource: icon.source
            }
        }
    }
}
