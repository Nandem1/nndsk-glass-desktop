import QtQuick
import QtQuick.Effects
import Quickshell

// Fondo de la pantalla de bloqueo y del login: el fondo de pantalla
// desenfocado y algo oscurecido, con la hora grande y la fecha arriba.
Item {
    id: backdrop

    required property Theme palette
    property string wallpaper: ""

    Rectangle {
        anchors.fill: parent
        color: backdrop.palette.surface
    }

    Image {
        id: picture
        anchors.fill: parent
        source: backdrop.wallpaper ? "file://" + backdrop.wallpaper : ""
        fillMode: Image.PreserveAspectCrop
        asynchronous: true
        // Se decodifica a menor tamaño: se va a desenfocar de todos modos.
        sourceSize.width: Math.max(1, Math.round(width / 2))
        sourceSize.height: Math.max(1, Math.round(height / 2))
        visible: false
    }

    MultiEffect {
        anchors.fill: picture
        source: picture
        visible: picture.status === Image.Ready
        blurEnabled: true
        blur: 1.0
        blurMax: 64
        brightness: -0.1
        saturation: -0.1
        autoPaddingEnabled: false
    }

    SystemClock {
        id: clock
        precision: SystemClock.Minutes
    }

    Column {
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.top: parent.top
        anchors.topMargin: Math.round(parent.height * 0.11)
        spacing: 2

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            text: Qt.locale("es_ES").toString(clock.date, "dddd, d 'de' MMMM")
            color: backdrop.palette.textPrimary
            opacity: 0.9
            font.family: backdrop.palette.fontFamily
            font.pixelSize: 20
            style: Text.Raised
            styleColor: backdrop.palette.glassInnerEdge
        }
        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            text: Qt.formatTime(clock.date, "HH:mm")
            color: backdrop.palette.textPrimary
            font.family: backdrop.palette.fontFamily
            // Se adapta a pantallas bajas o con escala grande.
            font.pixelSize: Math.round(Math.min(96, backdrop.height * 0.1))
            font.weight: Font.DemiBold
            style: Text.Raised
            styleColor: backdrop.palette.glassInnerEdge
        }
    }
}
