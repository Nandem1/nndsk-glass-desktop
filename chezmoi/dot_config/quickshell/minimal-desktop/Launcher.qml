import QtQuick
import QtQuick.Controls
import Quickshell
import Quickshell.Io
import Quickshell.Wayland

PanelWindow {
    id: launcher

    required property Theme palette
    readonly property int resultLimit: 7
    readonly property var results: findApplications(search.text)
    // Resultado de una cuenta («128*3»): va primero, en la fila -1.
    readonly property string answer: calculator.evaluate(search.text)
    property Calculator calculator: Calculator {}
    property int selectedIndex: 0
    // Para anclar al Dock con clic derecho o arrastrando un resultado.
    property DockModel dock: null
    property string notice: ""

    function toggle(requestedScreen) {
        if (visible) {
            closeLauncher()
            return
        }
        const destination = requestedScreen ?? FocusedScreen.find()
        if (!destination)
            return
        screen = destination
        search.clear()
        selectedIndex = 0
        notice = ""
        visible = true
        search.forceActiveFocus()
    }

    function closeLauncher() {
        visible = false
    }

    function findApplications(text) {
        return text.trim() ? matching(text).slice(0, resultLimit) : []
    }

    // Todas las apps que coinciden, primero las que empiezan por lo escrito.
    // También la usa la lista de aplicaciones (AppGrid).
    function matching(text) {
        const query = text.trim().toLocaleLowerCase()
        const words = query.split(/\s+/)
        const matches = DesktopEntries.applications.values.filter(entry => {
            const description = [entry.name, entry.genericName, ...entry.keywords].join(" ").toLocaleLowerCase()
            return words.every(word => description.includes(word))
        })
        matches.sort((first, second) => {
            const firstPrefix = first.name.toLocaleLowerCase().startsWith(query)
            const secondPrefix = second.name.toLocaleLowerCase().startsWith(query)
            return Number(secondPrefix) - Number(firstPrefix) || first.name.localeCompare(second.name)
        })
        return matches
    }

    function moveSelection(delta) {
        const first = answer ? -1 : 0
        const count = results.length - first
        if (count > 0)
            selectedIndex = (selectedIndex - first + delta + count) % count + first
    }

    function activate() {
        if (selectedIndex === -1)
            copyAnswer()
        else
            launch(results[selectedIndex])
    }

    function copyAnswer() {
        if (!answer)
            return
        Quickshell.execDetached(["wl-copy", "--", answer])
        closeLauncher()
    }

    // Cada aplicación arranca en su propia unidad de systemd. Si no, nacería
    // dentro de minimal-desktop-quickshell.service y systemd la cerraría al
    // reiniciarse o fallar el shell (pasó con un juego el 29 de noviembre).
    readonly property bool uwsm: Quickshell.env("UWSM_FINALIZE_VARNAMES") !== null
                                 && Quickshell.env("UWSM_FINALIZE_VARNAMES") !== ""

    function launch(entry) {
        if (!entry)
            return
        closeLauncher()
        remember(entry.id)
        dock?.bounce.start(entry.id, dock.apps)
        if (uwsm)
            Quickshell.execDetached(["uwsm", "app", "--", entry.id + ".desktop"])
        else
            entry.execute()
    }

    // Apps abiertas hace poco (desde aquí o desde la vista de apps), la última
    // primero. Se guardan en ~/.local/state/nndsk/recent-apps.json.
    property var recent: []
    readonly property string recentFile: (Quickshell.env("XDG_STATE_HOME")
                                          || (Quickshell.env("HOME") + "/.local/state")) + "/nndsk/recent-apps.json"

    function remember(id) {
        recent = [id, ...recent.filter(candidate => candidate !== id)].slice(0, 14)
        // Crea la carpeta y escribe en un solo paso; el JSON va como argumento, no como código.
        Quickshell.execDetached(["sh", "-c", "mkdir -p \"$(dirname \"$1\")\" && printf '%s\\n' \"$2\" > \"$1.tmp\" && mv \"$1.tmp\" \"$1\"",
                                 "nndsk-recent", recentFile, JSON.stringify({ recent: recent })])
    }

    FileView {
        path: launcher.recentFile
        blockLoading: true
        printErrors: false
        onLoaded: {
            try {
                const data = JSON.parse(text())
                if (Array.isArray(data.recent))
                    launcher.recent = data.recent.filter(id => typeof id === "string")
            } catch (error) {
                // Archivo dañado: se empieza de cero.
            }
        }
    }

    visible: false
    color: "transparent"
    anchors.top: true
    margins.top: 132
    exclusionMode: ExclusionMode.Ignore
    implicitWidth: Math.max(1, Math.min(580, (screen?.width ?? 608) - 28))
    implicitHeight: content.implicitHeight + 28
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "minimal-desktop-launcher"
    WlrLayershell.keyboardFocus: visible ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

    GlassSurface {
        palette: launcher.palette
        radius: launcher.palette.launcherRadius
    }

    Column {
        id: content

        anchors {
            left: parent.left
            right: parent.right
            top: parent.top
            margins: 14
        }
        spacing: 4

        TextField {
            id: search

            width: parent.width
            height: 44
            background: null
            placeholderText: qsTr("Buscar aplicaciones")
            placeholderTextColor: launcher.palette.textPrimary
            color: launcher.palette.textPrimary
            selectionColor: launcher.palette.accent
            selectedTextColor: launcher.palette.surface
            font.family: launcher.palette.fontFamily
            font.pixelSize: 20
            selectByMouse: true
            onTextChanged: launcher.selectedIndex = launcher.calculator.evaluate(text) ? -1 : 0

            Keys.onEscapePressed: launcher.closeLauncher()
            Keys.onUpPressed: launcher.moveSelection(-1)
            Keys.onDownPressed: launcher.moveSelection(1)
            Keys.onReturnPressed: launcher.activate()
            Keys.onEnterPressed: launcher.activate()
        }

        Text {
            visible: launcher.notice.length > 0
            leftPadding: 10
            bottomPadding: 6
            text: launcher.notice
            color: launcher.palette.textSecondary
            font.family: launcher.palette.fontFamily
            font.pixelSize: 13
        }

        Text {
            visible: search.text.trim().length > 0 && launcher.results.length === 0 && !launcher.answer
            leftPadding: 10
            bottomPadding: 8
            text: qsTr("Sin aplicaciones encontradas")
            color: launcher.palette.textSecondary
            font.family: launcher.palette.fontFamily
            font.pixelSize: 14
        }

        // La cuenta: Intro o un clic copian el resultado.
        Rectangle {
            id: answerRow

            visible: launcher.answer.length > 0
            width: content.width
            height: 52
            radius: launcher.palette.rowRadius
            color: launcher.selectedIndex === -1 ? launcher.palette.stroke : "transparent"
            Accessible.name: launcher.answer
            Accessible.role: Accessible.ListItem

            Image {
                id: answerIcon
                anchors.left: parent.left
                anchors.leftMargin: 10
                anchors.verticalCenter: parent.verticalCenter
                width: 22
                height: 22
                sourceSize.width: width
                sourceSize.height: height
                fillMode: Image.PreserveAspectFit
                source: Quickshell.iconPath("org.gnome.Calculator", true)
                        || Quickshell.iconPath("accessories-calculator", "application-x-executable")
            }

            Text {
                anchors.left: answerIcon.right
                anchors.leftMargin: 10
                anchors.right: copyHint.left
                anchors.rightMargin: 10
                anchors.verticalCenter: parent.verticalCenter
                text: "= " + launcher.answer
                elide: Text.ElideRight
                color: launcher.palette.textPrimary
                font.family: launcher.palette.fontFamily
                font.pixelSize: 22
            }

            Text {
                id: copyHint
                anchors.right: parent.right
                anchors.rightMargin: 12
                anchors.verticalCenter: parent.verticalCenter
                text: qsTr("Intro para copiar")
                color: launcher.palette.textSecondary
                font.family: launcher.palette.fontFamily
                font.pixelSize: 12
            }

            HoverHandler {
                onHoveredChanged: {
                    if (hovered)
                        launcher.selectedIndex = -1
                }
            }

            TapHandler {
                onTapped: launcher.copyAnswer()
            }
        }

        Repeater {
            model: launcher.results

            delegate: Rectangle {
                id: result

                required property int index
                required property DesktopEntry modelData
                width: content.width
                height: 38
                radius: launcher.palette.rowRadius
                color: index === launcher.selectedIndex ? launcher.palette.stroke : "transparent"
                Accessible.name: modelData.name
                Accessible.role: Accessible.ListItem

                Image {
                    id: icon
                    anchors.left: parent.left
                    anchors.leftMargin: 10
                    anchors.verticalCenter: parent.verticalCenter
                    width: 22
                    height: 22
                    sourceSize.width: width
                    sourceSize.height: height
                    fillMode: Image.PreserveAspectFit
                    source: Quickshell.iconPath(result.modelData.icon, "application-x-executable")
                }

                Text {
                    anchors.left: icon.right
                    anchors.leftMargin: 10
                    anchors.right: parent.right
                    anchors.rightMargin: 10
                    anchors.verticalCenter: parent.verticalCenter
                    text: result.modelData.name
                    elide: Text.ElideRight
                    color: launcher.palette.textPrimary
                    font.family: launcher.palette.fontFamily
                    font.pixelSize: 14
                }

                HoverHandler {
                    onHoveredChanged: {
                        if (hovered)
                            launcher.selectedIndex = result.index
                    }
                }

                TapHandler {
                    onTapped: launcher.launch(result.modelData)
                }

                // Clic derecho: anclar al Dock.
                TapHandler {
                    acceptedButtons: Qt.RightButton
                    onTapped: {
                        if (!launcher.dock)
                            return
                        launcher.dock.pin(result.modelData.id)
                        launcher.notice = qsTr("%1 está en el Dock").arg(result.modelData.name)
                    }
                }

                // Arrastrar el resultado hasta el Dock también lo ancla.
                DragHandler {
                    id: dragHandler
                    target: null
                    enabled: launcher.dock !== null
                }
                Drag.active: dragHandler.active
                Drag.dragType: Drag.Automatic
                Drag.supportedActions: Qt.CopyAction
                Drag.mimeData: ({ "text/x-nndsk-desktop-id": result.modelData.id })
                Drag.imageSource: icon.source
            }
        }
    }
}
