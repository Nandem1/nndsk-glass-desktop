import QtQuick
import QtQuick.Effects
import Quickshell
import Quickshell.Wayland

// Dock al estilo de macOS: cápsula de vidrio centrada abajo que reserva su
// espacio, así las ventanas no quedan debajo. Apps ancladas, un separador y
// las abiertas sin anclar, con un punto bajo las que tienen ventanas.
// Se puede soltar en él una app arrastrada desde Spotlight para anclarla.
//
// Lupa, como en macOS: al pasar el puntero, el icono de debajo crece hasta
// `magnification` veces y sus vecinos menos, según la distancia. La cápsula de
// vidrio (la repisa) no cambia de altura: los iconos sobresalen por encima, y
// solo se ensancha un poco porque los iconos se separan al crecer.
// La ventana es del tamaño máximo (transparente y sin recibir clics fuera de la
// cápsula y los iconos) y reserva solo el espacio del Dock en reposo, así las
// ventanas no se mueven al pasar el puntero.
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

    // Lupa. magnification 1 la desactiva.
    readonly property real magnification: Math.max(1, palette.dockMagnification)
    readonly property real falloff: 2.4 * (iconSize + spacing) // alcance del efecto
    // El puntero está sobre la cápsula o sobre la fila de iconos (que sobresale de ella).
    readonly property bool magnifying: pillHover.hovered || rowHover.hovered
    // Posición del puntero en el Dock en reposo, desde el borde izquierdo de la fila.
    property real cursorU: 0

    readonly property var apps: model.apps
    // Es el primer icono sin anclar (donde va el separador). La lista puede
    // cambiar mientras los iconos aún usan el índice anterior: se comprueba.
    function firstUnpinned(index) {
        const app = apps[index]
        const previous = apps[index - 1]
        return index > 0 && !!app && !!previous && !app.pinned && previous.pinned
    }
    // Centro de un icono en el Dock en reposo, desde el borde izquierdo de la fila.
    function restCenter(index) {
        let x = iconSize / 2
        for (let i = 1; i <= index; i++) {
            x += iconSize + spacing
            if (firstUnpinned(i))
                x += 1 + spacing
        }
        return x
    }
    readonly property real restRowWidth: {
        let width = apps.length * iconSize + Math.max(0, apps.length - 1) * spacing
        for (let i = 1; i < apps.length; i++)
            if (firstUnpinned(i))
                width += 1 + spacing
        return width
    }
    readonly property real restHeight: iconSize + topPadding + bottomPadding
    // Aumento de un icono a esta distancia del puntero (coseno suave).
    function zoomAt(distance) {
        if (!magnifying || magnification <= 1)
            return 1
        const t = Math.min(1, Math.abs(distance) / falloff)
        return 1 + (magnification - 1) * 0.5 * (1 + Math.cos(Math.PI * t))
    }
    // Sigue al puntero (x en la cápsula): busca el icono más cercano y pasa su
    // posición dentro de él a coordenadas del Dock en reposo, así la lupa no
    // depende de lo agrandados que estén los iconos (sin realimentación).
    function trackCursor(rowX) {
        let best = -1
        let bestDistance = Infinity
        for (let i = 0; i < slots.count; i++) {
            const slot = slots.itemAt(i)
            if (!slot)
                continue
            const distance = Math.abs(rowX - (slot.x + slot.tileItem.x + slot.tileItem.width / 2))
            if (distance < bestDistance) {
                best = i
                bestDistance = distance
            }
        }
        if (best < 0)
            return
        const tile = slots.itemAt(best).tileItem
        const center = slots.itemAt(best).x + tile.x + tile.width / 2
        const fraction = Math.max(-0.6, Math.min(0.6, (rowX - center) / tile.width))
        cursorU = restCenter(best) + fraction * (iconSize + spacing)
    }
    // Distancia del borde de la pantalla a la parte alta del icono más grande.
    readonly property real menuOffset: Math.max(pill.height, row.height + bottomPadding) + gap + 6
    // Posición horizontal de un elemento del dock en la pantalla.
    function screenX(item) {
        return ((screen?.width ?? width) - width) / 2 + item.mapToItem(null, item.width / 2, 0).x
    }

    anchors.bottom: true
    margins.bottom: gap
    exclusionMode: ExclusionMode.Normal
    exclusiveZone: restHeight + gap
    // Tamaño máximo: la cápsula crece hacia arriba y a los lados dentro de él.
    implicitWidth: restRowWidth + 2 * sidePadding
                   + (magnification - 1) * iconSize * (falloff / (iconSize + spacing) + 1)
    // Alto máximo: la repisa en reposo y, encima, lo que sobresale el icono más grande.
    implicitHeight: bottomPadding + iconSize * magnification + 8
    // Solo la cápsula y los iconos reciben el puntero; el resto de la ventana,
    // que es transparente, deja pasar los clics.
    mask: Region {
        item: pill
        regions: [Region { item: row }]
    }
    color: "transparent"
    WlrLayershell.layer: WlrLayer.Top
    WlrLayershell.namespace: "minimal-desktop-dock"
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.None

    // La cápsula de vidrio (la repisa): pegada abajo y centrada, solo se ensancha.
    Item {
        id: pill
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.bottom: parent.bottom
        width: row.implicitWidth + 2 * dock.sidePadding
        height: dock.restHeight   // la repisa no cambia de altura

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

    // El puntero sobre la cápsula (sus márgenes) y sobre la fila de iconos, que
    // incluye la parte que sobresale de la cápsula y los huecos entre iconos.
    HoverHandler {
        id: pillHover
        onPointChanged: dock.trackCursor(pill.mapToItem(row, point.position.x, 0).x)
    }

    Row {
        id: row
        x: dock.sidePadding
        // Los iconos se apoyan abajo y crecen hacia arriba, sobre la repisa.
        anchors.bottom: parent.bottom
        anchors.bottomMargin: dock.bottomPadding
        spacing: dock.spacing

        HoverHandler {
            id: rowHover
            onPointChanged: dock.trackCursor(point.position.x)
        }

        Repeater {
            id: slots
            model: dock.model.apps

            delegate: Row {
                id: slot
                required property int index
                required property var modelData
                readonly property bool firstUnpinned: dock.firstUnpinned(index)
                property alias tileItem: tile
                // Los iconos se alinean por abajo mientras crecen.
                y: row.height - height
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
                    readonly property real radius: Math.round(width * 0.24)
                    // Aumento por la lupa, con animación corta.
                    property real zoom: dock.zoomAt(dock.restCenter(slot.index) - dock.cursorU)
                    Behavior on zoom { NumberAnimation { duration: 90; easing.type: Easing.OutQuad } }
                    width: dock.iconSize * zoom
                    height: width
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
                        readonly property real side: tile.squareArt ? tile.width * (dock.plates ? 1 : 0.9)
                                                    : tile.width * (dock.plates ? 0.74 : 1)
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
                        radius: tile.radius * art.side / tile.width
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
    }

    // Nombre de la app al pasar el puntero, sobre el Dock.
    BarTooltip {
        id: tooltip
        readonly property Item target: dock.hoveredTile
        screen: dock.screen
        palette: dock.palette
        atBottom: true
        showDelay: 0   // el nombre aparece al instante, como en macOS
        edgeOffset: dock.menuOffset
        wanted: target !== null
        text: target?.Accessible.name ?? ""
        anchorX: target ? dock.screenX(target) : 0
    }
}
