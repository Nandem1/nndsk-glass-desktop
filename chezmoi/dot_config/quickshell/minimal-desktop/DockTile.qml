import QtQuick
import QtQuick.Effects

// Un icono del Dock: la imagen (con esquinas redondeadas si es cuadrada), el
// punto de app abierta y el ratón. No sabe nada de la lupa: el Dock le dice su
// tamaño con `zoom` y reacciona a sus señales.
Item {
    id: tile

    required property var app          // { key, name, icon, entry, windows, active, ... }
    required property Theme palette
    required property int iconSize
    required property bool plates
    property real zoom: 1
    property real lift: 0              // píxeles que sube al rebotar

    signal pointerChanged(bool inside)
    signal activated()                 // clic izquierdo
    signal launched()                  // clic central
    signal menuRequested()             // clic derecho

    // Los iconos cuadrados (juegos de Steam, apps sin .desktop) se recortan con
    // esquinas redondeadas para no verse descuadrados.
    readonly property bool squareArt: /^steam_app_/.test(app.key) || !app.entry
    readonly property real radius: Math.round(width * 0.24)
    // Apps sin icono en el tema (juegos de Wine, programas sin .desktop): se dibuja
    // la inicial sobre una placa, con un tono estable por app, en vez de un icono
    // genérico que no dice nada.
    readonly property bool hasIcon: app.icon !== ""
    readonly property string initial: (app.name || app.key || "?").trim().charAt(0).toUpperCase()
    readonly property real hue: {
        let hash = 0
        for (const letter of String(app.key))
            hash = (hash * 31 + letter.charCodeAt(0)) % 360
        return hash / 360
    }

    width: iconSize * zoom
    height: width
    scale: press.pressed ? 0.92 : 1
    Behavior on scale { NumberAnimation { duration: 90 } }
    Accessible.role: Accessible.Button
    Accessible.name: app.name

    // Lo que se ve del icono. Solo esto salta: la zona del ratón y el punto se
    // quedan en su sitio, así el puntero no sale y entra con cada rebote.
    Item {
        id: face
        width: tile.width
        height: tile.height
        y: -tile.lift

        // Variante "plates": todos los iconos sobre la misma placa, como en macOS.
        Rectangle {
            visible: tile.plates && !tile.squareArt
            anchors.fill: parent
            radius: tile.radius
            color: Qt.alpha(tile.palette.textPrimary, 0.10)
            border.width: 1
            border.color: tile.palette.glassEdge
        }

        Image {
            id: art
            anchors.centerIn: parent
            readonly property real side: tile.squareArt ? tile.width * (tile.plates ? 1 : 0.9)
                                        : tile.width * (tile.plates ? 0.74 : 1)
            width: side
            height: side
            sourceSize.width: tile.iconSize * 2
            sourceSize.height: tile.iconSize * 2
            fillMode: Image.PreserveAspectFit
            source: tile.app.icon
            asynchronous: true
            visible: !tile.squareArt && tile.hasIcon
        }

        // Icono de letra para las apps sin icono.
        Rectangle {
            visible: !tile.hasIcon
            anchors.centerIn: parent
            width: tile.width * 0.9
            height: width
            radius: tile.radius
            color: Qt.hsla(tile.hue, 0.30, 0.30, 1)
            border.width: 1
            border.color: Qt.hsla(tile.hue, 0.30, 0.50, 0.55)
            Text {
                anchors.centerIn: parent
                text: tile.initial
                color: Qt.hsla(tile.hue, 0.25, 0.92, 1)
                font.family: tile.palette.fontFamily
                font.weight: Font.DemiBold
                font.pixelSize: Math.round(parent.width * 0.52)
            }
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
            visible: tile.squareArt && tile.hasIcon
            anchors.fill: art
            source: art
            maskEnabled: true
            maskSource: roundMask
            maskThresholdMin: 0.5
            maskSpreadAtMin: 1.0
        }
    }

    // Punto de app abierta, bajo el icono; más claro si es la activa.
    Rectangle {
        visible: tile.app.windows.length > 0
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.top: parent.bottom
        anchors.topMargin: 3
        width: 4
        height: 4
        radius: 2
        color: tile.palette.textPrimary
        opacity: tile.app.active ? 1 : 0.55
    }

    HoverHandler {
        onHoveredChanged: tile.pointerChanged(hovered)
    }
    TapHandler {
        id: press
        acceptedButtons: Qt.LeftButton
        onTapped: tile.activated()
    }
    TapHandler {
        acceptedButtons: Qt.MiddleButton
        onTapped: tile.launched()
    }
    TapHandler {
        acceptedButtons: Qt.RightButton
        onTapped: tile.menuRequested()
    }
}
