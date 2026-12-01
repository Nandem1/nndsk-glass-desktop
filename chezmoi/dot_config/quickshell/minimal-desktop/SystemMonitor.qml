import QtQuick

// Indicador sobrio de la barra: CPU y GPU con uso y temperatura, y RAM usada.
// Cada métrica tiene su propio detalle, que la barra muestra en un globo
// (BarTooltip) al pasar el puntero, como los paneles del Monitor de Actividad.
Row {
    id: monitor

    required property SystemStats stats
    required property color ink
    required property string fontFamily

    // Métrica bajo el puntero, para el globo de la barra.
    readonly property Item hoveredItem: cpu.hovered ? cpu : gpu.hovered ? gpu : ram.hovered ? ram : null
    readonly property string hoveredDetails: hoveredItem === cpu ? cpuDetails
                                           : hoveredItem === gpu ? gpuDetails
                                           : hoveredItem === ram ? ramDetails : ""

    spacing: 14

    function percent(value) { return isFinite(value) ? Math.round(value) + " %" : "–" }
    function degrees(value) { return isFinite(value) ? Math.round(value) + "°" : "" }
    function decimal(value, digits) { return value.toFixed(digits).replace(".", ",") }
    function size(bytes) {
        if (!isFinite(bytes))
            return "–"
        if (bytes >= 1073741824)
            return decimal(bytes / 1073741824, 1) + " GB"
        if (bytes >= 1048576)
            return decimal(bytes / 1048576, 0) + " MB"
        return decimal(bytes / 1024, 0) + " KB"
    }
    function lines(rows) { return rows.filter(Boolean).join("\n") }

    readonly property string cpuDetails: lines([
        stats.cpuModel,
        qsTr("Uso: %1").arg(percent(stats.cpuUsage))
            + (stats.cpuCores ? qsTr(" · %1 núcleos, %2 hilos").arg(stats.cpuCores).arg(stats.cpuThreads) : ""),
        isFinite(stats.cpuTemp) ? qsTr("Temperatura: %1").arg(degrees(stats.cpuTemp))
            + (isFinite(stats.cpuHottest) ? qsTr(" · núcleo más caliente %1").arg(degrees(stats.cpuHottest)) : "") : "",
        isFinite(stats.cpuFreq) ? qsTr("Frecuencia: %1 GHz").arg(decimal(stats.cpuFreq, 1))
            + (isFinite(stats.cpuMaxFreq) ? qsTr(" (máx. %1)").arg(decimal(stats.cpuMaxFreq, 1)) : "") : "",
        stats.load ? qsTr("Carga media: %1").arg(stats.load.replace(/\./g, ",")) : ""
    ])

    readonly property string gpuDetails: lines([
        stats.gpuName,
        qsTr("Uso: %1").arg(percent(stats.gpuUsage)) + (isFinite(stats.gpuClock) ? qsTr(" · %1 MHz").arg(Math.round(stats.gpuClock)) : ""),
        qsTr("Temperatura: %1").arg(degrees(stats.gpuTemp) || "–")
            + (isFinite(stats.gpuJunction) ? qsTr(" · unión %1").arg(degrees(stats.gpuJunction)) : "")
            + (isFinite(stats.gpuMemTemp) ? qsTr(" · memoria %1").arg(degrees(stats.gpuMemTemp)) : ""),
        qsTr("VRAM: %1 de %2").arg(size(stats.vramUsed)).arg(size(stats.vramTotal)),
        [isFinite(stats.gpuPower) ? qsTr("Consumo: %1 W").arg(Math.round(stats.gpuPower)) : "",
         isFinite(stats.gpuFan) ? qsTr("Ventilador: %1 rpm").arg(Math.round(stats.gpuFan)) : ""].filter(Boolean).join(" · ")
    ])

    readonly property string pressureText: !isFinite(stats.memPressure) ? ""
        : stats.memPressure < 10 ? qsTr("baja") : stats.memPressure < 40 ? qsTr("media") : qsTr("alta")

    readonly property string ramDetails: lines([
        qsTr("En uso: %1 de %2").arg(size(stats.memUsed * 1024)).arg(size(stats.memTotal * 1024)),
        isFinite(stats.memAvailable) ? qsTr("Disponible: %1 · en caché %2").arg(size(stats.memAvailable * 1024)).arg(size(stats.memCached * 1024)) : "",
        isFinite(stats.zramOriginal) ? qsTr("Comprimida: %1 en %2%3").arg(size(stats.zramOriginal)).arg(size(stats.zramCompressed))
            .arg(stats.zramAlgorithm ? " (zram, " + stats.zramAlgorithm + ")" : "") : "",
        isFinite(stats.swapTotal) && stats.swapTotal > 0 ? qsTr("Swap: %1 de %2").arg(size(stats.swapUsed * 1024)).arg(size(stats.swapTotal * 1024)) : "",
        pressureText ? qsTr("Presión de memoria: %1").arg(pressureText) : ""
    ])

    component Metric: Row {
        property string label
        property string value
        readonly property bool hovered: hover.hovered
        spacing: 5
        Accessible.role: Accessible.StaticText
        Accessible.name: label + " " + value

        HoverHandler { id: hover }

        Text {
            text: parent.label
            color: monitor.ink
            opacity: 0.72
            font.family: monitor.fontFamily
            font.pixelSize: 13
            anchors.verticalCenter: parent.verticalCenter
        }
        Text {
            text: parent.value
            color: monitor.ink
            font.family: monitor.fontFamily
            font.pixelSize: 13
            font.features: { "tnum": 1 }
            anchors.verticalCenter: parent.verticalCenter
        }
    }

    Metric {
        id: cpu
        label: "CPU"
        value: [monitor.percent(monitor.stats.cpuUsage), monitor.degrees(monitor.stats.cpuTemp)].filter(Boolean).join("  ")
    }
    Metric {
        id: gpu
        visible: monitor.stats.gpuSensor !== ""
        label: "GPU"
        value: [monitor.percent(monitor.stats.gpuUsage), monitor.degrees(monitor.stats.gpuTemp)].filter(Boolean).join("  ")
    }
    Metric {
        id: ram
        label: "RAM"
        value: monitor.size(monitor.stats.memUsed * 1024)
    }
}
