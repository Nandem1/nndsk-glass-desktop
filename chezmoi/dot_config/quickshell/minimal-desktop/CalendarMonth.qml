import QtQuick

// Cálculo del calendario, sin interfaz (tests/calendar). Siempre da 42 días, seis
// semanas, para que la tarjeta no cambie de alto. `offset` son los meses desde el
// actual. Los días dependen solo del mes mostrado: el paso de los minutos no los
// recalcula.
QtObject {
    id: month

    property date now: new Date()
    property int offset: 0
    // Región de las fechas: la de LC_TIME, que puede no ser la del idioma (LANG).
    property string localeName: ""
    readonly property var locale: Qt.locale(localeName)

    readonly property int todayYear: now.getFullYear()
    readonly property int todayMonth: now.getMonth()
    readonly property int todayDay: now.getDate()
    readonly property int serial: todayYear * 12 + todayMonth + offset
    readonly property int shownYear: Math.floor(serial / 12)
    readonly property int shownMonth: serial - shownYear * 12
    readonly property int firstWeekday: locale.firstDayOfWeek % 7   // 0 = domingo

    readonly property string title: {
        const name = locale.standaloneMonthName(shownMonth)
        return name.charAt(0).toLocaleUpperCase() + name.slice(1) + " " + shownYear
    }
    readonly property var weekdays: [0, 1, 2, 3, 4, 5, 6].map(index =>
        locale.dayName((firstWeekday + index) % 7, Locale.NarrowFormat).toLocaleUpperCase())
    readonly property var days: {
        // A mediodía: en Chile el cambio de hora ocurre a medianoche.
        const lead = (new Date(shownYear, shownMonth, 1, 12).getDay() - firstWeekday + 7) % 7
        const result = []
        for (let index = 0; index < 42; index++) {
            const date = new Date(shownYear, shownMonth, 1 - lead + index, 12)
            result.push({ year: date.getFullYear(), month: date.getMonth(), day: date.getDate(),
                          inMonth: date.getMonth() === shownMonth })
        }
        return result
    }

    function isToday(cell) {
        return cell.day === todayDay && cell.month === todayMonth && cell.year === todayYear
    }

    // «mié 2 dic»; en las regiones que ponen el mes delante, «Wed Dec 2».
    readonly property bool monthFirst: /^[^d]*M/.test(locale.dateFormat(Locale.ShortFormat))
                                       && !/^y/.test(locale.dateFormat(Locale.ShortFormat))
    readonly property string shortDate: now.toLocaleDateString(locale, monthFirst ? "ddd MMM d" : "ddd d MMM")

    // El nombre de región según las variables de entorno, en el orden de POSIX.
    // Sin región («C», «POSIX» o nada) se usa inglés: Qt daría números por días.
    function regionOf(all, time, lang) {
        const name = (all || time || lang || "").split(/[.@]/)[0]
        return name === "" || name === "C" || name === "POSIX" ? "en_US" : name
    }
}
