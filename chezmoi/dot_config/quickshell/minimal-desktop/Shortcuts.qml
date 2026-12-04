import QtQuick

// De la lista de «hyprctl binds -j» a la hoja de atajos (tests/shortcuts). Solo
// salen los atajos con descripción, escrita como «Grupo: acción». Los que
// comparten descripción van en una fila: con los mismos modificadores, una sola
// combinación con todas las teclas («Super Ctrl 1 … 5»).
QtObject {
    readonly property var modifiers: [[64, "Super"], [4, "Ctrl"], [8, "Alt"], [1, "Shift"]]
    readonly property var names: ({
        "left": "←", "right": "→", "up": "↑", "down": "↓",
        "return": "Intro", "space": "Espacio", "escape": "Esc", "print": "Impr",
        "minus": "−", "code:82": "−", "plus": "+", "code:86": "+",
        "mouse:272": "clic", "mouse:273": "clic derecho",
        "mouse_up": "rueda", "mouse_down": "rueda"
    })
    readonly property var order: ["←", "→", "↑", "↓", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0"]

    function keyName(key) {
        const lower = key.toLowerCase()
        const code = /^code:(\d+)$/.exec(lower)
        if (code && Number(code[1]) >= 10 && Number(code[1]) <= 19)
            return String((Number(code[1]) - 9) % 10)   // cifras por posición física
        return names[lower] ?? (key.length === 1 ? key.toUpperCase() : key)
    }

    function rank(key) {
        const index = order.indexOf(key)
        return index < 0 ? order.length : index
    }

    function groups(binds) {
        const result = []
        const byTitle = {}
        const rows = {}
        for (const bind of binds) {
            const description = (bind.description ?? "").trim()
            if (!description)
                continue
            const split = description.indexOf(": ")
            const title = split > 0 ? description.slice(0, split) : qsTr("Otros")
            const label = split > 0 ? description.slice(split + 2) : description
            if (!byTitle[title]) {
                byTitle[title] = { title: title, rows: [] }
                result.push(byTitle[title])
            }
            const id = title + "\n" + label
            if (!rows[id]) {
                rows[id] = { label: label, binds: [] }
                byTitle[title].rows.push(rows[id])
            }
            rows[id].binds.push(bind)
        }
        // «Otros» al final (sort no es estable en este motor).
        const others = result.filter(group => group.title === qsTr("Otros"))
        return result.filter(group => group.title !== qsTr("Otros")).concat(others).map(group => ({
            title: group.title,
            rows: group.rows.map(row => ({ label: row.label, combos: combos(row.binds) }))
        }))
    }

    // Combinaciones de una fila: las de iguales modificadores, juntas.
    function combos(binds) {
        const byMods = []
        for (const bind of binds) {
            const mods = modifiers.filter(([mask]) => bind.modmask & mask).map(([, name]) => name)
            let entry = byMods.find(item => item.mods.join() === mods.join())
            if (!entry) {
                entry = { mods: mods, keys: [] }
                byMods.push(entry)
            }
            // Con «code:N», hyprctl deja key vacía y da el número en keycode.
            const key = keyName(bind.key || "code:" + bind.keycode)
            if (!entry.keys.includes(key))
                entry.keys.push(key)
        }
        return byMods.map(({ mods, keys }) => {
            const sorted = keys.slice().sort((a, b) => rank(a) - rank(b) || keys.indexOf(a) - keys.indexOf(b))
            const digits = sorted.length >= 3 && sorted.every(key => /^\d$/.test(key))
            return mods.concat(digits ? [sorted[0], "…", sorted[sorted.length - 1]] : sorted)
        })
    }

    // Reparte los grupos, en orden, en hasta `count` columnas de alto parecido.
    function columns(groups, count) {
        let remaining = groups.reduce((total, group) => total + group.rows.length, 0)
        const result = []
        let current = []
        let size = 0
        for (const group of groups) {
            current.push(group)
            size += group.rows.length
            const columnsLeft = count - result.length
            if (columnsLeft > 1 && size >= remaining / columnsLeft) {
                result.push(current)
                remaining -= size
                current = []
                size = 0
            }
        }
        if (current.length > 0)
            result.push(current)
        return result
    }
}
