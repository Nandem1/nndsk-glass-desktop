import QtQuick
import Quickshell
import Quickshell.Services.Mpris
import Quickshell.Widgets

// Lo que suena ahora (MPRIS), arriba del centro de control: carátula, título,
// artista, progreso y botones. Elige el reproductor que suena; si ninguno, el
// último con pista. Sin reproductores no ocupa sitio. El progreso solo se
// actualiza mientras el panel se ve y algo suena.
Item {
    id: card

    required property Theme palette
    property bool shown: false
    signal raised()

    readonly property var players: Mpris.players.values.filter(player => player.trackTitle)
    readonly property MprisPlayer player: players.find(player => player.isPlaying)
                                          ?? players[players.length - 1] ?? null

    function clock(seconds) {
        const total = Math.max(0, Math.floor(seconds))
        const minutes = Math.floor(total / 60)
        return minutes + ":" + String(total % 60).padStart(2, "0")
    }

    visible: player !== null
    width: parent.width
    height: visible ? art.height + (progress.visible ? 26 : 0) + 36 : 0

    Timer {
        running: card.shown && (card.player?.isPlaying ?? false)
        interval: 1000
        repeat: true
        triggeredOnStart: true
        onTriggered: card.player.positionChanged()
    }

    ClippingRectangle {
        id: art
        anchors.left: parent.left
        anchors.top: parent.top
        width: 56
        height: 56
        radius: card.palette.rowRadius
        color: card.palette.stroke

        Image {
            anchors.fill: parent
            source: card.player?.trackArtUrl ?? ""
            sourceSize.width: 112
            sourceSize.height: 112
            fillMode: Image.PreserveAspectCrop
            asynchronous: true
        }
        // Sin carátula: el icono del reproductor.
        Image {
            anchors.centerIn: parent
            width: 28
            height: 28
            visible: !card.player?.trackArtUrl
            sourceSize.width: width
            sourceSize.height: height
            source: {
                if (!visible)
                    return ""
                const entry = DesktopEntries.byId(card.player?.desktopEntry ?? "")
                return Quickshell.iconPath(entry?.icon || "audio-x-generic", "audio-x-generic")
            }
        }
    }

    Column {
        anchors.left: art.right
        anchors.leftMargin: 12
        anchors.right: parent.right
        anchors.verticalCenter: art.verticalCenter
        spacing: 2

        Text {
            width: parent.width
            text: card.player?.trackTitle ?? ""
            elide: Text.ElideRight
            color: card.palette.textPrimary
            font.family: card.palette.fontFamily
            font.pixelSize: 14
            font.weight: Font.DemiBold
        }
        Text {
            width: parent.width
            text: card.player?.trackArtist || card.player?.identity || ""
            elide: Text.ElideRight
            color: card.palette.textSecondary
            font.family: card.palette.fontFamily
            font.pixelSize: 12
        }
    }

    // Clic en la carátula o el título: traer el reproductor.
    TapHandler {
        target: null
        enabled: card.player?.canRaise ?? false
        onTapped: (point) => {
            if (point.position.y <= art.height) {
                card.player.raise()
                card.raised()
            }
        }
    }

    // Progreso; con canSeek, un clic salta a ese punto.
    Item {
        id: progress
        readonly property real length: card.player?.length ?? 0
        visible: (card.player?.lengthSupported ?? false) && length > 0
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.top: art.bottom
        anchors.topMargin: 12
        height: 14

        Text {
            id: elapsed
            anchors.left: parent.left
            anchors.verticalCenter: parent.verticalCenter
            text: card.clock(card.player?.position ?? 0)
            color: card.palette.textSecondary
            font.family: card.palette.fontFamily
            font.pixelSize: 11
            font.features: { "tnum": 1 }
        }
        Text {
            id: remaining
            anchors.right: parent.right
            anchors.verticalCenter: parent.verticalCenter
            text: "-" + card.clock(progress.length - (card.player?.position ?? 0))
            color: card.palette.textSecondary
            font.family: card.palette.fontFamily
            font.pixelSize: 11
            font.features: { "tnum": 1 }
        }
        Rectangle {
            id: track
            anchors.left: elapsed.right
            anchors.leftMargin: 8
            anchors.right: remaining.left
            anchors.rightMargin: 8
            anchors.verticalCenter: parent.verticalCenter
            height: 4
            radius: 2
            color: card.palette.stroke

            Rectangle {
                width: parent.width * Math.min(1, (card.player?.position ?? 0) / Math.max(1, progress.length))
                height: parent.height
                radius: 2
                color: card.palette.textPrimary
                opacity: 0.9
            }
            TapHandler {
                enabled: card.player?.canSeek ?? false
                margin: 6
                onTapped: (point) => card.player.position = point.position.x / track.width * progress.length
            }
        }
    }

    // Botones: anterior, reproducir o pausar, siguiente.
    component MediaButton: Item {
        id: button
        required property string kind
        property bool enabled: true
        width: 32
        height: 24
        opacity: enabled ? 1 : 0.35
        Accessible.role: Accessible.Button
        signal clicked()

        Canvas {
            anchors.centerIn: parent
            width: 18
            height: 18
            readonly property color ink: hover.hovered && button.enabled ? card.palette.textPrimary : Qt.alpha(card.palette.textPrimary, 0.85)
            readonly property string kind: button.kind
            onInkChanged: requestPaint()
            onKindChanged: requestPaint()
            onPaint: {
                const ctx = getContext("2d")
                ctx.clearRect(0, 0, width, height)
                ctx.fillStyle = ink
                ctx.beginPath()
                const triangle = (x, toRight) => {
                    ctx.moveTo(x, 4)
                    ctx.lineTo(toRight ? x + 7 : x - 7, 9)
                    ctx.lineTo(x, 14)
                    ctx.closePath()
                }
                if (kind === "pause") {
                    ctx.rect(4.5, 3.5, 3, 11)
                    ctx.rect(10.5, 3.5, 3, 11)
                } else if (kind === "play") {
                    ctx.moveTo(5, 3); ctx.lineTo(15, 9); ctx.lineTo(5, 15); ctx.closePath()
                } else if (kind === "next") {
                    triangle(2, true); triangle(9, true)
                } else {
                    triangle(16, false); triangle(9, false)
                }
                ctx.fill()
            }
        }
        HoverHandler { id: hover }
        TapHandler { enabled: button.enabled; onTapped: button.clicked() }
    }

    Row {
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.bottom: parent.bottom
        spacing: 18

        MediaButton {
            kind: "previous"
            enabled: card.player?.canGoPrevious ?? false
            Accessible.name: qsTr("Anterior")
            onClicked: card.player.previous()
        }
        MediaButton {
            kind: card.player?.isPlaying ? "pause" : "play"
            enabled: card.player?.canTogglePlaying ?? false
            Accessible.name: card.player?.isPlaying ? qsTr("Pausar") : qsTr("Reproducir")
            onClicked: card.player.togglePlaying()
        }
        MediaButton {
            kind: "next"
            enabled: card.player?.canGoNext ?? false
            Accessible.name: qsTr("Siguiente")
            onClicked: card.player.next()
        }
    }
}
