# nndsk glass desktop

Un escritorio sobrio e inspirado en macOS para **CachyOS**: Hyprland con una
paleta graphite, vidrio solo en las superficies flotantes y un shell escrito
desde cero en Quickshell. Un instalador lleva un CachyOS *No Desktop* al
escritorio completo.

[English](README.md)

![CachyOS Hello solo en el escritorio, como tarjeta centrada sobre el fondo, con la barra y el Dock](docs/capturas/escritorio.png)

| Una ventana sola, como tarjeta | Spotlight sobre dos apps en mosaico |
| --- | --- |
| ![Nautilus solo, como tarjeta centrada](docs/capturas/nautilus.png) | ![Spotlight buscando aplicaciones sobre Nautilus y Kitty en mosaico](docs/capturas/spotlight.png) |

## Qué incluye

- **Shell** (Quickshell/QML): barra superior con espacios de trabajo, CPU, GPU y
  RAM, bandeja, volumen y hora; un Dock con apps fijadas; Spotlight; todas las apps en cuadrícula; centro de
  control con lo que suena; notificaciones con historial; selector de ventanas; historial del
  portapapeles; selector de fondos; menú de sesión.
- **Iconos de bandeja de Wine y apps antiguas** (Battle.net, launchers de juegos) en la barra, junto a Steam y Discord, con `nndsk tray`, el puente propio del perfil entre XEmbed y StatusNotifierItem.
- **Bloqueo y login** con el mismo diseño: fondo desenfocado, hora, avatar y
  contraseña. El login funciona sobre greetd y se mantiene al día con tu fondo y
  tu tema.
- **Vidrio** en las superficies flotantes con
  [HyprGlass](https://github.com/hyprnux/hyprglass) y, si no está, el
  desenfoque Kawase de Hyprland.
- **La ventana sola como tarjeta**: sola en un espacio, una app se ve como tarjeta centrada con el fondo alrededor, y los navegadores, editores y reproductores de video llenan la pantalla; Super+M lo cambia para cualquier ventana.
- **Graphite en todo**: bordes y sombras de Hyprland, apps GTK 3 y 4 (Nautilus,
  oscuro por defecto), Kitty e iconos de carpeta, con una sola paleta en
  `chezmoi/.chezmoidata.toml`.
- **Instalador** (`nndsk`, en Go): paquetes, Quickshell recompilado para el Qt
  instalado, HyprGlass compilado para el Hyprland instalado, perfil, sesión y
  login, con progreso, registro completo, respaldos y restauración.
  `nndsk doctor` revisa el sistema tras las actualizaciones.

## Instalación

Parte de un CachyOS recién instalado con **No Desktop**, con tu usuario en la
consola de texto y conexión a internet.

```bash
curl -LO https://github.com/Nandem1/nndsk-glass-desktop/releases/latest/download/nndsk-x86_64.pkg.tar.zst
sudo pacman -U nndsk-x86_64.pkg.tar.zst
nndsk
```

Elige **Instalar todo**. Pide tu contraseña una vez, actualiza el sistema,
instala todo (unos cinco minutos, la mayor parte compilando Quickshell) y
ofrece reiniciar para entrar con el login nuevo. La suma del paquete se publica
a su lado, en [`SHA256SUMS`](https://github.com/Nandem1/nndsk-glass-desktop/releases/latest/download/SHA256SUMS).

**Actualizar:** `nndsk update` descarga la última versión, comprueba su suma, la
instala y muestra qué cambia en tu perfil.

**Desde el código** (necesita Go): clona este repositorio y ejecuta
`cd packaging && makepkg -si`, o `go build -C installer -o ../nndsk ./cmd/nndsk`
y `./nndsk`. Detalles, opciones de texto y cada paso por separado:
[docs/INSTALL.md](docs/INSTALL.md).

## Atajos

| Teclas | Acción |
| --- | --- |
| Super+Espacio | Spotlight: apps y cuentas («128*3», Intro copia el resultado) |
| Super+Enter / E / W | Terminal / Archivos / Navegador |
| Super+Q / F | Cerrar / Pantalla completa |
| Super+M | Ventana sola: tarjeta centrada ↔ llenar la pantalla |
| Alt+Tab | Selector de ventanas (soltar Alt elige) |
| Super+1…5 · Super+Shift+1…5 | Ir a / enviar al espacio de este monitor |
| Ctrl+Alt+Tab | Monitor siguiente |
| Super+X · Super+A | Centro de control · Notificaciones |
| Super+V · Super+Shift+W | Portapapeles · Fondos |
| Super+L · Super+Alt+C | Bloquear · Menú de sesión |
| Super+G | Todas las aplicaciones en un panel de vidrio: escribe para filtrar, clic derecho ancla al Dock |
| Super+Ctrl+↑ | Todas las ventanas del escritorio, como Mission Control |
| Super+F1 | Hoja de atajos: todos los atajos del perfil y los tuyos con descripción |
| Impr · Super+Impr · Shift+Impr | Captura de una región · del monitor · de una ventana (clic en ella); se guarda en Imágenes/Capturas de pantalla, se copia y deja una miniatura que se abre o se arrastra |

La lista completa está en
[`minimal-keys.lua`](chezmoi/dot_config/hypr/config/minimal-keys.lua) y en los
módulos `minimal-*` que lo acompañan.

## Hazlo tuyo

[docs/PERSONALIZAR.md](docs/PERSONALIZAR.md): dónde van tus monitores, atajos,
reglas de ventanas, programas al iniciar, paleta y ajustes del Dock para que
`nndsk` nunca los sobrescriba.

## Si algo falla

[docs/RECOVERY.md](docs/RECOVERY.md): cómo entrar a una consola de texto, volver
al login anterior, desactivar HyprGlass tras una actualización de Hyprland y
restaurar los respaldos que `nndsk` guarda de todo lo que cambia.

## Créditos

Hecho con [Hyprland](https://hypr.land), [Quickshell](https://quickshell.org),
[HyprGlass](https://github.com/hyprnux/hyprglass), [chezmoi](https://chezmoi.io),
[greetd](https://sr.ht/~kennylevinsen/greetd/) y Bubble Tea y Lip Gloss de
[Charm](https://charm.sh), sobre [CachyOS](https://cachyos.org). HyprGlass y
Quickshell se descargan y compilan en tu equipo; no vienen incluidos.

## Licencia

[MIT](LICENSE).
