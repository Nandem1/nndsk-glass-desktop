# Baseline de CachyOS y Hyprland

Inventario del 29 de noviembre de 2026, obtenido desde la sesión gráfica activa con el usuario habitual. La inspección no modificó la sesión, instaló paquetes ni reinició servicios.

## Sistema

| Componente | Estado observado |
| --- | --- |
| Distribución | CachyOS rolling, kernel 7.3.6-3-cachyos |
| Compositor | Hyprland 0.57.2-2.1, configuración Lua, sin errores reportados por `hyprctl configerrors` |
| GPU | AMD Navi 48, ID PCI 1002:7550, controlador amdgpu, Mesa 26.3.1-5 |
| Pantallas | Dos LG UltraGear. HDMI-A-1 a la izquierda (0,0), DP-3 a la derecha (1920,0). Ambas a 1920×1080, 143,981 Hz, escala 1, VRR desactivado |
| Sesión | Wayland con UWSM 0.27.2-1 y systemd de usuario |
| Login | greetd 0.10.3-2.1 invoca `/usr/bin/noctalia-greeter-session`, Noctalia Greeter 1.7.1-1.1 |
| Perfil de distribución | cachyos-hypr-noctalia 1.2.6-1 |
| Shell | Noctalia 5.6.0-1.1, una instancia |
| Audio | PipeWire 1.6.12-1 y WirePlumber 0.5.19-1.1 activos, salida predeterminada al 40 % |
| Portales | xdg-desktop-portal 1.22.1-2.1, backend Hyprland 1.5.0-2.1 y GTK 1.15.3-2.1 activos |
| Apps | Kitty 0.51.1-1.1, Dolphin 26.08.3-1.1, Zen y Steam presentes |
| Otras herramientas | Qt 6.12.1-1.1. Quickshell y chezmoi ausentes. La base local de pacman lista Quickshell 0.3.2 y chezmoi 2.74.2. También están ausentes hyprlock, hypridle, hyprpaper y hyprpolkitagent |

## Arranque y responsabilidades

1. `display-manager.service` apunta a greetd. `/etc/greetd/config.toml` es propiedad del paquete greetd y configura Noctalia Greeter. El greeter y el shell de la sesión son ejecutables distintos.
2. UWSM gestiona Hyprland mediante `wayland-wm@hyprland.desktop.service`. La sesión exporta su entorno desde `~/.config/uwsm/env`. Hyprland carga `~/.config/hypr/hyprland.lua` y sus módulos Lua.
3. `config/autostart.lua` ejecuta `noctalia` en el evento `hyprland.start`. El archivo coincide con la plantilla de `/etc/skel`. No se observó una unidad de usuario independiente para Noctalia. Los archivos de `/etc/skel` pertenecen al paquete del perfil y la copia de usuario de `hyprland.lua` no pertenece a pacman.
4. Noctalia posee `org.freedesktop.Notifications` en el bus de usuario y dibuja el fondo y una barra en cada monitor. Las barras reservan 35 px por pantalla. Noctalia también mantiene un inhibidor de suspensión de tipo delay para bloquear antes de dormir.
5. `config/binds.lua` llama a Noctalia para launcher, bloqueo, volumen, multimedia, brillo y capturas. Alt+Tab cambia de ventana en Hyprland y Super+Enter abre Kitty mediante UWSM. `config/windowrules.lua` contiene reglas específicas para las capas de Noctalia.
6. Los portales GTK e Hyprland están activos. La preferencia distribuida para Hyprland enumera ambos backends. Ethernet está conectado según NetworkManager. El daemon polkit está activo y el agente gráfico queda por identificar mediante una prueba de autenticación. No apareció un dispositivo en `/sys/class/backlight`. El control real de brillo de los monitores queda por verificar.

## Medición inicial

Se midió la sesión habitual con Zen y Kitty abiertos, mediante tres muestras consecutivas de `top` separadas por un segundo. Los rangos de CPU y RSS corresponden a las dos muestras posteriores a la inicial. PSS se leyó aparte en `/proc/<pid>/smaps_rollup`. Se contaron 59 procesos del usuario, incluidos los de inspección. La muestra es exploratoria y queda pendiente una medición controlada en reposo.

| Proceso | CPU | RSS | PSS aproximado |
| --- | ---: | ---: | ---: |
| Hyprland | 17–18 % | 215 MiB | 138 MiB |
| Noctalia | 4–6 % | 195 MiB | 118 MiB |

Para comparar, registrar 60 segundos tras estabilizar la sesión, con las mismas apps, monitores, frecuencias y workspaces. Repetir durante una compilación fija y registrar CPU, RSS/PSS, procesos, errores y respuesta al cambiar de ventana. Mantener las muestras de reposo y carga por separado.

## Pruebas de sesión

El usuario confirmó que Super+Enter abre Kitty y completó una captura de región con Print que pudo pegar en el chat. También confirmó que el selector abierto desde el botón de adjuntar del chat permite navegar por carpetas. La prueba valida el flujo del navegador. El backend GTK anuncia FileChooser y el portal de sesión expone OpenFile. El usuario confirmó que las teclas de volumen ajustan el audio reproducido y muestran el indicador en pantalla. Super+L bloqueó la sesión y ambos monitores recuperaron imagen al desbloquear. La ruta IPv4 de salida usa Ethernet y una petición HTTPS devolvió HTTP 200.

| Prueba | Comprobación |
| --- | --- |
| Recuperación | Verificar acceso a una TTY y retorno a la sesión en una ventana de prueba acordada |
| Portal de pantalla | Elegir un cliente de prueba para compartir por PipeWire. Verificar el selector y cada monitor. El usuario aún no tiene una aplicación habitual |
| Suspensión | Comprobar que el equipo se bloquea al suspender y que ambos monitores recuperan imagen al reanudar |
| Juegos | Abrir Dead by Daylight en pantalla completa, usar Alt+Tab para cambiar a otra ventana y volver, y comprobar foco, imagen y fluidez percibida |
| Login | Verificar logout e inicio de sesión y, cuando corresponda, repetir tras reinicio |

## Propuesta del primer incremento funcional

- Crear en el repositorio `chezmoi/dot_config/quickshell/minimal-desktop/shell.qml`, `Bar.qml` y `Theme.qml`, con una barra por monitor, reloj y workspaces. Probar el perfil por ruta explícita desde el repositorio, con inicio manual en una sesión Wayland de prueba que use una configuración propia. La prueba debe poder cerrarse terminando el proceso que se inició.
- Añadir `packages/required.txt` y `docs/RECOVERY.md` antes de aplicar dotfiles. Validar el diff y una reversión con un archivo inocuo en un destino de prueba. Registrar la procedencia de cada archivo seleccionado.
- Para el futuro arranque habitual, usar `chezmoi/dot_config/systemd/user/minimal-desktop-quickshell.service` vinculada al ciclo de vida de la sesión UWSM. Confirmar primero el target instalado. En el cambio de perfil, editar la copia de usuario de `hypr/config/autostart.lua` y adaptar `hypr/config/binds.lua` y las reglas de capas que correspondan. Conservar una copia recuperable de los archivos activos.
- El prototipo excluye notificaciones, atajos globales y autostart. Antes de migrar, validar un único propietario de notificaciones, bloqueo seguro antes de suspender, proveedor de fondo, audio/OSD, captura y equivalentes para los atajos habituales. El greeter, PipeWire y los portales quedan fuera del cambio de shell.

Gate 0 parcial. Inventario y mapa de sesión documentados. Faltan las pruebas interactivas de la tabla y la medición controlada antes de cerrar el baseline. El reemplazo del shell activo requiere aprobación explícita.

## Prototipo de barra en sesión aislada

El perfil vive en `chezmoi/dot_config/quickshell/minimal-desktop`. Incluye una barra graphite de 30 px por salida, un reloj compartido que se actualiza cada minuto y los espacios de trabajo numerados de cada monitor. El color distingue el espacio activo y el clic solicita el foco mediante el dispatcher Lua de Hyprland 0.57.

La prueba usó Quickshell 0.3.2-1.1 extraído de paquetes firmados de CachyOS en un directorio temporal. Se ejecutó desde el repositorio mediante `quickshell --path <directorio-del-perfil>` dentro de un Hyprland anidado con configuración y sockets propios. Hyprland mostró una capa de 30 px en cada una de dos salidas de prueba a 60 Hz. Con una copia instrumentada se comprobaron espacios activos independientes y que la llamada Lua desde Quickshell cambiaba el primer monitor al espacio 7. Tras terminar, solo quedaron los procesos habituales de Hyprland y Noctalia.

Quickshell avisó que se compiló con Qt 6.12.0 y se ejecutó con Qt 6.12.1. La prueba breve cargó QML correctamente y no resuelve esa incompatibilidad potencial. Antes de usarlo a diario, probar un paquete compilado para la versión de Qt instalada. Quedan pendientes la revisión visual, el clic manual y la prueba en ambos monitores físicos a 144 Hz.

## Medición con el perfil nndsk (30 de noviembre de 2026)

Medido con `scripts/measure-session 60`, que promedia la CPU de cada proceso en 60 s leyendo `/proc` y toma RSS y PSS de `smaps_rollup`. Condiciones: sesión con Quickshell, Dock y HyprGlass; Zen con un directo de Twitch en reproducción, Discord, Steam y Kitty; Steam descargando un juego, con la CPU total al 98 % de 16 hilos. No es un reposo estricto: los valores de memoria y de CPU del shell son comparables, pero la CPU de Hyprland depende del contenido en pantalla.

| Proceso | CPU | RSS | PSS | Noctalia (baseline) |
| --- | ---: | ---: | ---: | --- |
| Hyprland | 11,5 % | 205 MiB | 129 MiB | 17–18 %, 215 MiB, 138 MiB |
| Quickshell (3 h 25 min, unas 15 recargas en caliente) | 0,2 % | 476 MiB | 394 MiB | Noctalia: 4–6 %, 195 MiB, 118 MiB |
| Quickshell recién arrancado, mismo perfil, dos salidas | 1,2 % al arrancar | 305 MiB | 210 MiB | |
| hyprpaper | 0,0 % | 105 MiB | 43 MiB | Noctalia dibujaba el fondo |
| hyprpolkitagent | 0,0 % | 76 MiB | 24 MiB | Noctalia hacía de agente |
| hypridle, wl-paste (cliphist) | 0,0 % | 8 MiB | 1 MiB | |

Conclusiones:

- **CPU del shell:** Quickshell usa unas 25 veces menos CPU que Noctalia (0,2 % frente a 4–6 %). La lectura de sensores cada 2 s no se nota.
- **CPU de Hyprland:** menor que con Noctalia. En Hyprland anidado, con el Dock visible, HyprGlass no cambia el consumo en reposo: 1,4 % con el plugin y 1,2–1,4 % sin él, en dos rondas de 20 s. El 11,5 % de la sesión real viene de componer dos monitores a 144 Hz con vídeo en pantalla.
- **Memoria del shell:** un Quickshell recién arrancado ocupa 210 MiB de PSS, unos 90 MiB más que Noctalia 5, que es C++ nativo. Tras un día de desarrollo con muchas recargas en caliente llegó a 394 MiB. Hay que medir de nuevo tras un arranque limpio y varias horas de uso normal para distinguir entre fuga y recargas. Mejora posible: crear los paneles ocultos (lanzador, portapapeles, fondos, centros, menús) solo al abrirlos, con `LazyLoader`.
- La medición encontró tres PipeWire de prueba huérfanos que había dejado una prueba del centro de control. Se cerraron. Los ensayos con PipeWire privado deben terminar sus procesos al acabar.
