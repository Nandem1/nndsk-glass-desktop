-- Lo que se ejecuta al arrancar Hyprland. Los servicios del perfil (shell,
-- portapapeles, polkit, fondo, inactividad) los arranca systemd con UWSM;
-- las variables de entorno van en ~/.config/uwsm/env.

hl.on("hyprland.start", function()
    -- Que systemd y D-Bus sepan en qué pantalla está la sesión (WAYLAND_DISPLAY,
    -- DISPLAY y las variables de Hyprland), para los servicios y las apps que
    -- arrancan. Solo lo esencial, nunca todo el entorno: un Hyprland de prueba
    -- (anidado) que exportara el suyo dejaría la sesión real apuntando a una
    -- pantalla que desaparece. HYPRLAND_NO_SD_VARS=1, la misma convención que
    -- usa Hyprland, lo desactiva.
    if not os.getenv("HYPRLAND_NO_SD_VARS") then
        hl.exec_cmd("uwsm finalize 2>/dev/null || dbus-update-activation-environment --systemd "
            .. "WAYLAND_DISPLAY DISPLAY XDG_CURRENT_DESKTOP HYPRLAND_INSTANCE_SIGNATURE")
    end
    -- Permite a las herramientas gráficas que corren como root (por ejemplo,
    -- un editor de particiones) mostrarse en XWayland.
    hl.exec_cmd("xhost +SI:localuser:root")
end)
