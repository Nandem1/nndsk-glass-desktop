import QtQuick
import Quickshell
import Quickshell.Io

// Lectura compartida de CPU, GPU, temperaturas y memoria para todas las barras.
// Los sensores se buscan por nombre de hwmon, porque su número cambia entre
// arranques. Sin GPU amdgpu o sin sensor de CPU, esa parte queda oculta.
// Los datos detallados (frecuencia, consumo, zram, presión…) solo se leen
// mientras un globo de la barra los muestra: detailed = true.
Scope {
    id: stats

    property int interval: 2000
    property bool detailed: false

    // Siempre
    property real cpuUsage: NaN       // %
    property real cpuTemp: NaN        // °C, paquete
    property real gpuUsage: NaN       // %
    property real gpuTemp: NaN        // °C, sensor edge
    property real gpuJunction: NaN    // °C, punto más caliente
    property real vramUsed: NaN       // bytes
    property real vramTotal: NaN
    property real memUsed: NaN        // KiB
    property real memTotal: NaN

    // Fijos, leídos al arrancar
    property string cpuModel: ""
    property int cpuCores: 0
    property int cpuThreads: 0
    property string gpuName: ""

    // Solo con detailed
    property real cpuHottest: NaN     // °C, núcleo más caliente
    property real cpuFreq: NaN        // GHz, media de los hilos
    property real cpuMaxFreq: NaN     // GHz
    property string load: ""          // carga media 1, 5 y 15 min
    property real gpuMemTemp: NaN     // °C
    property real gpuPower: NaN       // W
    property real gpuFan: NaN         // rpm
    property real gpuClock: NaN       // MHz
    property real memAvailable: NaN   // KiB
    property real memCached: NaN      // KiB
    property real swapUsed: NaN       // KiB
    property real swapTotal: NaN      // KiB
    property real zramOriginal: NaN   // bytes
    property real zramCompressed: NaN // bytes
    property string zramAlgorithm: ""
    property real memPressure: NaN    // % de tiempo con tareas esperando memoria (avg10)

    property string cpuSensor: ""
    property string gpuSensor: ""
    property var previousCpu: null

    onDetailedChanged: if (detailed) sample()

    function readText(path) {
        if (!path)
            return ""
        sensor.path = path
        sensor.reload()
        sensor.waitForJob()
        return sensor.text()
    }

    function readNumber(path) {
        const value = parseFloat(readText(path))
        return isFinite(value) ? value : NaN
    }

    function sampleCpu() {
        stat.reload()
        stat.waitForJob()
        const fields = stat.text().split("\n")[0].trim().split(/\s+/).slice(1, 9).map(Number)
        if (fields.length < 8)
            return
        const idle = fields[3] + fields[4]
        const total = fields.reduce((sum, value) => sum + value, 0)
        if (previousCpu && total > previousCpu.total)
            cpuUsage = 100 * (1 - (idle - previousCpu.idle) / (total - previousCpu.total))
        previousCpu = { idle: idle, total: total }
    }

    function sampleMemory() {
        meminfo.reload()
        meminfo.waitForJob()
        const values = {}
        for (const line of meminfo.text().split("\n")) {
            const match = /^(\w+):\s+(\d+)/.exec(line)
            if (match)
                values[match[1]] = Number(match[2])
        }
        if (values.MemTotal && values.MemAvailable !== undefined) {
            memTotal = values.MemTotal
            memUsed = values.MemTotal - values.MemAvailable
            memAvailable = values.MemAvailable
            memCached = (values.Cached ?? 0) + (values.Buffers ?? 0) + (values.SReclaimable ?? 0) - (values.Shmem ?? 0)
            swapTotal = values.SwapTotal ?? NaN
            swapUsed = (values.SwapTotal ?? NaN) - (values.SwapFree ?? NaN)
        }
    }

    function sampleDetails() {
        // CPU: núcleo más caliente, frecuencia media y carga.
        if (cpuSensor) {
            let hottest = NaN
            for (let index = 2; index <= 64; index++) {
                const value = readNumber(cpuSensor + "/temp" + index + "_input")
                if (!isFinite(value))
                    break
                hottest = isFinite(hottest) ? Math.max(hottest, value) : value
            }
            cpuHottest = hottest / 1000
        }
        let frequencies = 0
        let count = 0
        for (let index = 0; index < cpuThreads; index++) {
            const value = readNumber("/sys/devices/system/cpu/cpu" + index + "/cpufreq/scaling_cur_freq")
            if (isFinite(value)) {
                frequencies += value
                count++
            }
        }
        cpuFreq = count > 0 ? frequencies / count / 1e6 : NaN
        cpuMaxFreq = readNumber("/sys/devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq") / 1e6
        load = readText("/proc/loadavg").split(" ").slice(0, 3).join(" · ")

        // GPU: memoria, consumo, ventilador y reloj.
        if (gpuSensor) {
            gpuMemTemp = readNumber(gpuSensor + "/temp3_input") / 1000
            gpuPower = readNumber(gpuSensor + "/power1_average") / 1e6
            gpuFan = readNumber(gpuSensor + "/fan1_input")
            gpuClock = readNumber(gpuSensor + "/freq1_input") / 1e6
        }

        // Memoria: zram (orig_data_size y compr_data_size) y presión (PSI).
        const mmStat = readText("/sys/block/zram0/mm_stat").trim().split(/\s+/).map(Number)
        zramOriginal = mmStat.length > 1 ? mmStat[0] : NaN
        zramCompressed = mmStat.length > 1 ? mmStat[1] : NaN
        const algorithm = /\[(\w+)\]/.exec(readText("/sys/block/zram0/comp_algorithm"))
        zramAlgorithm = algorithm ? algorithm[1] : ""
        const pressure = /some avg10=([\d.]+)/.exec(readText("/proc/pressure/memory"))
        memPressure = pressure ? Number(pressure[1]) : NaN
    }

    function sample() {
        sampleCpu()
        sampleMemory()
        cpuTemp = readNumber(cpuSensor && cpuSensor + "/temp1_input") / 1000
        if (gpuSensor) {
            gpuTemp = readNumber(gpuSensor + "/temp1_input") / 1000
            gpuJunction = readNumber(gpuSensor + "/temp2_input") / 1000
            gpuUsage = readNumber(gpuSensor + "/device/gpu_busy_percent")
            vramUsed = readNumber(gpuSensor + "/device/mem_info_vram_used")
            vramTotal = readNumber(gpuSensor + "/device/mem_info_vram_total")
        }
        if (detailed)
            sampleDetails()
    }

    FileView { id: stat; path: "/proc/stat"; blockLoading: true }
    FileView { id: meminfo; path: "/proc/meminfo"; blockLoading: true }
    FileView { id: sensor; blockLoading: true; printErrors: false }

    // Sensores y nombres. Con varias GPU amdgpu (integrada y dedicada) se elige
    // la de más VRAM; su nombre sale de lspci si está instalado.
    Process {
        running: true
        command: ["sh", "-c", "for h in /sys/class/hwmon/hwmon*; do "
            + "printf 'hwmon\\t%s\\t%s\\t%s\\n' \"$h\" \"$(cat \"$h/name\")\" \"$(cat \"$h/device/mem_info_vram_total\" 2>/dev/null || echo 0)\"; done; "
            + "printf 'cpu\\t%s\\n' \"$(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2-)\"; "
            + "printf 'cores\\t%s\\n' \"$(grep -m1 'cpu cores' /proc/cpuinfo | cut -d: -f2)\"; "
            + "printf 'threads\\t%s\\n' \"$(nproc)\""]
        stdout: StdioCollector {
            onStreamFinished: {
                let vram = -1
                for (const line of text.trim().split("\n")) {
                    const [kind, first, second, third] = line.split("\t")
                    if (kind === "hwmon") {
                        if (!stats.cpuSensor && ["coretemp", "k10temp", "zenpower"].includes(second))
                            stats.cpuSensor = first
                        if (second === "amdgpu" && Number(third) > vram) {
                            vram = Number(third)
                            stats.gpuSensor = first
                        }
                    } else if (kind === "cpu") {
                        stats.cpuModel = first.replace(/\((R|TM)\)/g, "").replace(/\s+CPU\s+@.*$/, "")
                                              .replace(/\s+\d+-Core Processor$/, "").replace(/\s+/g, " ").trim()
                    } else if (kind === "cores") {
                        stats.cpuCores = parseInt(first) || 0
                    } else if (kind === "threads") {
                        stats.cpuThreads = parseInt(first) || 0
                    }
                }
                if (stats.gpuSensor)
                    gpuInfo.running = true
                stats.sample()
                timer.running = true
            }
        }
    }

    Process {
        id: gpuInfo
        command: ["sh", "-c", "command -v lspci >/dev/null && lspci -s \"$(basename \"$(readlink -f \"$1/device\")\")\"",
                  "nndsk-gpu", stats.gpuSensor]
        stdout: StdioCollector {
            onStreamFinished: {
                // "… [AMD/ATI] Navi 48 [Radeon RX 9070/9070 XT/9070 GRE] (rev c3)"
                // El motor de QML no tiene String.matchAll.
                const pattern = /\[([^\]]+)\]/g
                const brackets = []
                for (let match = pattern.exec(text); match; match = pattern.exec(text))
                    brackets.push(match[1])
                const model = brackets.length > 0 ? brackets[brackets.length - 1] : ""
                const vendor = text.includes("AMD") ? "AMD " : ""
                stats.gpuName = model ? vendor + model : ""
            }
        }
    }

    Timer {
        id: timer
        interval: stats.interval
        repeat: true
        onTriggered: stats.sample()
    }
}
