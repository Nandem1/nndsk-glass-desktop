-- Atajos de teclado y ratón del perfil. Los del shell (Spotlight, bloqueo,
-- volumen, multimedia, capturas, paneles y espacios por monitor) están en
-- minimal-shell-binds, minimal-screenshots y minimal-workspaces, que se cargan
-- después y pueden reemplazar alguno de estos.

local super = "SUPER"
local run = "uwsm app -- " -- las apps se abren como unidades de la sesión
local dsp = hl.dsp

-- Las teclas numéricas se enlazan por posición física (keycode), así funcionan
-- igual en distribuciones como AZERTY, donde la fila superior escribe símbolos.
local function digit(n)
    return "code:" .. (n == 0 and 19 or 9 + n)
end

local function bind(keys, action, options)
    hl.bind(keys, action, options)
end

-- Ventanas
bind(super .. " + Q", dsp.window.close())
bind(super .. " + Escape", dsp.exec_cmd("hyprctl kill")) -- elegir una ventana para cerrarla a la fuerza
bind(super .. " + ALT + Space", dsp.window.float({ action = "toggle" }))
bind(super .. " + F", dsp.window.fullscreen())
bind(super .. " + D", dsp.window.fullscreen({ mode = 1 })) -- maximizar, sin ocultar la barra
bind(super .. " + J", dsp.layout("togglesplit"))
bind("ALT + Tab", dsp.window.cycle_next())

-- Foco y movimiento con flechas
local arrows = { Left = "l", Right = "r", Up = "u", Down = "d" }
local directions = { l = "left", r = "right", u = "up", d = "down" }
for key, short in pairs(arrows) do
    bind(super .. " + " .. key, dsp.focus({ direction = directions[short] }))
    bind(super .. " + SHIFT + " .. key, dsp.window.move({ direction = short }))
end

-- Mover la ventana a otro monitor o espacio
bind(super .. " + SHIFT + mouse_up", dsp.window.move({ monitor = "-1" }))
bind(super .. " + SHIFT + mouse_down", dsp.window.move({ monitor = "+1" }))
bind(super .. " + CONTROL + SHIFT + Right", dsp.window.move({ workspace = "m+1" }))
bind(super .. " + CONTROL + SHIFT + Left", dsp.window.move({ workspace = "m-1" }))
bind(super .. " + CONTROL + SHIFT + mouse_up", dsp.window.move({ workspace = "m-1" }))
bind(super .. " + CONTROL + SHIFT + mouse_down", dsp.window.move({ workspace = "m+1" }))
for n = 1, 5 do
    -- Con Super+Control+Shift la ventana se va y la sigues; con Super+Alt+Shift, se va sola.
    bind(super .. " + SHIFT + CONTROL + " .. digit(n), dsp.window.move({ workspace = "m~" .. n }))
    bind(super .. " + SHIFT + ALT + " .. digit(n), dsp.window.move({ workspace = "m~" .. n, follow = false }))
end

-- Arrastrar y cambiar el tamaño con el ratón
bind(super .. " + mouse:272", dsp.window.drag())
bind(super .. " + mouse:273", dsp.window.resize())

-- Lupa: acerca o aleja la pantalla en pasos de 0,3, entre 1 y 3 aumentos.
local function zoom(step)
    return function()
        local factor = hl.get_config("cursor:zoom_factor") + step
        hl.config({ cursor = { zoom_factor = math.max(1.0, math.min(3.0, factor)) } })
    end
end
for _, key in ipairs({ "Minus", "code:82" }) do -- "-" y el "-" del teclado numérico
    bind(super .. " + " .. key, zoom(-0.3), { repeating = true })
end
for _, key in ipairs({ "Plus", "code:86" }) do
    bind(super .. " + " .. key, zoom(0.3), { repeating = true })
end

-- Aplicaciones (los comandos están en minimal-apps)
local apps = {
    { super .. " + Return", TERMINAL },
    { super .. " + E", FILE_MANAGER },
    { super .. " + T", EDITOR },
    { super .. " + C", CALCULATOR },
    { "XF86Calculator", CALCULATOR },
    { super .. " + W", BROWSER },
    { "CONTROL + SHIFT + Escape", TERMINAL .. " -e btop" }, -- monitor del sistema
}
for _, app in ipairs(apps) do
    bind(app[1], dsp.exec_cmd(run .. app[2]))
end
bind(super .. " + P", dsp.exec_cmd("hyprpicker -a -n")) -- cuentagotas: copia el color bajo el cursor

-- Espacios de trabajo
for n = 1, 5 do
    bind(super .. " + ALT + " .. digit(n), dsp.focus({ workspace = n })) -- espacio n global
    bind(super .. " + CONTROL + " .. digit(n), dsp.focus({ workspace = "m~" .. n })) -- espacio n de este monitor
end
bind(super .. " + CONTROL + Right", dsp.focus({ workspace = "m+1" }))
bind(super .. " + CONTROL + Left", dsp.focus({ workspace = "m-1" }))
bind(super .. " + CONTROL + Down", dsp.focus({ workspace = "emptym" })) -- el siguiente vacío
bind(super .. " + mouse_down", dsp.focus({ workspace = "m-1" }))
bind(super .. " + mouse_up", dsp.focus({ workspace = "m+1" }))
bind(super .. " + CONTROL + mouse_up", dsp.focus({ workspace = "m-1" }))
bind(super .. " + CONTROL + mouse_down", dsp.focus({ workspace = "m+1" }))

-- Área especial: un espacio oculto que aparece y desaparece encima.
bind(super .. " + S", dsp.workspace.toggle_special())
bind(super .. " + SHIFT + S", dsp.window.move({ workspace = "special" }))
