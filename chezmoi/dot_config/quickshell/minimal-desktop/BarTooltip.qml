import QtQuick
import Quickshell
import Quickshell.Wayland

// Globo de ayuda para la barra: una capa de vidrio bajo el elemento señalado.
// El ToolTip de Qt se dibujaba dentro de la barra (30 px) y quedaba recortado.
// No toma el teclado ni recibe clics.
PanelWindow {
    id: tip

    required property Theme palette
    property string text: ""
    property real anchorX: 0
    property bool wanted: false

    // Aparece tras una breve pausa sobre el elemento y se va en cuanto el puntero sale.
    onWantedChanged: wanted ? delay.restart() : (delay.stop(), shown = false)
    property bool shown: false
    Timer {
        id: delay
        interval: 350
        onTriggered: tip.shown = tip.wanted
    }

    // Bajo la barra (por defecto) o sobre el Dock, a edgeOffset del borde inferior.
    property bool atBottom: false
    property int edgeOffset: 0

    visible: shown && text.length > 0
    color: "transparent"
    anchors.top: !atBottom
    anchors.bottom: atBottom
    anchors.left: true
    margins.top: palette.barHeight + 4
    margins.bottom: edgeOffset
    margins.left: Math.max(8, Math.min(anchorX - implicitWidth / 2, (screen?.width ?? 1920) - implicitWidth - 8))
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: label.implicitWidth + 24
    implicitHeight: label.implicitHeight + 16
    mask: Region {}
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-tooltip"
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.None

    Rectangle {
        anchors.fill: parent
        radius: 10
        color: tip.palette.floatingGlass
        border.width: 1
        border.color: tip.palette.glassEdge
    }

    Text {
        id: label
        anchors.centerIn: parent
        text: tip.text
        textFormat: Text.PlainText
        lineHeight: 1.15
        color: tip.palette.textPrimary
        font.family: tip.palette.fontFamily
        font.pixelSize: 12
        font.features: { "tnum": 1 }
    }
}
