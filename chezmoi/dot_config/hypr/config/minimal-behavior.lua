-- Comportamiento general: teclado y ratón, gestos, distribución de ventanas,
-- rendimiento y animaciones. El aspecto (bordes, sombras, esquinas) está en
-- minimal-windows.

hl.config({
    input = {
        accel_profile = "flat", -- el ratón se mueve igual a cualquier velocidad
    },
    dwindle = {
        preserve_split = true, -- una división no cambia de orientación al cambiar el tamaño
    },
    misc = {
        middle_click_paste = false,
        -- Un programa gráfico abierto desde la terminal ocupa el lugar de esta.
        enable_swallow = true,
        swallow_regex = "(kitty|ghostty|[Kk]onsole|Alacritty|gnome-terminal|xfce[0-9]?-terminal)",
        vrr = 3, -- frecuencia variable solo en pantalla completa con juegos y vídeo
    },
    render = {
        direct_scanout = 2, -- envío directo a la pantalla para juegos a pantalla completa
    },
    xwayland = {
        force_zero_scaling = true, -- las apps X11 se ven nítidas con escalado
    },
    ecosystem = {
        no_update_news = true,
        no_donation_nag = true,
    },
})

-- Gestos del panel táctil.
local gestures = {
    { fingers = 4, direction = "horizontal", action = "workspace" },
    { fingers = 3, direction = "down", action = "close" },
    { fingers = 3, direction = "up", action = "fullscreen" },
    { fingers = 3, direction = "left", action = "float" },
}
for _, gesture in ipairs(gestures) do
    hl.gesture(gesture)
end

-- Animaciones: rápidas y sin rebotes llamativos.
local curves = {
    easeOutQuint   = { type = "bezier", points = { { 0.23, 1 }, { 0.32, 1 } } },
    easeInOutCubic = { type = "bezier", points = { { 0.65, 0.05 }, { 0.36, 1 } } },
    linear         = { type = "bezier", points = { { 0, 0 }, { 1, 1 } } },
    almostLinear   = { type = "bezier", points = { { 0.5, 0.5 }, { 0.75, 1 } } },
    quick          = { type = "bezier", points = { { 0.15, 0 }, { 0.1, 1 } } },
    overshoot      = { type = "bezier", points = { { 0.5, 0.9 }, { 0.1, 1.1 } } },
    easy           = { type = "spring", mass = 1, stiffness = 500, dampening = 35 },
    rubber         = { type = "spring", mass = 1, stiffness = 200, dampening = 15 },
}
for name, curve in pairs(curves) do
    hl.curve(name, curve)
end

local animations = {
    { leaf = "global", speed = 3, bezier = "quick" },
    { leaf = "windows", speed = 3, spring = "easy", style = "slide" },
    { leaf = "workspaces", speed = 5, bezier = "quick", style = "slide" },
    { leaf = "specialWorkspaceIn", speed = 2, bezier = "quick", style = "slide top" },
    { leaf = "specialWorkspaceOut", speed = 2, bezier = "quick", style = "slide bottom" },
}
for _, animation in ipairs(animations) do
    animation.enabled = true
    hl.animation(animation)
end
