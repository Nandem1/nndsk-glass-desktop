---
name: prueba-anidada
description: Cómo probar el escritorio en un Hyprland anidado sin dañar la sesión real. Úsala antes de abrir cualquier Hyprland o Quickshell de prueba.
---

# Prueba anidada

1. **Avisa antes de abrir la ventana:** puede mover el cursor. Pregunta en qué monitor, o usa
   el que no esté en uso. Nunca durante un juego.
2. **`HYPRLAND_NO_SD_VARS=1` siempre.** Sin eso, el Hyprland anidado cambia el entorno de
   systemd del usuario y el shell real deja de funcionar. Compara antes y después:
   `systemctl --user show-environment | grep HYPRLAND_INSTANCE_SIGNATURE`.
3. `HOME` y `XDG_*` propios en un directorio temporal, y el shell dentro de
   `dbus-run-session`. `scripts/measure-shell` es el ejemplo completo. Al probar el shell, también
   `XDG_RUNTIME_DIR` propio (con `WAYLAND_DISPLAY` como ruta absoluta y un enlace a `hypr`) y un
   D-Bus sin servicios: si no, arrancan portales y gvfs sobre los de la sesión real.
4. Arranca con `start-hyprland -- --config …`, 1920x1080, escala 1, `no_initial_focus = true`
   y un `timeout`.
5. Las notificaciones aisladas necesitan `NNDSK_NOTIFICATIONS=1`.
6. El login se prueba contra `tests/fake-greetd`, nunca contra el greetd real.
7. Captura con `grim` dentro de la sesión anidada y recorta con `ffmpeg`.
8. Cierra solo los PID que abriste; nunca `pkill` por nombre.

## Trampas de las pruebas
- Un proceso en segundo plano de un shell no interactivo ignora SIGINT. Para probar cortes, usa
  SIGHUP o SIGTERM.
- zsh no separa las variables sin comillas en argumentos, y expande los globs: entre comillas.
- Nada de `sudo` sin `-n`.
