import QtQuick
import Quickshell
import Quickshell.Wayland
import Quickshell.Widgets

// Miniatura de la última captura, abajo a la derecha, como en macOS. Un clic la
// abre, arrastrarla la suelta como archivo en otra app y se va sola a los pocos
// segundos, salvo con el ratón encima. La pide nndsk-screenshot por IPC.
PanelWindow {
    id: preview

    required property Theme palette
    property string path: ""
    readonly property string url: path ? encodeURI("file://" + path) : ""
    readonly property int longSide: 220

    function show(file) {
        const destination = FocusedScreen.find()
        if (!destination)
            return
        if (visible && screen !== destination)
            visible = false
        screen = destination
        path = file
        visible = true
        card.x = width
        slideIn.restart()
        dismiss.restart()
    }

    function hide() {
        dismiss.stop()
        slideOut.restart()
    }

    function open() {
        if (Quickshell.env("UWSM_FINALIZE_VARNAMES"))
            Quickshell.execDetached(["uwsm", "app", "--", "xdg-open", path])
        else
            Quickshell.execDetached(["xdg-open", path])
        hide()
    }

    visible: false
    color: "transparent"
    anchors { bottom: true; right: true }
    margins { bottom: palette.inset + 16; right: palette.inset + 16 }
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: card.width + 24
    implicitHeight: card.height + 24
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-screenshot"
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.None

    Timer {
        id: dismiss
        interval: 6000
        onTriggered: {
            if (hover.hovered || drag.active)
                restart()
            else
                preview.hide()
        }
    }

    NumberAnimation {
        id: slideIn
        target: card
        property: "x"
        to: 12
        duration: 260
        easing.type: Easing.OutCubic
    }
    SequentialAnimation {
        id: slideOut
        NumberAnimation { target: card; property: "x"; to: preview.width; duration: 200; easing.type: Easing.InCubic }
        ScriptAction { script: preview.visible = false }
    }

    Item {
        id: card

        readonly property real ratio: shot.implicitHeight > 0 ? shot.implicitWidth / shot.implicitHeight : 16 / 9
        y: 12
        width: Math.round(ratio >= 1 ? preview.longSide : preview.longSide * ratio) + 12
        height: Math.round(ratio >= 1 ? preview.longSide / ratio : preview.longSide) + 12
        Accessible.role: Accessible.Button
        Accessible.name: qsTr("Abrir la captura")

        GlassSurface {
            palette: preview.palette
            radius: preview.palette.menuRadius
        }

        ClippingRectangle {
            anchors.fill: parent
            anchors.margins: 6
            radius: preview.palette.rowRadius
            color: "transparent"

            Image {
                id: shot
                anchors.fill: parent
                source: preview.url
                sourceSize.width: preview.longSide * 2
                fillMode: Image.PreserveAspectFit
                asynchronous: true
                cache: false
            }
        }

        CloseButton {
            palette: preview.palette
            anchors.left: parent.left
            anchors.top: parent.top
            anchors.margins: -6
            visible: hover.hovered
            onClicked: preview.hide()
        }

        HoverHandler { id: hover }
        TapHandler { onTapped: preview.open() }

        DragHandler {
            id: drag
            target: null
        }
        Drag.active: drag.active
        Drag.dragType: Drag.Automatic
        Drag.supportedActions: Qt.CopyAction
        Drag.mimeData: ({ "text/uri-list": preview.url + "\r\n" })
        Drag.imageSource: shot.source
        Drag.onDragFinished: preview.hide()
    }
}
