# Personalizar

El perfil es una base: instala tus programas y ajusta lo que quieras encima.
La regla es simple: **los archivos del perfil se reescriben** cada vez que
ejecutas `nndsk --apply` o actualizas, y **los tuyos nunca se tocan**. Esta guía
dice dónde va cada cosa para que tus cambios sobrevivan.

## Dónde va cada cosa

| Quieres cambiar | Dónde |
| --- | --- |
| Monitores: resolución, posición, escala | `~/.config/hypr/config/local.lua` |
| Apps de los atajos (terminal, navegador…) | `~/.config/hypr/config/local.lua` |
| Atajos, reglas de ventanas, opciones de Hyprland | `~/.config/hypr/config/user.lua` |
| Programas al iniciar sesión | `~/.config/autostart/` o `user.lua` |
| Variables de entorno | `~/.config/uwsm/env` |
| Paleta, espacios por monitor, selector de ventanas, Dock, ventana sola (tamaño y apps que llenan) | `~/.config/chezmoi/chezmoi.toml` |
| Apps fijadas en el Dock | desde el propio Dock y Spotlight |
| Fondo | Super+Shift+W (tus imágenes en `~/Pictures/Wallpapers`) |
| Foto de usuario (bloqueo y login) | `~/.face` |
| Kitty y apps GTK | `~/.config/kitty/kitty.conf`, `~/.config/gtk-4.0/gtk.css` |

Tras editar `local.lua` o `user.lua`, `hyprctl reload` los aplica. Tras editar
`chezmoi.toml`, ejecuta `nndsk --apply`.

### `local.lua`: este equipo

Lo crea el instalador la primera vez, con tus monitores detectados, y nunca lo
sobrescribe. Se carga **antes** de los atajos, así que es el lugar para lo que
los atajos usan:

```lua
hl.monitor({ output = "DP-1", mode = "2560x1440@144", position = "0x0", scale = 1 })

TERMINAL = "alacritty"          -- Super+Enter
BROWSER  = "firefox"            -- Super+W
```

### `user.lua`: lo tuyo gana

No existe hasta que lo creas. Se carga **al final**, así que lo que pongas aquí
reemplaza al perfil:

```lua
-- Un atajo nuevo y uno del perfil cambiado. Con descripción («Grupo: acción»)
-- salen en la hoja de atajos (Super+F1); sin ella, no.
hl.bind("SUPER + B", hl.dsp.exec_cmd("uwsm app -- obsidian"), { description = "Aplicaciones: Notas" })
hl.unbind("SUPER + Space")
hl.bind("SUPER + Space", hl.dsp.exec_cmd("uwsm app -- fuzzel"), { description = "Escritorio: Lanzador" })

-- Una regla de ventana
hl.window_rule({ match = { class = "^(org.gnome.Calendar)$" }, float = true })

-- Una opción de Hyprland
hl.config({ general = { gaps_out = 12 } })

-- Un programa al iniciar sesión
hl.on("hyprland.start", function()
    hl.exec_cmd("uwsm app -- syncthing serve --no-browser")
end)
```

Abre las apps con `uwsm app --` delante: así cada una es su propia unidad de la
sesión y reiniciar el shell no la cierra. Si `local.lua` o `user.lua` tienen un
error, `nndsk --apply` lo detecta y no aplica nada.

### `chezmoi.toml`: la paleta y el resto de los valores del perfil

Los valores del perfil están en
[`chezmoi/.chezmoidata.toml`](../chezmoi/.chezmoidata.toml). Para cambiar
alguno, cópialo en `~/.config/chezmoi/chezmoi.toml` bajo `[data...]`: solo esa
clave cambia, el resto sigue los valores del perfil.

```toml
[data.graphite.colors]
accent = "#9AA7C7"        # color de acento del shell y de las apps GTK

[data.workspaces]
perMonitor = 4            # espacios por monitor (Super+1…4)

[data.switcher]
modifier = "SUPER"        # Super+Tab en vez de Alt+Tab

[data.graphite.geometry]
loneWindowSize = [0.80, 0.92]   # ventana sola: [ancho, alto] del área útil; [1, 1] la llena

[data.windows]
fill = ["zen", "firefox", "code", "mpv", "org.gnome.nautilus"]   # apps que, solas, llenan el espacio

[data.dock]
iconSize = 44
style = "plates"          # iconos sobre una placa, como en macOS
magnification = 1.6       # lupa al pasar el puntero (1 la desactiva; por defecto 1.5)
```

Después, `nndsk --apply`. Las apps fijadas en el Dock se gestionan desde el
propio Dock (clic derecho: «Mantener en el Dock» o «Quitar del Dock») y
arrastrando una app desde Spotlight; se guardan en `~/.local/state/nndsk/dock.json`.
Las apps abiertas hace poco, que encabezan la vista de apps (Super+G), están en
`~/.local/state/nndsk/recent-apps.json`; borrarlo vacía esa fila.

## Rendimiento

Quickshell arranca con el backend Vulkan de Qt cuando el equipo tiene una GPU AMD, Intel o NVIDIA con su controlador (unos 45 MB menos de RAM), y con OpenGL si no. Para forzar uno, añade `Environment=NNDSK_RHI=opengl` (o `vulkan`) a la unidad con `systemctl --user edit minimal-desktop-quickshell.service`. Si Vulkan falló una vez, `nndsk doctor` lo dice y `rm ~/.local/state/nndsk/no-vulkan` vuelve a intentarlo. Los detalles y las mediciones están en [CAMBIOS.md](historia/CAMBIOS.md#rendimiento-del-shell-1-de-diciembre-de-2026).

## Archivos del perfil

Estos se reescriben al aplicar el perfil. No los edites: cambia sus valores con
las vías de arriba.

- `~/.config/hypr/hyprland.lua`, `config/minimal-*.lua` y `config/monitors.lua`
- `~/.config/hypr/hypridle.conf` y `hyprlock.conf`
- `~/.config/quickshell/minimal-desktop/`
- `~/.config/kitty/nndsk-graphite.conf`, `~/.config/gtk-*/nndsk-*.css`
- `~/.config/systemd/user/minimal-desktop-quickshell.service`, `nndsk-clipboard.service` y `nndsk-tray.service`
- `~/.local/bin/nndsk-screenshot`
- el tema de iconos `~/.local/share/icons/Nndsk-Graphite`

En `kitty.conf` y `gtk.css`, que son tuyos, el perfil solo añade una línea que
importa su tema. `hyprpaper.conf` también es tuyo: el selector de fondos lo
reescribe al elegir un fondo.

Si algo se rompe, [RECOVERY.md](RECOVERY.md) explica cómo volver atrás.
