import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Services.Greetd
import Quickshell.Wayland

// Pantalla de login del perfil (greetd), con el mismo diseño que el bloqueo.
// La ejecuta el usuario del sistema "greeter" dentro de un Hyprland mínimo
// (system/nndsk-greeter/hyprland.lua), desde una copia en /var/lib/nndsk-greeter.
// NND_SK_GREETER_USER: usuario que inicia sesión.
// NND_SK_GREETER_WALLPAPER y NND_SK_GREETER_AVATAR: copias legibles por greeter.
ShellRoot {
    id: root

    readonly property string user: Quickshell.env("NND_SK_GREETER_USER") || "user"
    readonly property string wallpaper: Quickshell.env("NND_SK_GREETER_WALLPAPER") || ""
    readonly property string sessionsDir: Quickshell.env("NND_SK_GREETER_SESSIONS") || "/usr/share/wayland-sessions"
    property string displayName: user
    property string message: ""
    property bool messageIsError: false
    property string pending: ""
    property bool busy: false
    property var sessions: []          // [{ name, exec, file }]
    property int sessionIndex: 0
    property string confirm: ""        // "reboot" o "poweroff" a la espera de confirmar

    signal rejected()

    Theme { id: theme }

    readonly property var session: sessions[sessionIndex] ?? { name: "Hyprland", exec: "Hyprland" }
    // El monitor principal es el de más a la izquierda.
    readonly property var primaryScreen: Quickshell.screens.slice().sort((a, b) => a.x - b.x || a.y - b.y)[0] ?? null

    function submit(password) {
        if (busy)
            return
        busy = true
        message = ""
        pending = password
        Greetd.createSession(user)
    }

    // Tras un rechazo, Quickshell ya cancela la sesión de greetd: cancelarla otra
    // vez le llega como una respuesta inesperada y desincroniza el siguiente intento.
    function fail(text, cancel) {
        busy = false
        pending = ""
        message = text
        messageIsError = true
        rejected()
        if (cancel)
            Greetd.cancelSession()
    }

    // Exec de un .desktop, sin los códigos de campo (%f, %U…).
    function commandOf(exec) {
        return exec.split(/\s+/).filter(part => part && !/^%[a-zA-Z]$/.test(part))
    }

    Connections {
        target: Greetd

        function onAuthMessage(message, error, responseRequired, echoResponse) {
            if (responseRequired) {
                Greetd.respond(root.pending)
                root.pending = ""
            } else if (error) {
                root.message = message
                root.messageIsError = true
            }
        }
        function onAuthFailure(message) {
            root.fail(qsTr("Contraseña incorrecta"), false)
        }
        function onError(error) {
            root.fail(qsTr("No se pudo iniciar sesión"), true)
        }
        function onReadyToLaunch() {
            root.message = qsTr("Iniciando %1…").arg(root.session.name)
            root.messageIsError = false
            // quit = true: Quickshell termina al lanzar la sesión y el Hyprland
            // del login se cierra, como espera greetd.
            Greetd.launch(root.commandOf(root.session.exec), [], true)
        }
    }

    // Nombre completo (GECOS) y sesiones Wayland instaladas.
    Process {
        running: true
        command: ["getent", "passwd", root.user]
        stdout: StdioCollector {
            onStreamFinished: {
                const gecos = (text.split(":")[4] ?? "").split(",")[0].trim()
                if (gecos)
                    root.displayName = gecos
            }
        }
    }
    Process {
        running: true
        command: ["sh", "-c", "for f in \"$1\"/*.desktop; do [ -f \"$f\" ] || continue; "
            + "printf '%s\\t%s\\t%s\\n' \"$(basename \"$f\")\" \"$(sed -n 's/^Name=//p' \"$f\" | head -1)\" "
            + "\"$(sed -n 's/^Exec=//p' \"$f\" | head -1)\"; done", "nndsk-greeter", root.sessionsDir]
        stdout: StdioCollector {
            onStreamFinished: {
                const found = text.trim().split("\n").filter(Boolean).map(line => {
                    const [file, name, exec] = line.split("\t")
                    return { file: file, name: name || file, exec: exec }
                }).filter(entry => entry.exec)
                // Primero la sesión gestionada por UWSM, la del perfil.
                found.sort((a, b) => (b.file === "hyprland-uwsm.desktop") - (a.file === "hyprland-uwsm.desktop"))
                root.sessions = found
            }
        }
    }

    Variants {
        model: Quickshell.screens

        PanelWindow {
            id: window
            required property ShellScreen modelData
            readonly property bool primary: modelData === root.primaryScreen

            screen: modelData
            anchors { top: true; bottom: true; left: true; right: true }
            exclusionMode: ExclusionMode.Ignore
            color: "black"
            WlrLayershell.layer: WlrLayer.Overlay
            WlrLayershell.namespace: "nndsk-greeter"
            WlrLayershell.keyboardFocus: primary ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None

            LockBackdrop {
                anchors.fill: parent
                palette: theme
                wallpaper: root.wallpaper
            }

            AuthCard {
                id: card
                visible: window.primary
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.top: parent.verticalCenter
                anchors.topMargin: -40
                palette: theme
                displayName: root.displayName
                avatar: Quickshell.env("NND_SK_GREETER_AVATAR") || ""
                busy: root.busy
                message: root.message
                messageIsError: root.messageIsError
                hint: qsTr("Contraseña")
                onSubmitted: password => root.submit(password)
                Component.onCompleted: if (window.primary) focusField()

                Connections {
                    target: root
                    function onRejected() { card.reject() }
                }
            }

            // Barra inferior: sesión a la izquierda, reiniciar y apagar a la derecha.
            Item {
                visible: window.primary
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.bottom: parent.bottom
                anchors.margins: 28
                height: 34

                Rectangle {
                    anchors.left: parent.left
                    anchors.verticalCenter: parent.verticalCenter
                    width: sessionLabel.implicitWidth + 28
                    height: 32
                    radius: 16
                    color: theme.volumeGlass
                    border.width: 1
                    border.color: theme.glassEdge
                    Accessible.role: Accessible.Button
                    Accessible.name: qsTr("Sesión: %1").arg(root.session.name)

                    Text {
                        id: sessionLabel
                        anchors.centerIn: parent
                        text: root.session.name + (root.sessions.length > 1 ? "  ›" : "")
                        color: theme.textPrimary
                        font.family: theme.fontFamily
                        font.pixelSize: 13
                    }
                    TapHandler {
                        onTapped: if (root.sessions.length > 1)
                            root.sessionIndex = (root.sessionIndex + 1) % root.sessions.length
                    }
                }

                Row {
                    anchors.right: parent.right
                    anchors.verticalCenter: parent.verticalCenter
                    spacing: 10

                    Repeater {
                        model: [
                            { id: "reboot", label: qsTr("Reiniciar"), command: ["systemctl", "reboot"] },
                            { id: "poweroff", label: qsTr("Apagar"), command: ["systemctl", "poweroff"] },
                        ]
                        delegate: Rectangle {
                            required property var modelData
                            readonly property bool confirming: root.confirm === modelData.id
                            width: powerLabel.implicitWidth + 28
                            height: 32
                            radius: 16
                            color: confirming ? Qt.alpha(theme.accentRose, 0.35) : theme.volumeGlass
                            border.width: 1
                            border.color: theme.glassEdge
                            Accessible.role: Accessible.Button
                            Accessible.name: modelData.label

                            Text {
                                id: powerLabel
                                anchors.centerIn: parent
                                text: parent.confirming ? qsTr("¿%1?").arg(parent.modelData.label) : parent.modelData.label
                                color: theme.textPrimary
                                font.family: theme.fontFamily
                                font.pixelSize: 13
                            }
                            TapHandler {
                                onTapped: {
                                    if (parent.confirming)
                                        Quickshell.execDetached(parent.modelData.command)
                                    else
                                        root.confirm = parent.modelData.id
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    // La confirmación de reiniciar o apagar caduca a los 4 s.
    Timer {
        running: root.confirm !== ""
        interval: 4000
        onTriggered: root.confirm = ""
    }

    // Solo en pruebas (NND_SK_GREETER_TEST=1): enviar una contraseña sin teclado.
    IpcHandler {
        target: "greeter"
        function testSubmit(password: string): void {
            if (Quickshell.env("NND_SK_GREETER_TEST") === "1")
                root.submit(password)
        }
    }
}
