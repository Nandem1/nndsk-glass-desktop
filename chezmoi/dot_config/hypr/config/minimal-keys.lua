-- Atajos de teclado y ratón del perfil. Los del shell (Spotlight, bloqueo,
-- volumen, multimedia, capturas, paneles y espacios por monitor) están en
-- minimal-shell-binds, minimal-screenshots y minimal-workspaces, que se cargan
-- después y pueden reemplazar alguno de estos.
-- La descripción («Grupo: acción») es lo que muestra la hoja de atajos (Super+F1);
-- sin descripción, el atajo no sale en ella.

local super = "SUPER"
local run = "uwsm app -- " -- las apps se abren como unidades de la sesión
local dsp = hl.dsp

local digit = require("config.minimal-common").digit
local bind = hl.bind

-- Ventanas
bind(super .. " + Q", dsp.window.close(), { description = "Ventanas: Cerrar" })
bind(super .. " + Escape", dsp.exec_cmd("hyprctl kill"), { description = "Ventanas: Forzar el cierre (clic en la ventana)" }) -- elegir una ventana para cerrarla a la fuerza
bind(super .. " + ALT + Space", dsp.window.float({ action = "toggle" }), { description = "Ventanas: Flotante o en mosaico" })
bind(super .. " + F", dsp.window.fullscreen(), { description = "Ventanas: Pantalla completa" })
bind(super .. " + D", dsp.window.fullscreen({ mode = 1 }), { description = "Ventanas: Maximizar" }) -- maximizar, sin ocultar la barra
bind(super .. " + J", dsp.layout("togglesplit"), { description = "Ventanas: Cambiar la división del mosaico" })
bind("ALT + Tab", dsp.window.cycle_next())

-- Foco y movimiento con flechas
local arrows = { Left = "l", Right = "r", Up = "u", Down = "d" }
local directions = { l = "left", r = "right", u = "up", d = "down" }
for key, short in pairs(arrows) do
    bind(super .. " + " .. key, dsp.focus({ direction = directions[short] }), { description = "Ventanas: Mover el foco" })
    bind(super .. " + SHIFT + " .. key, dsp.window.move({ direction = short }), { description = "Ventanas: Mover la ventana" })
end

-- Mover la ventana a otro monitor o espacio
bind(super .. " + SHIFT + mouse_up", dsp.window.move({ monitor = "-1" }), { description = "Monitores: Llevar la ventana al monitor de al lado" })
bind(super .. " + SHIFT + mouse_down", dsp.window.move({ monitor = "+1" }), { description = "Monitores: Llevar la ventana al monitor de al lado" })
bind(super .. " + CONTROL + SHIFT + Right", dsp.window.move({ workspace = "m+1" }), { description = "Espacios: Llevar la ventana al espacio de al lado" })
bind(super .. " + CONTROL + SHIFT + Left", dsp.window.move({ workspace = "m-1" }), { description = "Espacios: Llevar la ventana al espacio de al lado" })
bind(super .. " + CONTROL + SHIFT + mouse_up", dsp.window.move({ workspace = "m-1" }))
bind(super .. " + CONTROL + SHIFT + mouse_down", dsp.window.move({ workspace = "m+1" }))
for n = 1, 5 do
    -- Con Super+Control+Shift la ventana se va y la sigues; con Super+Alt+Shift, se va sola.
    bind(super .. " + SHIFT + CONTROL + " .. digit(n), dsp.window.move({ workspace = "m~" .. n }), { description = "Espacios: Llevar la ventana a un espacio e ir con ella" })
    bind(super .. " + SHIFT + ALT + " .. digit(n), dsp.window.move({ workspace = "m~" .. n, follow = false }))
end

-- Arrastrar y cambiar el tamaño con el ratón
bind(super .. " + mouse:272", dsp.window.drag(), { description = "Ventanas: Mover con el ratón" })
bind(super .. " + mouse:273", dsp.window.resize(), { description = "Ventanas: Cambiar el tamaño con el ratón" })

-- Lupa: acerca o aleja la pantalla en pasos de 0,3, entre 1 y 3 aumentos.
local function zoom(step)
    return function()
        local factor = hl.get_config("cursor:zoom_factor") + step
        hl.config({ cursor = { zoom_factor = math.max(1.0, math.min(3.0, factor)) } })
    end
end
for _, key in ipairs({ "Minus", "code:82" }) do -- "-" y el "-" del teclado numérico
    bind(super .. " + " .. key, zoom(-0.3), { repeating = true, description = "Pantalla: Alejar la lupa" })
end
for _, key in ipairs({ "Plus", "code:86" }) do
    bind(super .. " + " .. key, zoom(0.3), { repeating = true, description = "Pantalla: Acercar la lupa" })
end

-- Aplicaciones (los comandos están en minimal-apps)
local apps = {
    { super .. " + Return", TERMINAL, "Terminal" },
    { super .. " + E", FILE_MANAGER, "Archivos" },
    { super .. " + T", EDITOR, "Editor de texto" },
    { super .. " + C", CALCULATOR, "Calculadora" },
    { "XF86Calculator", CALCULATOR },
    { super .. " + W", BROWSER, "Navegador" },
    { "CONTROL + SHIFT + Escape", TERMINAL .. " -e btop", "Monitor del sistema" },
}
for _, app in ipairs(apps) do
    bind(app[1], dsp.exec_cmd(run .. app[2]), app[3] and { description = "Aplicaciones: " .. app[3] } or {})
end
bind(super .. " + P", dsp.exec_cmd("hyprpicker -a -n"), { description = "Aplicaciones: Cuentagotas (copia el color)" }) -- cuentagotas: copia el color bajo el cursor

-- Espacios de trabajo
for n = 1, 5 do
    bind(super .. " + ALT + " .. digit(n), dsp.focus({ workspace = n })) -- espacio n global
    bind(super .. " + CONTROL + " .. digit(n), dsp.focus({ workspace = "m~" .. n })) -- espacio n de este monitor
end
bind(super .. " + CONTROL + Right", dsp.focus({ workspace = "m+1" }), { description = "Espacios: Espacio anterior o siguiente" })
bind(super .. " + CONTROL + Left", dsp.focus({ workspace = "m-1" }), { description = "Espacios: Espacio anterior o siguiente" })
bind(super .. " + CONTROL + Down", dsp.focus({ workspace = "emptym" }), { description = "Espacios: Siguiente espacio vacío" }) -- el siguiente vacío
bind(super .. " + mouse_down", dsp.focus({ workspace = "m-1" }), { description = "Espacios: Espacio anterior o siguiente" })
bind(super .. " + mouse_up", dsp.focus({ workspace = "m+1" }), { description = "Espacios: Espacio anterior o siguiente" })
bind(super .. " + CONTROL + mouse_up", dsp.focus({ workspace = "m-1" }))
bind(super .. " + CONTROL + mouse_down", dsp.focus({ workspace = "m+1" }))

-- Área especial: un espacio oculto que aparece y desaparece encima.
bind(super .. " + S", dsp.workspace.toggle_special(), { description = "Espacios: Mostrar u ocultar el área especial" })
bind(super .. " + SHIFT + S", dsp.window.move({ workspace = "special" }), { description = "Espacios: Llevar la ventana al área especial" })
