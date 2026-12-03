# Instalación desde cero

Procedimiento para dejar el perfil nndsk en un equipo nuevo, a partir de CachyOS **sin escritorio** («No Desktop» en el instalador). El instalador `nndsk`, escrito en Go, hace todo esto desde su interfaz con **Instalar todo**. Las secciones siguientes explican cada paso y su equivalente con opciones de texto.

Probado de punta a punta en una máquina virtual con CachyOS «No Desktop» (30 de noviembre de 2026): «Instalar todo» dejó paquetes, Quickshell, HyprGlass, perfil, login y sesión en 4:51, sin errores. La interfaz abre aunque falten `chezmoi` y `dconf`, que instala el paso «Paquetes», y al terminar ofrece reiniciar para ver el login.

## 1. Sistema base

1. Instalar CachyOS y elegir **No Desktop**. Crear el usuario habitual con red funcionando.
2. Instalar el paquete publicado, que trae `nndsk` y el perfil en `/usr/share/nndsk`:
   ```bash
   curl -LO https://github.com/Nandem1/nndsk-glass-desktop/releases/latest/download/nndsk-x86_64.pkg.tar.zst
   curl -LO https://github.com/Nandem1/nndsk-glass-desktop/releases/latest/download/SHA256SUMS && sha256sum -c SHA256SUMS   # opcional: comprobar la suma
   sudo pacman -U nndsk-x86_64.pkg.tar.zst
   ```
   **Desde el código** (necesita Go), para probar cambios propios:
   ```bash
   sudo pacman -S --needed git go
   git clone https://github.com/Nandem1/nndsk-glass-desktop.git ~/Projects/minimal-desktop
   cd ~/Projects/minimal-desktop
   go build -C installer -o ../nndsk ./cmd/nndsk     # ./nndsk desde la carpeta
   cd packaging && makepkg -si                       # o como paquete
   ```
3. Abrir el instalador. En una terminal, `nndsk` sin opciones muestra una interfaz con el estado del equipo y la opción **Instalar todo**, que hace los pasos 2 a 5 con una sola contraseña. Los pasos siguientes describen lo mismo con las opciones de texto.

## 2. Paquetes

Las listas están en `packages/`:

| Archivo | Contenido |
| --- | --- |
| `required.txt` | Sesión, shell, login y servicios. Imprescindible |
| `apps.txt` | Apps de los atajos y del Dock: Kitty, Nautilus, Zen, editor, calculadora, btop |
| `optional.txt` | Apps personales del Dock: Steam, Discord |
| `build.txt` | Solo para recompilar Quickshell o HyprGlass |

```bash
grep -hv '^\s*#' packages/required.txt packages/apps.txt | xargs sudo pacman -S --needed
```

`./nndsk --preview` lista lo que falta y muestra este mismo comando.

## 3. Login

Login propio del perfil, con greetd y el mismo diseño que el bloqueo. Va **después** del perfil (paso 5), porque copia el shell ya generado:

```bash
./nndsk --setup-login     # pide sudo; deja /var/lib/nndsk-greeter y /etc/greetd/config.toml
```

greetd lee su configuración solo al arrancar: el login nuevo aparece tras reiniciar el equipo, no al cerrar sesión. Guarda la configuración previa de greetd en `/etc/greetd/config.toml.antes-de-nndsk`. `./nndsk --restore-login` vuelve a ella o, si no existe, a Noctalia Greeter o al login de texto de greetd. Si greetd ya no usa el login del perfil, no toca su configuración. Con el paquete nndsk instalado, el login se mantiene al día solo: `nndsk-greeter-sync.path` vigila `hyprpaper.conf`, `~/.face`, `local.lua` y el shell generado, y `nndsk-greeter-sync.service` copia los cambios a los pocos segundos. Sin el paquete (ejecutando `./nndsk` desde el repositorio), repetir `--setup-login` tras cambiar el fondo o el tema. `./nndsk --preview` y `nndsk doctor` avisan si el login no está instalado.

## 4. Quickshell y HyprGlass

```bash
./nndsk --preview
```

Si avisa de que Quickshell no coincide con Qt:

```bash
grep -hv '^\s*#' packages/build.txt | xargs sudo pacman -S --needed --asdeps
packages/rebuild-quickshell        # imprime el comando sudo pacman -U
```

Para el vidrio HyprGlass, que es opcional porque sin él se usa Kawase:

```bash
packages/build-hyprglass
```

Repetir los dos tras cada actualización de Qt o de Hyprland. `--preview` avisa cuando hace falta.

## 5. Perfil y sesión

```bash
./nndsk --apply      # configuración completa, temas y preferencias; crea config/local.lua
./nndsk --activate   # habilita Quickshell, portapapeles, polkit, fondo y bloqueo
```

Antes de escribir nada, `--apply` comprueba que Hyprland acepte la configuración. Las dos órdenes imprimen la ruta de su respaldo. Después, reiniciar y entrar desde el greeter.

`config/local.lua` se crea con los monitores detectados si `--apply` se ejecuta dentro de una sesión de Hyprland. Si no, queda una plantilla comentada y Hyprland coloca los monitores automáticamente. Para fijar la disposición, editar `~/.config/hypr/config/local.lua` (`hyprctl monitors` muestra los nombres) y recargar con `hyprctl reload`.

## 6. Verificación

Las comprobaciones de [historia/MIGRATION.md](historia/MIGRATION.md#paso-4-verificación-tras-iniciar-la-nueva-sesión): un solo shell y un solo dueño de notificaciones, polkit, bloqueo y suspensión, fondo, bandeja, atajos, Dock y avisos.

## Mantenimiento

`nndsk doctor` revisa el equipo sin cambiar nada: paquetes, Quickshell frente a Qt, HyprGlass frente a Hyprland, login, perfil y sesión y, dentro de la sesión, los servicios, el dueño de las notificaciones, que Noctalia no siga en marcha y los errores de Hyprland. Cada fallo trae el comando para arreglarlo y el código de salida es 2 si algo falla. Con el paquete instalado, pacman recuerda ejecutarlo tras actualizar `qt6-base`, `hyprland` o `quickshell`.

## Vuelta atrás

`./nndsk --restore <respaldo>`, primero el de `--activate` y después el de `--apply`. Si la sesión gráfica no arranca, se puede hacer desde una TTY (Ctrl+Alt+F3). Los detalles están en [RECOVERY.md](RECOVERY.md) y [RECOVERY.md](RECOVERY.md#deshacer-el-perfil-o-la-sesión).

## Después de instalar

Para instalar tus programas y ajustar el escritorio sin que `nndsk --apply` pise tus cambios, sigue [PERSONALIZAR.md](PERSONALIZAR.md).

## Actualizar

`nndsk update` descarga la última versión publicada, comprueba su SHA-256, la instala con `sudo pacman -U` y abre la interfaz, que muestra qué cambia en tu perfil; **Instalar todo** lo aplica con respaldo. Desde el código: `git pull` y volver a compilar.
