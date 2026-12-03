# Hoja de ruta

Objetivo: un escritorio propio sobre CachyOS, sobrio, minimalista, con vidrio en las superficies flotantes e inspirado en macOS. Cuando sea el sistema ideal del usuario, se publicará en GitHub como un instalador en Go que deja el equipo configurado a partir de una instalación limpia de CachyOS. La fuente de verdad técnica sigue siendo la especificación del proyecto. Este documento ordena lo que falta. Acordado con el usuario el 29 de noviembre de 2026.

## Estado por fases de la especificación

| Fase | Estado |
| --- | --- |
| 0. Inventario y baseline | Hecho ([historia/BASELINE.md](historia/BASELINE.md)) |
| 1. Repositorio, chezmoi y recuperación | Hecho. Recuperación desde TTY probada en un incidente real ([CAMBIOS.md](historia/CAMBIOS.md#incidente-con-hyprglass-29-de-noviembre-de-2026)) |
| 2. Shell mínimo en Quickshell | Hecho |
| 3. Migración desde Noctalia | Hecho. Un solo shell y un solo dueño de notificaciones. Pruebas manuales confirmadas por el usuario ([historia/MIGRATION.md](historia/MIGRATION.md)) |
| 4. Pulido macOS minimal | Hecho. HyprGlass en las superficies flotantes. Monitor de CPU, GPU y RAM, menú de sesión, portapapeles, fondos, centro de control, centro de notificaciones, espacios por monitor, selector de ventanas, menús de bandeja de vidrio y Dock |
| 5. Rendimiento, documentación y restauración | Rendimiento medido y aceptado por el usuario ([historia/BASELINE.md](historia/BASELINE.md#medición-con-el-perfil-nndsk-30-de-noviembre-de-2026)); la memoria del shell se revisará tras un arranque limpio como seguimiento. Prueba en máquina virtual superada el 30 de noviembre de 2026 (ver abajo). Falta la publicación |

Fuera de alcance por decisión del usuario: el control de brillo, que se ajusta desde el monitor, y el selector de emoji, que no usa.

## Orden acordado

1. **Terminar el escritorio actual.** El menú de sesión, el portapapeles, el selector de fondos, el centro de control y el centro de notificaciones ya están hechos. Después, de forma iterativa: centro de control y ajustes, según el uso diario. Luego, medir el rendimiento frente al baseline de Noctalia, incluido el costo de HyprGlass a 144 Hz.
2. **Hacer que el perfil sea dueño de toda la configuración.** Hecho para Hyprland: el perfil escribe `hyprland.lua` y todos sus módulos, y la distribución de monitores va en `config/local.lua` (ver [PROFILE.md](PROFILE.md#configuración-completa-de-hyprland)). También hecho: el manifiesto completo de paquetes (`packages/required.txt`, `apps.txt`, `optional.txt` y `build.txt`), la configuración del login (`system/etc/greetd/config.toml`) y la instalación desde cero en [INSTALL.md](INSTALL.md). La fuente de la interfaz es Noto Sans, elegida por el usuario: `[graphite.font] family` en `.chezmoidata.toml`.
3. **Congelar la referencia de comportamiento.** Hecho: `tests/rehearse-install` describe el comportamiento esperado (vista previa, respaldo, idempotencia, restauración, conflictos y fallo parcial). El instalador en Python lo cumplió primero y el de Go después.
4. **Instalador en Go.** Hecho: `installer/` compila el ejecutable `nndsk`, que reemplazó al `install-nndsk` en Python el 30 de noviembre de 2026. Tiene el mismo núcleo y formato de respaldo, pasa las 15 pruebas del ensayo, incluye pruebas unitarias y una interfaz Bubble Tea y Lip Gloss con la paleta graphite. **Instalar todo** pide la contraseña una sola vez. También `nndsk doctor` y un paquete local (`packaging/PKGBUILD`, con un hook de pacman que recuerda ejecutar `doctor` tras actualizar Qt, Hyprland o Quickshell).
5. **Prueba de extremo a extremo. Hecha el 30 de noviembre de 2026.** En una máquina virtual (QEMU/KVM, UEFI, virtio-gpu con 3D) con CachyOS «No Desktop», `./nndsk` → «Instalar todo» dejó el escritorio completo en 4:51, sin errores, y el login y el escritorio se vieron como en el equipo principal. La primera pasada encontró y corrigió: la interfaz no abría sin `chezmoi`, Quickshell sin recompilar, Nautilus claro (tema GTK y `prefer-dark` propios), símbolos de la consola Linux y el fondo por defecto. La máquina virtual `nndsk-prueba` tiene la instantánea «cachyos-limpio» para repetirla (`virsh snapshot-revert nndsk-prueba cachyos-limpio`).
6. **Publicación. Hecha el 30 de noviembre de 2026.** Licencia **MIT**, tras reescribir desde cero los 11 módulos de Hyprland que venían de la plantilla de CachyOS (GPL-1.0-only). Repositorio público [Nandem1/nndsk-glass-desktop](https://github.com/Nandem1/nndsk-glass-desktop), con historial nuevo desde `v1.0`. Cada etiqueta `v*` publica el paquete de pacman en GitHub Releases (instalación en tres órdenes y `nndsk update`), y cada cambio pasa gofmt, vet, las pruebas y la prueba de la bandeja de X11 con Xvfb.

## Reglas de trabajo que se mantienen

- Pasos pequeños, con commits y con el diff a la vista antes de tocar la sesión real.
- Todo lo que cargue código en el compositor (plugins, cambios de arranque, reglas) se prueba antes en un Hyprland anidado en HDMI-A-1, sin quitar el foco, con `HYPRLAND_NO_SD_VARS=1` para que no cambie el entorno de systemd de la sesión real, y avisando antes al usuario (la ventana de prueba mueve el cursor).
- En las pruebas no se deja una contraseña de sudo sin responder: `pam_faillock` cuenta cada pregunta abandonada como intento fallido. Lo que se pueda probar sin pantalla, con Xvfb.
- Antes de dar algo por hecho, se comprueba el resultado, no solo que la configuración sea válida: Hyprland acepta reglas que luego aplica distinto (v1.10).
- Aprobación explícita del usuario antes de cambios de sesión o de efectos en el compositor principal.
- Cada cambio en vivo deja un respaldo y una vuelta atrás que funciona desde una TTY.
