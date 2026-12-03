import QtQuick

// Rebote de los iconos del Dock mientras se abre su app, como en macOS.
//
// El estado vive aquí y no en los iconos: la lista del Dock se recrea con cada
// cambio de ventanas y el salto se cortaría. El reloj solo corre mientras algo
// rebota (en reposo no cuesta nada). Probado sin pantalla en tests/dock-bounce.
QtObject {
    id: bounce

    required property real height           // alto del salto, en píxeles
    property bool animated: true            // false: el reloj lo mueve la prueba
    readonly property int period: 640       // ms de cada salto
    readonly property int limit: 20000      // se rinde si no aparece ninguna ventana

    property real now: 0
    // clave de la app -> { start, end }; `end` siempre cae en un salto completo.
    property var jumps: ({})
    readonly property bool running: Object.keys(jumps).length > 0
    property var knownLoose: []             // apps abiertas sin anclar, de la última lista

    property FrameAnimation clock: FrameAnimation {
        running: bounce.animated && bounce.running
        onTriggered: bounce.advance(frameTime * 1000)
    }

    // Empieza a rebotar. Solo las apps que están en el Dock y sin ventanas.
    function start(key, apps) {
        const app = apps.find(candidate => candidate.key === key)
        if (!app || app.windows.length > 0)
            return
        if (jumps[key] && jumps[key].end - now > period)
            return
        const begin = jumps[key]?.start ?? now
        const next = Object.assign({}, jumps)
        next[key] = { start: begin, end: begin + Math.ceil((now - begin + limit) / period) * period }
        jumps = next
    }

    // Con cada cambio de la lista: terminan (al acabar el salto en curso) las que ya
    // tienen ventana o salieron del Dock. Una app nueva sin anclar las termina todas:
    // suele ser la que se abría, con una clase de ventana distinta de su .desktop.
    function update(apps) {
        const loose = apps.filter(app => !app.pinned).map(app => app.key)
        const stranger = loose.some(key => !knownLoose.includes(key))
        knownLoose = loose
        if (!running)
            return
        const next = {}
        for (const key in jumps) {
            const jump = jumps[key]
            const app = apps.find(candidate => candidate.key === key)
            const done = stranger || !app || app.windows.length > 0
            const landing = jump.start + Math.ceil((now - jump.start) / period) * period
            next[key] = { start: jump.start, end: done ? Math.min(jump.end, landing) : jump.end }
        }
        jumps = next
    }

    function advance(milliseconds) {
        now += milliseconds
        const left = Object.keys(jumps).filter(key => jumps[key].end > now)
        if (left.length === Object.keys(jumps).length)
            return
        const next = {}
        for (const key of left)
            next[key] = jumps[key]
        jumps = next
    }

    function bouncing(key) {
        return jumps[key] !== undefined
    }

    // Cuánto se levanta el icono ahora: una parábola por salto, como una pelota.
    function liftOf(key) {
        const jump = jumps[key]
        if (!jump || now >= jump.end)
            return 0
        const t = ((now - jump.start) % period) / period
        return height * 4 * t * (1 - t)
    }
}
