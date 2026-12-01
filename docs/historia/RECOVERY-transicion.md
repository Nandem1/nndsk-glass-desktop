# Recuperación del perfil nndsk

Noctalia sigue a cargo de la sesión habitual. El lanzador de prueba usa la unidad transitoria de usuario `nndsk-launcher-preview.service` y un atajo de Hyprland en memoria. Seguía activo el 29 de noviembre a las 20:10, con el ejecutable temporal de `/tmp` y Kawase. Desaparece al cerrar la sesión. El login sigue a cargo de greetd con Noctalia Greeter.

El cambio de sesión y su vuelta atrás, incluida la restauración desde una TTY, están en [MIGRATION.md](MIGRATION.md). Los respaldos de `nndsk` quedan en `~/.local/state/nndsk-install/respaldo-profile-*` y `respaldo-session-*`. Restaura primero el de sesión.

## Volver al lanzador de Noctalia

Desde Kitty, que se abre con Super+Enter:

```bash
systemctl --user stop nndsk-launcher-preview.service
hyprctl reload
hyprctl configerrors
```

La recarga vuelve a leer el atajo de Super+Espacio desde `~/.config/hypr/config/binds.lua`. Para verificarlo, pulsa el atajo y comprueba que aparece el lanzador de Noctalia. Si la unidad de prueba ya se cerró, basta con la recarga.

## Recuperar Hyprland desde una TTY

En este equipo la sesión gráfica se inició en TTY1. Si el escritorio no responde, cambia a otra consola con Ctrl+Alt+F3 e inicia sesión como tu usuario habitual. Usa `hyprctl instances` para localizar la instancia existente. Desde la TTY, indica su firma con `hyprctl -i <firma> reload` y comprueba `hyprctl -i <firma> configerrors`. Vuelve a la sesión gráfica con Alt+F1. Verifica la TTY real si aplicas el perfil en otro equipo.

Si el error empezó al cargar la decoración, restaura el archivo de entrada desde el respaldo indicado abajo y recarga. Si hay ediciones posteriores, revisa el diff y retira solo la línea `require("config.minimal-windows")` para recuperar la decoración anterior.

## Respaldos de los cambios en este equipo

Los originales se guardaron bajo `~/.local/state`. Antes de restaurar un archivo completo, compáralo con el actual usando `diff -u` y conserva tus cambios posteriores.

| Ajuste | Respaldo original | Destino |
| --- | --- | --- |
| Decoración de Hyprland | `minimal-desktop.A78BrT/hyprland.lua` | `~/.config/hypr/hyprland.lua` |
| Super+E | `minimal-files.7uziD8/variables.lua` | `~/.config/hypr/config/variables.lua` |
| Asociación de carpetas | `minimal-files.7uziD8/mimeapps.list` | `~/.config/mimeapps.list` |
| Estilo de Nautilus | `minimal-gtk.ZP3GMM/gtk.css` | `~/.config/gtk-4.0/gtk.css` |
| Estilo de Kitty | `minimal-kitty.yjyKkR/kitty.conf` | `~/.config/kitty/kitty.conf` |
| Ajuste compartido de fondo de Kitty | `minimal-palette.Sk7anY/nndsk-graphite.conf` | `~/.config/kitty/nndsk-graphite.conf` |

Tras restaurar Lua, recarga Hyprland. Tras restaurar GTK o Kitty, abre una ventana nueva de la aplicación correspondiente. Los valores anteriores de iconos y zoom pueden recuperarse con estos comandos:

```bash
gsettings set org.gnome.desktop.interface icon-theme Adwaita
gsettings set org.gnome.nautilus.list-view default-zoom-level medium
```

## Ensayo controlado

Se probó en un destino temporal separado del directorio personal. Chezmoi mostró el diff de un archivo de Kitty con contenido de prueba, aplicó el perfil y dejó el diff vacío. Después se restauró el original desde una copia y `cmp` verificó que coincidían byte por byte.

Este ensayo cubre diffs, aplicación y restauración de un archivo no crítico. También se ensayaron `nndsk --apply` y `--restore` con archivos existentes, enlaces simbólicos, cambios posteriores y un error parcial. Quedan por probar la recuperación desde una TTY real y la instalación completa en otro usuario. El cambio de shell se hará después de validar sus funciones y recibir aprobación explícita.

## Volver al login anterior

Si el login del perfil no aparece o no deja entrar, desde una TTY (Ctrl+Alt+F3) con tu usuario:

```bash
nndsk --restore-login        # o ~/Projects/minimal-desktop/nndsk --restore-login
sudo systemctl restart greetd
```

Retira también el vigilante `nndsk-greeter-sync`. Restaura `/etc/greetd/config.toml.antes-de-nndsk` o, si no existe, la configuración de Noctalia Greeter (`system/etc/greetd/config-noctalia.toml`). Noctalia Greeter sigue instalado. Si el bloqueo de Quickshell fallara con la sesión bloqueada, Hyprland la mantiene bloqueada: desde una TTY, `hyprlock --immediate` con la variable `HYPRLAND_INSTANCE_SIGNATURE` de la sesión permite desbloquearla.
