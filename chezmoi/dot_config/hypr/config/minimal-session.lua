-- Lo que se ejecuta al arrancar Hyprland. Los servicios del perfil (shell,
-- portapapeles, polkit, fondo, inactividad) los arranca systemd con UWSM;
-- las variables de entorno van en ~/.config/uwsm/env.

hl.on("hyprland.start", function()
    -- Que los servicios de systemd y D-Bus vean el entorno gráfico.
    hl.exec_cmd("dbus-update-activation-environment --systemd --all")
    -- Permite a las herramientas gráficas que corren como root (por ejemplo,
    -- un editor de particiones) mostrarse en XWayland.
    hl.exec_cmd("xhost +SI:localuser:root")
end)
