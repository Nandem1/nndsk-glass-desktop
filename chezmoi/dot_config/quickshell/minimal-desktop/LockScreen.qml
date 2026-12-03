import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Services.Pam
import Quickshell.Wayland

// Pantalla de bloqueo del perfil, con el mismo diseño que el login.
// Usa el protocolo de bloqueo de Wayland (ext-session-lock): si Quickshell
// fallara con la sesión bloqueada, Hyprland la mantiene bloqueada.
// La contraseña se verifica con PAM (por defecto /etc/pam.d/hyprlock).
// NNDSK_PAM_CONFIG y NNDSK_PAM_DIR cambian la configuración PAM para pruebas.
Scope {
    id: root

    required property Theme palette
    readonly property string user: Quickshell.env("USER") ?? ""
    readonly property string home: Quickshell.env("HOME") ?? ""
    property string displayName: user
    property string wallpaper: ""
    property string message: ""
    property bool messageIsError: false
    property string pending: ""     // contraseña a la espera de que PAM la pida
    // El estado vive aquí y WlSessionLock lo sigue: Quickshell no avisa del
    // cambio de su propiedad locked al liberar el bloqueo.
    property bool locked: false

    function lock() {
        if (locked)
            return
        wallpaperFile.reload()
        wallpaperFile.waitForJob()
        const match = /^\s*path\s*=\s*(.+?)\s*$/m.exec(wallpaperFile.text())
        wallpaper = match ? match[1] : ""
        message = ""
        locked = true
    }

    function submit(password) {
        if (pam.active)
            return
        pending = password
        message = ""
        if (!pam.start()) {
            message = qsTr("No se pudo iniciar la verificación")
            messageIsError = true
            pending = ""
        }
    }

    FileView {
        id: wallpaperFile
        path: (Quickshell.env("XDG_CONFIG_HOME") || (root.home + "/.config")) + "/hypr/hyprpaper.conf"
        blockLoading: true
        printErrors: false
    }

    // Nombre completo del usuario (campo GECOS), si lo tiene.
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

    PamContext {
        id: pam
        config: Quickshell.env("NNDSK_PAM_CONFIG") || "hyprlock"
        configDirectory: Quickshell.env("NNDSK_PAM_DIR") || "/etc/pam.d"

        onResponseRequiredChanged: {
            if (responseRequired) {
                respond(root.pending)
                root.pending = ""
            }
        }
        onCompleted: result => {
            root.pending = ""
            if (result === PamResult.Success) {
                root.message = ""
                root.locked = false
                return
            }
            root.message = result === PamResult.MaxTries ? qsTr("Demasiados intentos; espera un momento")
                                                         : qsTr("Contraseña incorrecta")
            root.messageIsError = true
            root.rejected()
        }
        onError: {
            root.pending = ""
            root.message = qsTr("No se pudo verificar la contraseña")
            root.messageIsError = true
            root.rejected()
        }
    }

    signal rejected()

    WlSessionLock {
        id: sessionLock
        locked: root.locked
        // Si el compositor rechaza el bloqueo o lo retira, no queda como
        // bloqueado: impediría bloquear después.
        onSecureStateChanged: if (!secure) root.locked = false

        WlSessionLockSurface {
            id: surface
            color: "black"

            LockBackdrop {
                anchors.fill: parent
                palette: root.palette
                wallpaper: root.wallpaper
            }

            AuthCard {
                id: card
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.top: parent.verticalCenter
                anchors.topMargin: -40
                palette: root.palette
                displayName: root.displayName
                avatar: root.home + "/.face"
                busy: pam.active
                message: root.message
                messageIsError: root.messageIsError
                hint: qsTr("Escribe tu contraseña")
                onSubmitted: password => root.submit(password)
                Component.onCompleted: focusField()

                Connections {
                    target: root
                    function onRejected() { card.reject() }
                    // Cada bloqueo empieza con el campo limpio y con el foco del teclado.
                    function onLockedChanged() {
                        if (root.locked) {
                            card.clear()
                            card.focusField()
                        }
                    }
                }
            }

            Text {
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.bottom: parent.bottom
                anchors.bottomMargin: 36
                text: qsTr("Bloqueado")
                color: root.palette.textSecondary
                font.family: root.palette.fontFamily
                font.pixelSize: 13
                style: Text.Raised
                styleColor: root.palette.glassInnerEdge
            }
        }
    }
}
