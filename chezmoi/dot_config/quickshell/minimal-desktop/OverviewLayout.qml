import QtQuick

// Dónde va cada ventana en la vista de todas las ventanas (tests/overview). Prueba
// cada número de columnas y se queda con el que deja más superficie visible; cada
// ventana conserva su proporción, nunca crece, y las filas van centradas.
QtObject {
    property real gap: 40

    // windows: [{ width, height }]; area: { x, y, width, height }. Devuelve un
    // rectángulo por ventana, en el mismo orden.
    function arrange(windows, area) {
        const count = windows.length
        if (count === 0)
            return []
        let best = null
        for (let columns = 1; columns <= count; columns++) {
            const rows = Math.ceil(count / columns)
            const cellWidth = (area.width - gap * (columns - 1)) / columns
            const cellHeight = (area.height - gap * (rows - 1)) / rows
            if (cellWidth <= 0 || cellHeight <= 0)
                break
            const scales = windows.map(w => Math.min(1, cellWidth / w.width, cellHeight / w.height))
            const shown = windows.reduce((total, w, i) => total + w.width * w.height * scales[i] * scales[i], 0)
            if (!best || shown > best.shown)
                best = { columns: columns, rows: rows, cellHeight: cellHeight, scales: scales, shown: shown }
        }
        if (!best)
            return []   // sin sitio (la capa mide 0 un momento al mostrarse)

        const result = []
        const blockHeight = best.rows * best.cellHeight + gap * (best.rows - 1)
        let top = area.y + (area.height - blockHeight) / 2
        for (let row = 0; row < best.rows; row++) {
            const first = row * best.columns
            const indexes = []
            for (let i = first; i < Math.min(count, first + best.columns); i++)
                indexes.push(i)
            const widths = indexes.map(i => windows[i].width * best.scales[i])
            let left = area.x + (area.width - widths.reduce((a, b) => a + b, 0) - gap * (indexes.length - 1)) / 2
            indexes.forEach((i, k) => {
                const height = windows[i].height * best.scales[i]
                result[i] = { x: left, y: top + (best.cellHeight - height) / 2, width: widths[k], height: height }
                left += widths[k] + gap
            })
            top += best.cellHeight + gap
        }
        return result
    }
}
