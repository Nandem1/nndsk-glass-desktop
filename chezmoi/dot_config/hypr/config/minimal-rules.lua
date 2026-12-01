-- Reglas de ventanas y del espacio de juegos.
-- Referencia: https://wiki.hypr.land/Configuring/Basics/Window-Rules/

local rule = hl.window_rule

-- Juegos: van a un espacio propio, "gaming", a pantalla completa y sin bordes.
local gaming = "name:gaming"
local games = "^(steam_app.*|gamescope)$"
hl.workspace_rule({ workspace = gaming, default = true })

rule({ match = { content = "game" }, workspace = gaming })
rule({ match = { class = games }, workspace = gaming })
rule({ match = { xdg_tag = "^(.*game.*)$" }, workspace = gaming,
    content = "game", fullscreen_state = 2, sync_fullscreen = true })
-- La ventana del juego (en mosaico) a pantalla completa. Solo las no flotantes:
-- los menús, avisos y textos de ayuda de Wine son flotantes, comparten clase y
-- título con el juego y se estirarían al tamaño del monitor.
rule({
    match = { class = games, title = "^(.+)$", initial_title = "negative:^(.*\\\\home\\\\.*)$", float = false },
    content = "game", decorate = false, fullscreen_state = 2, sync_fullscreen = true,
    size = { "monitor_w", "monitor_h" },
})
-- Las ventanas sin título de un juego (lanzadores, avisos) flotan donde las
-- pone la app: centrarlas movía al medio del monitor los textos de ayuda.
rule({
    match = { class = "^(steam_app.*)$", initial_title = "^$" },
    workspace = gaming, float = true, fullscreen = false, fullscreen_state = 0,
})
rule({ match = { class = "^(steam)$", title = "^(Friends List)$" }, float = true })
rule({ match = { class = "^(steam)$", title = "^(Launching\\.{3})$" }, workspace = gaming, float = true, center = true })

-- Imagen en imagen: pequeña, fija en todos los espacios y con su proporción.
rule({
    match = { title = "^([Pp]icture[-\\s]?[Ii]n[-\\s]?[Pp]icture)(.*)$" },
    float = true, pin = true, keep_aspect_ratio = true,
    size = { "max(monitor_w, monitor_h)*0.25", "min(monitor_w, monitor_h)*0.25" },
})

-- Ventanas que flotan: utilidades, calculadoras, lanzadores y programas de Windows.
rule({ match = { float = true }, persistent_size = true })
rule({ match = { class = "^(.*[Cc]alc.*)$" }, float = true,
    size = { "max(monitor_w, monitor_h)*0.17", "min(monitor_w, monitor_h)*0.43" } })
rule({ match = { class = "^(.*[Ll]auncher.*)$" }, float = true })
-- Programas de Windows fuera de Steam: sus ventanas flotantes (diálogos,
-- menús) quedan donde las pone Wine, sin pantalla completa.
rule({ match = { class = "^(.*\\.exe)$", float = true }, fullscreen_state = 0 })

local floating = {
    { class = "^(kvantummanager|qt[56]ct|nwg-look)$" },
    { class = "^(org.pulseaudio.pavucontrol|blueman-manager|nm-applet|nm-connection-editor)$" },
    { title = "^(Winetricks.*|Protontricks.*)$" },
    -- Diálogos: abrir, guardar, autenticación, selector de pantalla…
    { title = "^(Open|Authentication Required|Add Folder to Workspace|Choose Files|Save As|Confirm to replace files|File Operation Progress)$" },
    { initial_title = "^(Open File)$" },
    { title = "^(File Upload|Choose wallpaper|Library)(.*)$" },
    { class = "^([Xx]dg-desktop-portal-gtk)$" },
    { class = "^(hyprland-share-picker)$" },
    { class = "^(.*dialog.*)$" },
    { title = "^(.*dialog.*)$" },
}
for _, match in ipairs(floating) do
    rule({ match = match, float = true })
end

-- Las apps no pueden maximizarse solas: el tamaño lo decide el mosaico.
rule({ name = "suppress-maximize-events", match = { class = ".*" }, suppress_event = "maximize" })

-- Arrastrar en apps X11: las ventanas fantasma (sin clase ni título) que
-- algunas crean al arrastrar no deben robar el foco.
rule({
    name = "fix-xwayland-drags",
    match = { class = "^$", title = "^$", xwayland = true, float = true, fullscreen = false, pin = false },
    no_focus = true,
})
