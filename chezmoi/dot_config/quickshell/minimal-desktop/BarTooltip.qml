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

    // Aparece tras una breve pausa sobre el elemento (showDelay, en ms; 0 es al
    // instante, como el nombre de las apps del Dock en macOS) y se va en cuanto
    // el puntero sale.
    property int showDelay: 350
    // Gracia antes de ocultarse (ms): si el puntero pasa de un elemento al
    // siguiente dentro de ese tiempo, el globo no se oculta ni se vuelve a crear,
    // solo cambia de texto y de sitio (crear y destruir la ventana en cada hueco
    // entre iconos costaba CPU al mover el ratón por el Dock).
    property int hideDelay: 0
    onWantedChanged: {
        if (!wanted) {
            delay.stop()
            if (hideDelay > 0 && shown)
                grace.restart()
            else
                shown = false
        } else {
            grace.stop()
            if (shown) {
                // ya visible: se queda y se actualiza
            } else if (showDelay <= 0) {
                shown = true
            } else {
                delay.restart()
            }
        }
    }
    property bool shown: false
    Timer {
        id: delay
        interval: tip.showDelay
        onTriggered: tip.shown = tip.wanted
    }
    Timer {
        id: grace
        interval: tip.hideDelay
        onTriggered: tip.shown = false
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
