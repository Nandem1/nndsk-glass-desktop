# Recuperación

Qué hacer si algo del perfil falla. Casi todo se arregla desde una consola de
texto (TTY), sin escritorio.

## Entrar a una TTY

Pulsa **Ctrl+Alt+F3** e inicia sesión con tu usuario. Para volver a la pantalla
gráfica, **Ctrl+Alt+F1**. Si `nndsk` está instalado como paquete, el comando es
`nndsk`; si lo compilaste desde el repositorio, `~/Projects/minimal-desktop/nndsk`
(en los ejemplos, `nndsk`).

## El login no aparece o no deja entrar

Si el login gráfico del perfil no arranca (por ejemplo, porque una actualización
de Qt dejó a Quickshell sin recompilar), la pantalla pasa sola al **login de
texto de greetd**: escribes tu usuario y contraseña y entras a una terminal.
Desde ahí, ejecuta `nndsk` y elige «Instalar todo»: recompila lo que falte.
También puedes usar los comandos de abajo.

```bash
nndsk --restore-login
sudo systemctl restart greetd
```

Vuelve al login que había antes de instalar el del perfil (guardado en
`/etc/greetd/config.toml.antes-de-nndsk`) y retira el vigilante
`nndsk-greeter-sync`. Para volver al login del perfil: `nndsk --setup-login`.

## Hyprland no arranca después de actualizarlo

HyprGlass, el plugin del vidrio, se compila para una versión concreta de
Hyprland. Si Hyprland se actualizó y el escritorio no arranca, desactívalo:

```bash
mv ~/.local/lib/nndsk/hyprglass.so ~/.local/lib/nndsk/hyprglass.so.disabled
```

Desde la versión 1.17 el perfil ya no carga HyprGlass si su versión no coincide con la de Hyprland instalado, así que esto solo hace falta en un equipo con una versión anterior. Sin él, las superficies flotantes usan el desenfoque Kawase. Para recuperarlo,
recompílalo con `packages/build-hyprglass` (o `nndsk` → «Instalar todo») y
borra el archivo `.disabled`. `nndsk doctor` avisa cuando no coincide.

## La barra, el Dock o los paneles no aparecen

El shell es Quickshell y debe estar compilado para el Qt instalado. Tras
actualizar Qt, `nndsk doctor` lo indica; «Instalar todo» lo recompila. Para ver
qué pasó:

```bash
systemctl --user status minimal-desktop-quickshell
journalctl --user -b -u minimal-desktop-quickshell --no-pager | tail -40
systemctl --user restart minimal-desktop-quickshell
```

Si el registro dice `Failed to create wl_display`, o la barra aparece pero los
espacios no cambian y Alt+Tab no muestra nada, systemd apunta a una pantalla o a
un Hyprland que ya no existen (por ejemplo, los de un Hyprland de prueba). Desde una terminal
de la sesión, devuélvele la de verdad y reinicia el shell:

```bash
systemctl --user set-environment WAYLAND_DISPLAY="$WAYLAND_DISPLAY" DISPLAY="$DISPLAY" \
    HYPRLAND_INSTANCE_SIGNATURE="$HYPRLAND_INSTANCE_SIGNATURE"
dbus-update-activation-environment WAYLAND_DISPLAY DISPLAY HYPRLAND_INSTANCE_SIGNATURE
systemctl --user reset-failed minimal-desktop-quickshell
systemctl --user restart minimal-desktop-quickshell
```

Para probar algo en un Hyprland anidado sin tocar la sesión, arráncalo con
`HYPRLAND_NO_SD_VARS=1`.

## Deshacer el perfil o la sesión

Cada vez que `nndsk` aplica el perfil o la sesión guarda un respaldo en
`~/.local/state/nndsk-install/respaldo-*`. Desde la interfaz: `nndsk` →
«Restaurar un respaldo». Desde una TTY:

```bash
ls -t ~/.local/state/nndsk-install/          # el más reciente arriba
nndsk --restore ~/.local/state/nndsk-install/respaldo-session-XXXXXX
nndsk --restore ~/.local/state/nndsk-install/respaldo-profile-XXXXXX
```

Restaura primero el de la sesión y después el del perfil; el instalador rechaza
el orden inverso. Si `--restore` se niega porque cambiaste esos archivos después,
el mensaje dice cuál: compáralo con `diff -u` contra la copia en `files/` del
respaldo antes de decidir.

Si la aplicación falla, o se corta con Ctrl+C o al cerrar la terminal, `nndsk`
deshace ese paso solo. Si no puede deshacerlo todo, lo dice («no se pudo restaurar
todo») y muestra la ruta del respaldo. Tras un apagón o un `kill -9` quedan cambios
a medias: vuelve a ejecutar `nndsk` para completarlos, o restaura ese respaldo con
`--restore`. En ese caso no puede saber qué cambiaste tú después, así que guarda lo
que reemplaza en `reemplazados/`, dentro del respaldo.

## Registros

Cada ejecución de la interfaz deja un registro completo en
`~/.local/state/nndsk-install/registro-*.log` (se guardan los últimos diez).
Inclúyelo si informas de un problema.
