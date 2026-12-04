import QtQuick

// Calculadora del lanzador (tests/calculator). Entiende números, + - * / ^, %
// y paréntesis; «x», «×» y «÷» también valen. Acepta coma o punto decimal y
// responde con el formato de la región. Lo que no es una cuenta (una sola cifra,
// un nombre, un error o una división por cero) da "": el lanzador sigue buscando
// aplicaciones. Analiza el texto por su cuenta: nunca lo ejecuta como código.
QtObject {
    id: calculator

    property var locale: Qt.locale()

    function evaluate(text) {
        const tokens = String(text).match(/\d+(?:[.,]\d+)?|[-+*\/^%()x×÷]|\s+|./g) ?? []
        const items = tokens.filter(token => token.trim().length > 0)
        let position = 0
        let operations = 0

        const peek = () => items[position]
        const take = () => items[position++]
        const fail = () => { throw new Error("no es una cuenta") }

        function expression() {
            let value = term()
            while (peek() === "+" || peek() === "-") {
                const operator = take()
                const right = term()
                value = operator === "+" ? value + right : value - right
                operations++
            }
            return value
        }
        function term() {
            let value = unary()
            while (["*", "/", "x", "×", "÷"].includes(peek())) {
                const operator = take()
                const right = unary()
                value = operator === "/" || operator === "÷" ? value / right : value * right
                operations++
            }
            return value
        }
        function unary() {
            if (peek() === "-") {
                take()
                return -unary()
            }
            if (peek() === "+") {
                take()
                return unary()
            }
            return power()
        }
        function power() {
            const base = postfix()
            if (peek() !== "^")
                return base
            take()
            operations++
            return Math.pow(base, unary())
        }
        function postfix() {
            let value = primary()
            while (peek() === "%") {
                take()
                value /= 100
                operations++
            }
            return value
        }
        function primary() {
            const token = take()
            if (token === "(") {
                const value = expression()
                if (take() !== ")")
                    fail()
                return value
            }
            if (token !== undefined && /^\d/.test(token))
                return Number(token.replace(",", "."))
            return fail()
        }

        try {
            const value = expression()
            if (position !== items.length || operations === 0 || !isFinite(value))
                return ""
            return format(value)
        } catch (error) {
            return ""
        }
    }

    // 12 cifras significativas: 0,1 + 0,2 da 0,3 y 1/3 no llena la fila.
    function format(value) {
        const rounded = Number(value.toPrecision(12))
        const plain = String(Math.abs(rounded))
        const decimals = plain.includes(".") && !plain.includes("e") ? plain.split(".")[1].length : 0
        return rounded.toLocaleString(locale, "f", decimals)
    }
}
