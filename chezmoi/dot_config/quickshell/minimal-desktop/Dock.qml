import QtQuick
import QtQuick.Effects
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

    // Lupa. magnification 1 la desactiva.
    readonly property real magnification: Math.max(1, palette.dockMagnification)
    readonly property real falloff: 2.4 * (iconSize + spacing) // alcance del efecto
    // El puntero está sobre la cápsula o sobre la fila de iconos (que sobresale de ella).
    readonly property bool magnifying: pillHover.hovered || rowHover.hovered
    // Cuánto de lo que crece el icono más grande crece también la cápsula en alto
    // (0 = la repisa no cambia; 1 = crece igual que el icono). Como en macOS, la
    // cápsula crece a la mitad y el icono asoma por encima de ella.
    readonly property real shelfGrowth: 0.5
    // Alto máximo que alcanza el icono más grande y cuánto sube la cápsula: solo
    // dependen de si el puntero está dentro (hoverBlend), nunca de dónde está la
    // lupa, para que al pasar de un icono a otro nada suba ni baje.
    readonly property real growth: iconSize * (magnification - 1) * hoverBlend
    // Posición del puntero en el Dock en reposo, desde el borde izquierdo de la fila.
    property real cursorU: 0
    // Como en macOS, al entrar la cápsula se ensancha UNA vez hasta el ancho que
    // la lupa necesita en el peor caso y no vuelve a cambiar mientras el puntero
    // está dentro: hay espacio de sobra y no hay desplazamientos de layout. Los
    // iconos se reparten ese ancho (el espacio que sobra va a los huecos), así que
    // al mover el puntero solo cambia qué icono está grande, no el ancho.
    // hoverBlend (0 a 1) anima la entrada y la salida; lensU es cursorU suavizado.
    property real hoverBlend: magnifying ? 1 : 0
    Behavior on hoverBlend { NumberAnimation { duration: 140; easing.type: Easing.OutCubic } }
    property real lensU: cursorU
    Behavior on lensU { enabled: dock.magnifying; NumberAnimation { duration: 60 } }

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
    // Aumento de un icono a esta distancia del punto de la lupa (coseno suave).
    function bump(distance) {
        if (magnification <= 1)
            return 1
        const t = Math.min(1, Math.abs(distance) / falloff)
        return 1 + (magnification - 1) * 0.5 * (1 + Math.cos(Math.PI * t))
    }
    // Ancho extra máximo de la fila agrandada, con la lupa en cualquier punto.
    readonly property real maxExtra: {
        const count = apps.length
        if (magnification <= 1 || count < 2)
            return 0
        const first = restCenter(0)
        const last = restCenter(count - 1)
        let best = 0
        for (let u = first; u <= last; u += 4) {
            let extra = 0
            for (let i = 0; i < count; i++)
                extra += iconSize * (bump(restCenter(i) - u) - 1)
            best = Math.max(best, extra)
        }
        return best
    }
    readonly property real rowTarget: restRowWidth + hoverBlend * maxExtra
    // Suma de los tamaños de los iconos con la lupa de ahora.
    readonly property real sizeSum: {
        let sum = 0
        for (let i = 0; i < apps.length; i++)
            sum += iconSize * (1 + (bump(restCenter(i) - lensU) - 1) * hoverBlend)
        return sum
    }
    // Espacio extra por hueco para que la fila llene siempre rowTarget.
    readonly property real slackPerGap: {
        const count = apps.length
        if (count < 2)
            return 0
        const separators = restRowWidth - count * iconSize - (count - 1) * spacing
        return Math.max(2 - spacing, (rowTarget - sizeSum - (count - 1) * spacing - separators) / (count - 1))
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
    readonly property real menuOffset: restHeight + growth + gap + 6
    // Posición horizontal de un elemento del dock en la pantalla.
    function screenX(item) {
        return ((screen?.width ?? width) - width) / 2 + item.mapToItem(null, item.width / 2, 0).x
    }

    anchors.bottom: true
    margins.bottom: gap
    exclusionMode: ExclusionMode.Normal
    exclusiveZone: restHeight + gap
    // Tamaño máximo: la cápsula crece hacia arriba y a los lados dentro de él.
    implicitWidth: restRowWidth + 2 * sidePadding + maxExtra + 4
                   + (magnification - 1) * iconSize * (falloff / (iconSize + spacing) + 1)
    // Alto máximo: la repisa en reposo y, encima, lo que sobresale el icono más grande.
    implicitHeight: bottomPadding + iconSize * magnification + 8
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
        width: dock.rowTarget + 2 * dock.sidePadding
        // La repisa crece solo una parte de lo que crecen los iconos.
        height: dock.restHeight + dock.shelfGrowth * dock.growth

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
        spacing: dock.spacing + dock.slackPerGap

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
                    // Aumento: lo anima hoverBlend (entrada y salida) y lensU (movimiento).
                    readonly property real zoom: 1 + (dock.bump(dock.restCenter(slot.index) - dock.lensU) - 1) * dock.hoverBlend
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
                            if (hovered) {
                                dock.hoveredTile = tile
                                dock.tipTile = tile
                            }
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
        // El último icono señalado: durante la gracia entre dos iconos el globo
        // conserva su texto y su sitio en lugar de vaciarse.
        readonly property Item target: dock.tipTile
        screen: dock.screen
        palette: dock.palette
        atBottom: true
        edgeOffset: dock.menuOffset
        wanted: dock.hoveredTile !== null
        showDelay: 0   // el nombre aparece al instante, como en macOS
        hideDelay: 120 // pasar entre dos iconos no destruye la ventana del globo
        text: target?.Accessible.name ?? ""
        anchorX: target ? dock.screenX(target) : 0
    }
}
