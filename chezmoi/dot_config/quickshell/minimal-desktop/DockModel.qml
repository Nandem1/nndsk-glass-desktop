import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Io

// Estado compartido del Dock: apps ancladas y ventanas abiertas agrupadas por
// aplicación. Las ancladas por el usuario se guardan en
// ~/.local/state/nndsk/dock.json; si no existe, se usan las del tema.
Scope {
    id: model

    required property Theme palette
    property var pinned: palette.dockPinned
    property bool loaded: false
    readonly property string stateFile: (Quickshell.env("XDG_STATE_HOME")
                                         || (Quickshell.env("HOME") + "/.local/state")) + "/nndsk/dock.json"

    // Ventanas recientes primero, para enfocar la última usada de cada app.
    property var recent: []
    Connections {
        target: Hyprland
        function onActiveToplevelChanged() {
            const address = Hyprland.activeToplevel?.address
            if (address)
                model.recent = [address, ...model.recent.filter(candidate => candidate !== address)].slice(0, 200)
        }
    }

    // Iconos que Wine no instala en el tema: se sacan del .exe.
    ExeIcons { id: exeIcons }

    // Rebote de los iconos mientras se abre su app (compartido por todos los monitores).
    readonly property DockBounce bounce: DockBounce { height: model.palette.dockIconSize * 0.55 }
    onAppsChanged: bounce.update(apps)

    function appIdOf(toplevel) {
        return toplevel?.wayland?.appId || toplevel?.lastIpcObject?.class || ""
    }

    function entryFor(appId) {
        return appId ? (DesktopEntries.byId(appId) ?? DesktopEntries.heuristicLookup(appId)) : null
    }

    function iconFor(entry, appId) {
        // Los juegos de Steam no tienen .desktop, pero Steam instala steam_icon_<id>.
        const game = /^steam_app_(\d+)$/.exec(appId)
        const name = entry?.icon || (game ? "steam_icon_" + game[1] : appId.toLowerCase())
        // Vacío si el tema no tiene ese icono: el Dock dibuja entonces un icono de
        // letra legible, en lugar del genérico gris de «application-x-executable».
        return name ? Quickshell.iconPath(name, true) : ""
    }

    // Icono del .exe de un programa de Wine, por los procesos de sus ventanas (el de
    // menor PID que tenga icono: estable aunque cambie la ventana activa). El PID está
    // en lastIpcObject, que Hyprland solo rellena al pedir una actualización: se pide
    // una vez por ventana sin PID (otra vez no, para no entrar en bucle).
    property var refreshedWindows: ({})
    function wineIcon(key, group) {
        const pids = []
        let missing = false
        for (const toplevel of group?.windows ?? []) {
            const pid = toplevel.lastIpcObject?.pid ?? 0
            if (pid > 0) {
                if (!pids.includes(pid))
                    pids.push(pid)
            } else if (!refreshedWindows[toplevel.address]) {
                refreshedWindows[toplevel.address] = true
                missing = true
            }
        }
        if (missing)
            Qt.callLater(Hyprland.refreshToplevels)
        pids.sort((a, b) => a - b)
        return pids.length > 0 ? exeIcons.lookup(pids) : ""
    }

    // Apps del Dock: ancladas en su orden y, después, las abiertas sin anclar.
    readonly property var apps: {
        // Depende de la lista de apps instaladas: DesktopEntries las carga después
        // del arranque y sin esto el Dock quedaba vacío hasta que se abría una ventana.
        void DesktopEntries.applications.values.length
        const groups = {}
        const order = []
        for (const toplevel of Hyprland.toplevels.values) {
            if (!toplevel.workspace)
                continue
            const appId = appIdOf(toplevel)
            const entry = entryFor(appId)
            const key = entry?.id ?? appId
            if (!key)
                continue
            if (!groups[key]) {
                groups[key] = { key: key, appId: appId, entry: entry, windows: [] }
                order.push(key)
            }
            groups[key].windows.push(toplevel)
        }
        const rank = toplevel => {
            const index = recent.indexOf(toplevel.address)
            return index < 0 ? recent.length : index
        }
        const describe = (key, pinnedApp) => {
            const group = groups[key]
            const entry = group?.entry ?? DesktopEntries.byId(key)
            const windows = (group?.windows ?? []).slice().sort((first, second) => rank(first) - rank(second))
            return {
                key: key,
                entry: entry,
                name: entry?.name || windows[0]?.title || key,
                icon: iconFor(entry, group?.appId ?? key) || wineIcon(key, group),
                windows: windows,
                pinned: pinnedApp,
                active: windows.some(toplevel => toplevel.activated)
            }
        }
        const result = pinned.filter(key => DesktopEntries.byId(key) || groups[key]).map(key => describe(key, true))
        for (const key of order) {
            if (!pinned.includes(key))
                result.push(describe(key, false))
        }
        return result
    }

    function launch(app, action) {
        if (!app?.entry)
            return
        bounce.start(app.key, apps)
        const id = app.entry.id + ".desktop" + (action ? ":" + action.id : "")
        if (Quickshell.env("UWSM_FINALIZE_VARNAMES"))
            Quickshell.execDetached(["uwsm", "app", "--", id])
        else if (action)
            action.execute()
        else
            app.entry.execute()
    }

    function focusWindow(toplevel) {
        if (toplevel)
            Hyprland.dispatch("hl.dsp.focus({ window = \"address:0x" + toplevel.address + "\" })")
    }

    // Clic: abre la app, va a su última ventana o, si ya está activa, a la siguiente.
    function activate(app) {
        if (!app)
            return
        if (app.windows.length === 0) {
            launch(app)
            return
        }
        if (app.active && app.windows.length > 1) {
            const current = app.windows.findIndex(toplevel => toplevel.activated)
            focusWindow(app.windows[(current + 1) % app.windows.length])
            return
        }
        focusWindow(app.windows[0])
    }

    function quit(app) {
        for (const toplevel of app?.windows ?? [])
            Hyprland.dispatch("hl.dsp.window.close({ window = \"address:0x" + toplevel.address + "\" })")
    }

    function pin(key, position) {
        if (!key || pinned.includes(key))
            return
        const list = pinned.slice()
        list.splice(position === undefined ? list.length : position, 0, key)
        pinned = list
        save()
    }

    function unpin(key) {
        pinned = pinned.filter(candidate => candidate !== key)
        save()
    }

    // Crea la carpeta y escribe en un solo paso; el JSON va como argumento, no como código.
    function save() {
        Quickshell.execDetached(["sh", "-c", "mkdir -p \"$(dirname \"$1\")\" && printf '%s\\n' \"$2\" > \"$1.tmp\" && mv \"$1.tmp\" \"$1\"",
                                 "nndsk-dock", stateFile, JSON.stringify({ pinned: pinned }, null, 2)])
    }

    FileView {
        id: store
        path: model.stateFile
        blockLoading: true
        printErrors: false
        onLoaded: {
            try {
                const data = JSON.parse(text())
                if (Array.isArray(data.pinned))
                    model.pinned = data.pinned.filter(key => typeof key === "string")
            } catch (error) {
                // Archivo dañado: se mantienen las ancladas del tema.
            }
            model.loaded = true
        }
        onLoadFailed: model.loaded = true
    }
}
