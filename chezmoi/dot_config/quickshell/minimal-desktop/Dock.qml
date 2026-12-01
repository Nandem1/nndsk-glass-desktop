import QtQuick
import QtQuick.Effects
import Quickshell
import Quickshell.Wayland

// Dock al estilo de macOS: cápsula de vidrio centrada abajo que reserva su
// espacio, así las ventanas no quedan debajo. Apps ancladas, un separador y
// las abiertas sin anclar, con un punto bajo las que tienen ventanas.
// Se puede soltar en él una app arrastrada desde Spotlight para anclarla.
PanelWindow {
    id: dock

    required property Theme palette
    required property DockModel model
    signal menuRequested(var app, real x)

    readonly property int iconSize: palette.dockIconSize
    readonly property bool plates: palette.dockStyle === "plates"
    readonly property int gap: 6           // distancia al borde de la pantalla
    readonly property int sidePadding: 10
    readonly property int topPadding: 8
    readonly property int bottomPadding: 10 // incluye el punto de app abierta
    readonly property int spacing: 10
    property Item hoveredTile: null
    // Posición horizontal de un elemento del dock en la pantalla.
    function screenX(item) {
        return ((screen?.width ?? width) - width) / 2 + item.mapToItem(null, item.width / 2, 0).x
    }

    anchors.bottom: true
    margins.bottom: gap
    exclusionMode: ExclusionMode.Normal
    exclusiveZone: implicitHeight + gap
    implicitWidth: row.implicitWidth + 2 * sidePadding
    implicitHeight: iconSize + topPadding + bottomPadding
    color: "transparent"
    WlrLayershell.layer: WlrLayer.Top
    WlrLayershell.namespace: "minimal-desktop-dock"
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.None

    Rectangle {
        anchors.fill: parent
        radius: 20
        color: dock.palette.floatingGlass
        border.width: 1
        border.color: dock.palette.glassEdge
        // Resalta el Dock mientras se arrastra una app sobre él.
        Rectangle {
            anchors.fill: parent
            radius: parent.radius
            color: "transparent"
            border.width: drop.containsDrag ? 2 : 0
            border.color: dock.palette.accent
        }
    }

    DropArea {
        id: drop
        anchors.fill: parent
        keys: ["text/x-nndsk-desktop-id"]
        onDropped: event => {
            dock.model.pin(event.getDataAsString("text/x-nndsk-desktop-id"))
            event.acceptProposedAction()
        }
    }

    Row {
        id: row
        x: dock.sidePadding
        anchors.top: parent.top
        anchors.topMargin: dock.topPadding
        spacing: dock.spacing

        Repeater {
            model: dock.model.apps

            delegate: Row {
                id: slot
                required property int index
                required property var modelData
                readonly property bool firstUnpinned: !modelData.pinned && index > 0
                                                       && dock.model.apps[index - 1].pinned
                spacing: dock.spacing

                // Separador entre las ancladas y las abiertas sin anclar.
                Rectangle {
                    visible: slot.firstUnpinned
                    width: 1
                    height: dock.iconSize - 8
                    anchors.verticalCenter: parent.verticalCenter
                    color: dock.palette.strongGlassEdge
                }

                Item {
                    id: tile
                    // Los iconos cuadrados (juegos de Steam, apps sin .desktop) se
                    // recortan con esquinas redondeadas para no verse descuadrados.
                    readonly property bool squareArt: /^steam_app_/.test(slot.modelData.key) || !slot.modelData.entry
                    readonly property real radius: Math.round(dock.iconSize * 0.24)
                    width: dock.iconSize
                    height: dock.iconSize
                    scale: press.pressed ? 0.92 : 1
                    Behavior on scale { NumberAnimation { duration: 90 } }
                    Accessible.role: Accessible.Button
                    Accessible.name: slot.modelData.name

                    // Variante "plates": todos los iconos sobre la misma placa, como en macOS.
                    Rectangle {
                        visible: dock.plates && !tile.squareArt
                        anchors.fill: parent
                        radius: tile.radius
                        color: Qt.alpha(dock.palette.textPrimary, 0.10)
                        border.width: 1
                        border.color: dock.palette.glassEdge
                    }

                    Image {
                        id: art
                        anchors.centerIn: parent
                        readonly property real side: tile.squareArt ? dock.iconSize * (dock.plates ? 1 : 0.9)
                                                    : dock.iconSize * (dock.plates ? 0.74 : 1)
                        width: side
                        height: side
                        sourceSize.width: dock.iconSize * 2
                        sourceSize.height: dock.iconSize * 2
                        fillMode: Image.PreserveAspectFit
                        source: slot.modelData.icon
                        asynchronous: true
                        visible: !tile.squareArt
                    }

                    // Recorte redondeado para los iconos cuadrados.
                    Rectangle {
                        id: roundMask
                        anchors.fill: art
                        radius: tile.radius * art.side / dock.iconSize
                        visible: false
                        layer.enabled: true
                    }
                    MultiEffect {
                        visible: tile.squareArt
                        anchors.fill: art
                        source: art
                        maskEnabled: true
                        maskSource: roundMask
                        maskThresholdMin: 0.5
                        maskSpreadAtMin: 1.0
                    }

                    // Punto de app abierta, bajo el icono; más claro si es la activa.
                    Rectangle {
                        visible: slot.modelData.windows.length > 0
                        anchors.horizontalCenter: parent.horizontalCenter
                        anchors.top: parent.bottom
                        anchors.topMargin: 3
                        width: 4
                        height: 4
                        radius: 2
                        color: dock.palette.textPrimary
                        opacity: slot.modelData.active ? 1 : 0.55
                    }

                    HoverHandler {
                        id: hover
                        onHoveredChanged: {
                            if (hovered)
                                dock.hoveredTile = tile
                            else if (dock.hoveredTile === tile)
                                dock.hoveredTile = null
                        }
                    }
                    TapHandler {
                        id: press
                        acceptedButtons: Qt.LeftButton
                        onTapped: dock.model.activate(slot.modelData)
                    }
                    TapHandler {
                        acceptedButtons: Qt.MiddleButton
                        onTapped: dock.model.launch(slot.modelData)
                    }
                    TapHandler {
                        acceptedButtons: Qt.RightButton
                        onTapped: dock.menuRequested(slot.modelData, dock.screenX(tile))
                    }
                }
            }
        }
    }

    // Nombre de la app al pasar el puntero, sobre el Dock.
    BarTooltip {
        id: tooltip
        readonly property Item target: dock.hoveredTile
        screen: dock.screen
        palette: dock.palette
        atBottom: true
        edgeOffset: dock.implicitHeight + dock.gap + 6
        wanted: target !== null
        text: target?.Accessible.name ?? ""
        anchorX: target ? dock.screenX(target) : 0
    }
}
