import QtQuick

// Fondo de las superficies flotantes (paneles, menús, globos y el Dock): un
// rectángulo translúcido con borde fino. El desenfoque lo pone Hyprland detrás de
// la capa; aquí solo se define el aspecto, en un único sitio. `tint` cambia el
// color (por ejemplo, el Lanzador opaco).
Rectangle {
    required property Theme palette
    property color tint: palette.floatingGlass

    anchors.fill: parent
    color: tint
    border.width: 1
    border.color: palette.glassEdge
}
