import QtQuick
import Quickshell
import Quickshell.Services.SystemTray

Row {
    id: tray
    // El menú lo dibuja TrayMenu.qml; x es el centro del icono en la barra.
    signal menuRequested(var menu, real x)

    function requestMenu(button) {
        tray.menuRequested(button.modelData.menu, button.mapToItem(null, button.width / 2, 0).x)
    }

    visible: width > 0
    spacing: 4

    Repeater {
        model: SystemTray.items

        delegate: Item {
            id: button
            required property SystemTrayItem modelData
            // Viene de la bandeja de X11 (nndsk tray): Wine y apps antiguas.
            readonly property bool fromX11: modelData.id.startsWith("nndsk-xembed-")

            visible: modelData.status !== Status.Passive
            width: 24
            height: 24
            Accessible.name: modelData.tooltipTitle || modelData.title
            Accessible.role: Accessible.Button

            Image {
                anchors.centerIn: parent
                width: 16
                height: 16
                sourceSize.width: width
                sourceSize.height: height
                fillMode: Image.PreserveAspectFit
                source: button.modelData.icon
            }

            TapHandler {
                acceptedButtons: Qt.LeftButton
                onTapped: {
                    if (button.modelData.onlyMenu && button.modelData.hasMenu)
                        tray.requestMenu(button)
                    else
                        button.modelData.activate()
                }
            }

            TapHandler {
                acceptedButtons: Qt.RightButton
                onTapped: {
                    if (button.modelData.hasMenu)
                        tray.requestMenu(button)
                    else if (button.fromX11)
                        // Iconos de X11 (Wine): la app abre su propio menú
                        // (nndsk tray lo recibe como clic derecho).
                        button.modelData.secondaryActivate()
                }
            }

            TapHandler {
                acceptedButtons: Qt.MiddleButton
                onTapped: button.modelData.secondaryActivate()
            }
        }
    }
}
