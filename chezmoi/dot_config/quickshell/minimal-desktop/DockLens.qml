import QtQuick

// La matemática de la lupa del Dock, sin interfaz ni compositor: así se puede
// probar sola (tests/dock-lens) y el Dock solo la dibuja.
//
// Todo se mide en el «Dock en reposo»: coordenadas desde el borde izquierdo de la
// fila con los iconos sin agrandar. El puntero se expresa en esas coordenadas
// (`cursorU`) y de ahí salen el tamaño de cada icono y el espacio entre ellos.
//
// Invariante: mientras el puntero está dentro, la fila ocupa siempre `rowTarget`
// (ancho en reposo + el máximo que la lupa necesita), con la lupa en cualquier
// punto: el espacio que sobra va a los huecos entre iconos, así que no hay
// desplazamientos de layout.
QtObject {
    id: lens

    required property var apps              // [{ pinned: bool }, ...] en orden
    required property int iconSize
    required property int spacing
    required property real magnification    // 1 = sin lupa
    property bool hovering: false           // el puntero está dentro del Dock
    property bool animated: true            // false: valores inmediatos (para las pruebas)
    property real cursorU: 0                // puntero, en coordenadas del Dock en reposo

    readonly property real pitch: iconSize + spacing
    readonly property real falloff: 2.4 * pitch    // alcance de la lupa

    // 0 a 1: anima la entrada y la salida. lensU es cursorU suavizado.
    property real hoverBlend: hovering ? 1 : 0
    Behavior on hoverBlend { enabled: lens.animated; NumberAnimation { duration: 140; easing.type: Easing.OutCubic } }
    property real lensU: cursorU
    Behavior on lensU { enabled: lens.animated && lens.hovering; NumberAnimation { duration: 60 } }

    // Es el primer icono sin anclar (donde va el separador). La lista puede cambiar
    // mientras los iconos aún usan el índice anterior: se comprueba.
    function firstUnpinned(index) {
        const app = apps[index]
        const previous = apps[index - 1]
        return index > 0 && !!app && !!previous && !app.pinned && previous.pinned
    }
    // Ancho extra antes de cada icono (el separador entre ancladas y sin anclar).
    readonly property var separatorsBefore: {
        const extras = []
        for (let i = 0; i < apps.length; i++)
            extras.push(firstUnpinned(i) ? 1 + spacing : 0)
        return extras
    }
    // Centro de cada icono en el Dock en reposo.
    readonly property var restCenters: {
        const centers = []
        let x = iconSize / 2
        for (let i = 0; i < apps.length; i++) {
            if (i > 0)
                x += pitch
            x += separatorsBefore[i]
            centers.push(x)
        }
        return centers
    }
    readonly property real restRowWidth: {
        let width = apps.length * iconSize + Math.max(0, apps.length - 1) * spacing
        for (const extra of separatorsBefore)
            width += extra
        return width
    }

    // Aumento de un icono a esta distancia del punto de la lupa (coseno suave).
    function bump(distance) {
        if (magnification <= 1)
            return 1
        const t = Math.min(1, Math.abs(distance) / falloff)
        return 1 + (magnification - 1) * 0.5 * (1 + Math.cos(Math.PI * t))
    }
    // Aumento del icono `index` con la lupa de ahora (animada por hoverBlend y lensU).
    function zoomOf(index) {
        return 1 + (bump(restCenters[index] - lensU) - 1) * hoverBlend
    }
    // Punto del Dock en reposo que corresponde a estar a `fraction` (-0.5 a 0.5) del
    // ancho del icono `index`, desde su centro.
    function cursorFor(index, fraction) {
        return restCenters[index] + fraction * pitch
    }

    // Ancho extra máximo de la fila agrandada, con la lupa en cualquier punto.
    readonly property real maxExtra: {
        const count = apps.length
        if (magnification <= 1 || count < 2)
            return 0
        let best = 0
        for (let u = restCenters[0]; u <= restCenters[count - 1]; u += 4) {
            let extra = 0
            for (let i = 0; i < count; i++)
                extra += iconSize * (bump(restCenters[i] - u) - 1)
            best = Math.max(best, extra)
        }
        return best
    }
    // Alto extra máximo del icono más grande: no depende de dónde está la lupa.
    readonly property real growth: iconSize * (magnification - 1) * hoverBlend

    readonly property real rowTarget: restRowWidth + hoverBlend * maxExtra
    // Suma de los tamaños de los iconos con la lupa de ahora.
    readonly property real sizeSum: {
        let sum = 0
        for (let i = 0; i < apps.length; i++)
            sum += iconSize * zoomOf(i)
        return sum
    }
    // Espacio extra por hueco para que la fila llene siempre rowTarget.
    readonly property real slackPerGap: {
        const count = apps.length
        if (count < 2)
            return 0
        const separators = restRowWidth - count * iconSize - (count - 1) * spacing
        return Math.max(2 - spacing, (rowTarget - sizeSum - (count - 1) * spacing - separators) / (count - 1))
    }
}
