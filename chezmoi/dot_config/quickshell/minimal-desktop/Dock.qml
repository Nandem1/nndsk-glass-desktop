import QtQuick
import Quickshell
import Quickshell.Wayland

// Dock al estilo de macOS: cápsula de vidrio centrada abajo que reserva su
// espacio, así las ventanas no quedan debajo. Apps ancladas, un separador y
// las abiertas sin anclar, con un punto bajo las que tienen ventanas.
// Se puede soltar en él una app arrastrada desde Spotlight para anclarla.
//
// Lupa: al pasar el puntero, el icono de debajo crece hasta `magnification`
// veces y sus vecinos menos, según la distancia; la cápsula se ajusta a ellos.
// La ventana es del tamaño máximo (transparente y sin recibir clics fuera de la
// cápsula) y reserva solo el espacio del Dock en reposo, así las ventanas no se
// mueven al pasar el puntero.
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
    property Item tipTile: null     // el último icono señalado (para el globo)

    readonly property var apps: model.apps
    // Lupa: toda la matemática está en DockLens (sin interfaz, probada sola).
    // magnification 1 la desactiva.
    readonly property real magnification: Math.max(1, palette.dockMagnification)
    DockLens {
        id: lens
        apps: dock.apps
        iconSize: dock.iconSize
        spacing: dock.spacing
        magnification: dock.magnification
        // El puntero está sobre la cápsula o sobre la fila de iconos (que sobresale de ella).
        hovering: pillHover.hovered || rowHover.hovered
    }
    // Cuánto de lo que crece el icono más grande crece también la cápsula en alto
    // (0 = la repisa no cambia; 1 = crece igual que el icono). Como en macOS, la
    // cápsula crece a la mitad y el icono asoma por encima de ella.
    readonly property real shelfGrowth: 0.5
    readonly property real restHeight: iconSize + topPadding + bottomPadding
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
        lens.cursorU = lens.cursorFor(best, fraction)
    }
    // Distancia del borde de la pantalla a la parte alta del icono más grande.
    readonly property real menuOffset: restHeight + lens.growth + gap + 6
    // Posición horizontal de un elemento del dock en la pantalla.
    function screenX(item) {
        return ((screen?.width ?? width) - width) / 2 + item.mapToItem(null, item.width / 2, 0).x
    }

    anchors.bottom: true
    margins.bottom: gap
    exclusionMode: ExclusionMode.Normal
    exclusiveZone: restHeight + gap
    // Tamaño máximo: la cápsula crece hacia arriba y a los lados dentro de él.
    implicitWidth: lens.restRowWidth + 2 * sidePadding + lens.maxExtra + 4
    // Alto máximo: la repisa en reposo y, encima, lo que sobresale el icono más grande
    // y lo que salta un icono al abrir su app.
    implicitHeight: bottomPadding + iconSize * magnification + 8 + model.bounce.height
    // Solo la cápsula recibe el puntero; el resto de la ventana es transparente.
    // Reciben el puntero la cápsula y los iconos (que sobresalen de ella); el
    // resto de la ventana, transparente, deja pasar los clics.
    mask: Region {
        item: pill
        regions: [Region { item: row }]
    }
    color: "transparent"
    WlrLayershell.layer: WlrLayer.Top
    WlrLayershell.namespace: "minimal-desktop-dock"
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.None

    // La cápsula de vidrio: pegada abajo y centrada, crece con los iconos.
    Item {
        id: pill
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.bottom: parent.bottom
        width: lens.rowTarget + 2 * dock.sidePadding
        // La repisa crece solo una parte de lo que crecen los iconos.
        height: dock.restHeight + dock.shelfGrowth * lens.growth

    GlassSurface {
        palette: dock.palette
        radius: dock.palette.cardRadius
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

    // Los manejadores van en la cápsula y en la fila (ancestros de los iconos) para
    // cubrir también la parte de los iconos que sobresale de la cápsula.
    HoverHandler {
        id: pillHover
        onPointChanged: dock.trackCursor(pill.mapToItem(row, point.position.x, 0).x)
    }

    Row {
        id: row
        x: dock.sidePadding
        // Los iconos se apoyan abajo y crecen hacia arriba.
        anchors.bottom: parent.bottom
        anchors.bottomMargin: dock.bottomPadding
        spacing: dock.spacing + lens.slackPerGap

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
                readonly property bool firstUnpinned: lens.firstUnpinned(index)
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

                DockTile {
                    id: tile
                    app: slot.modelData
                    palette: dock.palette
                    iconSize: dock.iconSize
                    plates: dock.plates
                    zoom: lens.zoomOf(slot.index)
                    lift: dock.model.bounce.liftOf(slot.modelData.key)
                    onPointerChanged: inside => {
                        if (inside) {
                            dock.hoveredTile = tile
                            dock.tipTile = tile
                        } else if (dock.hoveredTile === tile) {
                            dock.hoveredTile = null
                        }
                    }
                    onActivated: dock.model.activate(slot.modelData)
                    onLaunched: dock.model.launch(slot.modelData)
                    onMenuRequested: dock.menuRequested(slot.modelData, dock.screenX(tile))
                }
            }
        }
    }
    }

    // Nombre de la app al pasar el puntero, sobre el Dock.
    BarTooltip {
        id: tooltip
        // El último icono señalado: durante la gracia entre dos iconos el globo
        // conserva su texto y su sitio en lugar de vaciarse.
        readonly property Item target: dock.tipTile
        screen: dock.screen
        palette: dock.palette
        atBottom: true
        edgeOffset: dock.menuOffset
        // Se oculta mientras el icono rebota: saltaría por encima del nombre.
        wanted: dock.hoveredTile !== null && !dock.model.bounce.bouncing(dock.hoveredTile.app?.key)
        showDelay: 0   // el nombre aparece al instante, como en macOS
        hideDelay: 120 // pasar entre dos iconos no destruye la ventana del globo
        text: target?.Accessible.name ?? ""
        anchorX: target ? dock.screenX(target) : 0
    }
}
