# Migración de Noctalia al perfil nndsk

Esta guía cambia el shell de la sesión habitual. **Requiere aprobación explícita del usuario antes de ejecutarse.** El greeter (greetd con Noctalia Greeter), PipeWire y los portales no cambian. HyprGlass no se activa aquí.

## Qué cambia

Desde el 30 de noviembre de 2026, `nndsk --apply` escribe la configuración completa de Hyprland sin Noctalia, y `nndsk --activate` solo habilita las unidades de usuario de `graphical-session.target`. Las notas siguientes describen la migración original, en la que `--activate` también editaba `autostart.lua` y `hyprland.lua`:

| Función | Antes (Noctalia) | Después |
| --- | --- | --- |
| Barra, lanzador, volumen, bandeja | Noctalia | `minimal-desktop-quickshell.service` |
| Notificaciones (`org.freedesktop.Notifications`) | Noctalia | Quickshell. La unidad no arranca si el nombre ya tiene dueño |
| Agente polkit | Noctalia | `hyprpolkitagent.service` |
| Fondo | Noctalia | `hyprpaper.service` |
| Bloqueo antes de suspender | Noctalia, con un inhibidor de tipo delay | `hypridle.service`, que llama a hyprlock |

Ejecuta `./nndsk --preview-session` para ver el diff exacto.

## Paso 1. Paquetes y Quickshell (requiere elevación)

Un solo bloque de comandos con `sudo`. No cambia la sesión en curso:

```bash
cd ~/Projects/minimal-desktop
sudo pacman -S --needed chezmoi hypridle hyprlock hyprpaper hyprpolkitagent playerctl
sudo pacman -S --needed --asdeps cli11 cmake ninja vulkan-headers cpptrace qt6-wayland
packages/rebuild-quickshell            # como usuario. Imprime la ruta del paquete
sudo pacman -U /ruta/impresa/quickshell-0.3.2-1.2-x86_64.pkg.tar.zst
./nndsk --preview              # debe decir: Quickshell compilado para Qt 6.12.1
```

Si los repositorios ya publicaron un Quickshell recompilado para el Qt instalado, basta con `sudo pacman -S quickshell` y `--preview` lo confirmará. Arch no habilita unidades de usuario al instalar paquetes. Compruébalo con `systemctl --user is-enabled hypridle hyprpaper hyprpolkitagent`: deben seguir deshabilitadas. Las herramientas de compilación quedan como dependencias huérfanas y se pueden retirar después con `sudo pacman -Rns cli11 cmake ninja vulkan-headers`.

## Paso 2. Archivos del perfil

```bash
./nndsk --apply
```

En este equipo solo crea archivos nuevos e inertes, porque las entradas y las preferencias ya están integradas. Guarda la ruta de `Respaldo:`.

## Paso 3. Activación (con aprobación)

```bash
systemctl --user stop nndsk-launcher-preview.service   # lanzador temporal con ejecutable en /tmp
./nndsk --activate
```

Anota la línea `Para volver a Noctalia: ... --restore ...`. **Cierra la sesión enseguida** desde Kitty con `loginctl terminate-session "$XDG_SESSION_ID"` y entra de nuevo desde el greeter. Hyprland recarga `hyprland.lua` al escribirlo, así que los atajos nuevos quedan activos mientras Noctalia sigue en pantalla. No uses Super+L en ese intervalo: hypridle aún no está en marcha.

## Paso 4. Verificación tras iniciar la nueva sesión

```bash
pgrep -x noctalia || echo "Noctalia no está activo"
busctl --user status org.freedesktop.Notifications | grep -E '^(PID|Comm)='   # quickshell
systemctl --user is-active minimal-desktop-quickshell hyprpolkitagent hyprpaper hypridle
journalctl --user -b -u minimal-desktop-quickshell --no-pager | grep -iE 'warn|error|built against'
hyprctl configerrors
```

Pruebas manuales, en este orden:

1. **Autenticación polkit:** `pkexec true` debe abrir el diálogo de hyprpolkitagent y aceptar la contraseña.
2. **Bloqueo:** Super+L bloquea ambos monitores. Desbloquear con la contraseña real (PAM de hyprlock).
3. **Suspensión:** `systemctl suspend`. Al reanudar, la pantalla debe estar bloqueada y ambos monitores con imagen.
4. **Fondo** en HDMI-A-1 y DP-3.
5. **Bandeja:** iconos y menús de una aplicación real, por ejemplo Steam.
6. **Atajos físicos:** Super+Espacio, Super+Enter, Super+E, Print, Super+Print, volumen, silencio y multimedia con un reproductor MPRIS.
7. **Notificaciones:** `notify-send prueba "una sola tarjeta"` muestra una tarjeta del perfil y ninguna de Noctalia.

## Vuelta atrás

### Desde la sesión gráfica

```bash
cd ~/Projects/minimal-desktop
./nndsk --restore ~/.local/state/nndsk-install/respaldo-session-XXXXXX
loginctl terminate-session "$XDG_SESSION_ID"
```

Al volver a entrar, Noctalia arranca desde `autostart.lua` y las cuatro unidades ya no están habilitadas. La restauración ejecuta `systemctl --user daemon-reload`.

### Desde una TTY

Si la sesión no muestra imagen o no responde, cambia a otra consola con Ctrl+Alt+F3 e inicia sesión con tu usuario. La restauración de la etapa de sesión no necesita chezmoi, D-Bus de sesión ni gráficos:

```bash
~/Projects/minimal-desktop/nndsk --restore ~/.local/state/nndsk-install/respaldo-session-XXXXXX
loginctl terminate-session <id-de-la-sesión-gráfica>   # loginctl list-sessions
```

Vuelve al greeter con Alt+F1 e inicia sesión. Si `--restore` se niega por cambios posteriores, el mensaje nombra el archivo. Compara con `diff -u` contra la copia en `files/` del respaldo antes de decidir.

Restaura primero el respaldo de sesión y después, si quieres, el del perfil. El instalador rechaza el orden inverso.

## Estado de los ensayos

En un destino temporal, `tests/rehearse-install` verificó la activación, una segunda activación sin cambios y la vuelta atrás byte a byte.

El 29 de noviembre de 2026 se completaron los pasos 1 a 3 en el equipo de prueba, con Quickshell 0.3.2-1.2 recompilado para Qt 6.12.1. Antes de activar, el Quickshell instalado cargó el perfil sin errores de QML. Tras cerrar sesión y volver a entrar:

- Noctalia no está activo. Quickshell es el único dueño de `org.freedesktop.Notifications` y corre en una sola instancia.
- `minimal-desktop-quickshell`, `hyprpolkitagent`, `hyprpaper` y `hypridle` están activos.
- El registro de Quickshell no muestra el aviso de Qt ni errores, y `hyprctl configerrors` está vacío.
- Hay una barra y un fondo en cada monitor. Super+Espacio abre el lanzador del perfil. El usuario aprobó el resultado visual.

Quedan por probar las comprobaciones manuales del paso 4, un reinicio completo y la vuelta atrás desde la TTY.
