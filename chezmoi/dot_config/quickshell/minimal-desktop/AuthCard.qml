import QtQuick
import QtQuick.Effects

// Tarjeta de vidrio con avatar, nombre y contraseña. La comparten la pantalla
// de bloqueo y el login, para que se vean igual, como en macOS.
Item {
    id: card

    required property Theme palette
    property string displayName: ""
    property string avatar: ""          // ruta a ~/.face o vacío
    property bool busy: false
    property string message: ""
    property bool messageIsError: false
    property string hint: qsTr("Contraseña")

    signal submitted(string password)

    function clear() {
        field.text = ""
    }

    function focusField() {
        field.forceActiveFocus()
    }

    // Sacudida breve al rechazar la contraseña.
    function reject() {
        field.text = ""
        shake.restart()
    }

    implicitWidth: 300
    implicitHeight: column.implicitHeight

    Column {
        id: column
        width: parent.width
        spacing: 14

        // Avatar: la foto de ~/.face o la inicial sobre vidrio.
        Item {
            anchors.horizontalCenter: parent.horizontalCenter
            width: 96
            height: 96

            Rectangle {
                id: avatarBase
                anchors.fill: parent
                radius: width / 2
                color: card.palette.controlGlass
                border.width: 1
                border.color: card.palette.strongGlassEdge

                Text {
                    visible: photo.status !== Image.Ready
                    anchors.centerIn: parent
                    text: card.displayName.slice(0, 1).toUpperCase()
                    color: card.palette.textPrimary
                    font.family: card.palette.fontFamily
                    font.pixelSize: 40
                }
            }
            Image {
                id: photo
                anchors.fill: parent
                source: card.avatar ? "file://" + card.avatar : ""
                sourceSize.width: 192
                sourceSize.height: 192
                fillMode: Image.PreserveAspectCrop
                visible: false
            }
            Rectangle {
                id: circleMask
                anchors.fill: parent
                radius: width / 2
                visible: false
                layer.enabled: true
            }
            MultiEffect {
                visible: photo.status === Image.Ready
                anchors.fill: photo
                source: photo
                maskEnabled: true
                maskSource: circleMask
                maskThresholdMin: 0.5
                maskSpreadAtMin: 1.0
            }
        }

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            text: card.displayName
            color: card.palette.textPrimary
            font.family: card.palette.fontFamily
            font.pixelSize: 20
            style: Text.Raised
            styleColor: card.palette.glassInnerEdge
        }

        // Campo de contraseña en una cápsula de vidrio.
        Rectangle {
            id: capsule
            anchors.horizontalCenter: parent.horizontalCenter
            width: 240
            height: 38
            radius: height / 2
            color: card.palette.controlGlass
            border.width: 1
            border.color: field.activeFocus ? card.palette.strongGlassEdge : card.palette.glassEdge

            TextInput {
                id: field
                anchors.fill: parent
                anchors.leftMargin: 18
                anchors.rightMargin: 40
                verticalAlignment: TextInput.AlignVCenter
                echoMode: TextInput.Password
                passwordCharacter: "•"
                color: card.palette.textPrimary
                selectionColor: card.palette.accent
                font.family: card.palette.fontFamily
                font.pixelSize: 15
                enabled: !card.busy
                focus: true
                Accessible.role: Accessible.EditableText
                Accessible.name: card.hint
                Accessible.passwordEdit: true
                onAccepted: if (text.length > 0) card.submitted(text)

                Text {
                    visible: field.text.length === 0
                    anchors.verticalCenter: parent.verticalCenter
                    text: card.hint
                    color: card.palette.textSecondary
                    font: field.font
                }
            }

            // Flecha para enviar o indicador de espera.
            Text {
                anchors.right: parent.right
                anchors.rightMargin: 14
                anchors.verticalCenter: parent.verticalCenter
                text: card.busy ? "…" : "→"
                color: field.text.length > 0 ? card.palette.textPrimary : card.palette.textSecondary
                font.family: card.palette.fontFamily
                font.pixelSize: 16
                TapHandler { onTapped: if (field.text.length > 0) card.submitted(field.text) }
            }

            SequentialAnimation {
                id: shake
                property real base: 0
                NumberAnimation { target: capsule; property: "anchors.horizontalCenterOffset"; to: -10; duration: 50 }
                NumberAnimation { target: capsule; property: "anchors.horizontalCenterOffset"; to: 10; duration: 70 }
                NumberAnimation { target: capsule; property: "anchors.horizontalCenterOffset"; to: -6; duration: 60 }
                NumberAnimation { target: capsule; property: "anchors.horizontalCenterOffset"; to: 0; duration: 50 }
            }
        }

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            height: 18
            text: card.message
            color: card.messageIsError ? card.palette.accentRose : card.palette.textSecondary
            font.family: card.palette.fontFamily
            font.pixelSize: 13
            style: Text.Raised
            styleColor: card.palette.glassInnerEdge
        }
    }
}
