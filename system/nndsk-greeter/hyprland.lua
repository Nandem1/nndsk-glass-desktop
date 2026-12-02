-- Hyprland mínimo para la pantalla de login de nndsk (usuario greeter).
-- Abre greeter.qml y se cierra cuando Quickshell lanza la sesión del usuario,
-- como espera greetd. Los monitores siguen la distribución del equipo.
local dir = os.getenv("NNDSK_GREETER_DIR") or "/var/lib/nndsk-greeter"

hl.monitor({ output = "", mode = "preferred", position = "auto", scale = "auto" })
local monitors = loadfile(dir .. "/monitors.lua")
if monitors then
    pcall(monitors)
end

hl.config({
    animations = { enabled = false },
    misc = {
        disable_splash_rendering = true,
        disable_hyprland_logo = true,
        disable_autoreload = true,
    },
    ecosystem = {
        no_update_news = true,
        no_donation_nag = true,
    },
})

hl.on("hyprland.start", function()
    hl.exec_cmd("sh -c '. \"" .. dir .. "/greeter.env\"; quickshell --path \"" .. dir
        .. "/shell/greeter.qml\"; [ $? -eq 0 ] || touch \"${NNDSK_GREETER_STATE:-/nonexistent}/failed\"; hyprctl dispatch \"hl.dsp.exit()\"'")
end)
