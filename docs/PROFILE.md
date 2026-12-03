# Perfil de escritorio de nndsk

Este inventario registra las elecciones del perfil y su estado en el equipo de prueba. El objetivo visual es un escritorio graphite de ventanas sobrias, inspirado en la captura de referencia.

| Componente | Elección | Estado |
| --- | --- | --- |
| Sistema | CachyOS con Hyprland y configuración compatible con la versión instalada | Hyprland 0.57.2 usa Lua en el equipo de prueba |
| Sesión y login | Integración UWSM y greeter provistos por CachyOS | Activos mediante UWSM y greetd con Noctalia Greeter |
| Shell | Quickshell con QML propio | Barra de prueba con reloj, espacios, bandeja, lanzador, volumen y estado de red. Probada en dos salidas de Hyprland anidado. Pendiente comprobar iconos y menús con una aplicación de bandeja. Noctalia sigue a cargo de la sesión habitual. Pendiente validar Quickshell con un paquete compilado para el Qt instalado |
| Gestor de archivos | Nautilus (Files / Archivos) | Instalado y activo. `xdg-open` abrió una carpeta con Nautilus y la configuración cargada de Super+E apunta a `nautilus --new-window` |
| Terminal | Kitty como terminal de trabajo y recuperación | Super+Enter verificado. Perfil graphite aprobado. El fondo comparte el tono del panel de archivos de Nautilus |
| Portales y audio | Portales Hyprland/GTK y PipeWire/WirePlumber de CachyOS | Activos. Selector de archivos, teclas de volumen e indicador de Noctalia probados. El prototipo de Quickshell lee el volumen de PipeWire en ambas salidas. El OSD propio pasó una prueba de volumen, silencio y foco con una salida virtual. Pendiente activarlo con las teclas de volumen en la sesión habitual |
| Bloqueo, suspensión, fondo y notificaciones | hyprlock, hypridle, hyprpaper y las notificaciones de Quickshell en el perfil objetivo | Fondo en dos salidas y bloqueo visual verificados en Hyprland anidado. Pendientes autenticación y suspensión reales. Noctalia presta estas funciones en la sesión habitual |

## Preferencias visuales

La fuente de colores y medidas es [`chezmoi/.chezmoidata.toml`](../chezmoi/.chezmoidata.toml). Chezmoi renderiza las plantillas para Hyprland, Quickshell, GTK4, Kitty y el icono de carpeta. `content` es el fondo compartido por Kitty y el panel de archivos. `sidebar` y `panel` conservan sus tonos propios.

- Ventanas graphite opacas, con sombras suaves, esquinas de 13 px y un borde discreto de 1 px. Perfil de decoración aplicado como prueba en la sesión real.
- Nautilus en vista de lista. El zoom configurado es `small`, el menor expuesto por Nautilus. El objetivo es reducir ligeramente más el tamaño percibido de los iconos.
- Carpetas e iconos de archivos en gris claro, con la misma dirección visual para el resto del escritorio. La prueba aplica el tema de iconos GTK `Nndsk-Graphite`, con un glifo de carpeta gris claro más pequeño dentro del mismo espacio de lista e iconos base heredados de Adwaita. Tamaño y contraste aprobados en Nautilus. Ampliar la cobertura solo donde aporte coherencia.
- Encabezado compacto, barra lateral y área de contenido con una diferencia sutil de tono. En Nautilus 51, la prueba usa `#15141A` para la barra lateral y `#19181E` para el contenido. La hoja `nndsk-nautilus.css` se importa al final de `gtk-4.0/gtk.css`, después del tema activo. Contraste aprobado en la sesión habitual. Verificar los selectores tras actualizaciones de Nautilus o libadwaita.
- Kitty con fondo graphite opaco, texto claro, margen interior de 14 px y cursor sin estela. El archivo `nndsk-graphite.conf` se incluye después del esquema base para conservar los colores ANSI actuales.
- Registrar las pantallas del equipo en el baseline y configurar su distribución como dato local. El perfil base debe poder aplicarse con otros conectores, frecuencias y escalas.

## Fondo, bloqueo y suspensión

- El fondo inicial es `~/Pictures/Wallpapers/wallpaper.jpg`, de una colección libre e incluido en el perfil (`create_wallpaper.jpg`). chezmoi lo crea solo si falta, así que un fondo propio con ese nombre no se pisa. Hyprpaper lo usa en todas las salidas hasta que el selector (Super+Shift+W) elija otro. El login lo copia si `hyprpaper.conf` no indica otro.
- Hyprlock muestra reloj y contraseña sobre graphite opaco desde el inicio. En la prueba anidada recibió la confirmación de bloqueo para dos salidas. La copia temporal del ejecutable carecía del archivo PAM que instala el paquete. Quedan pendientes el desbloqueo con autenticación y el acceso desde TTY.
- Hypridle solicita el bloqueo a logind antes de suspender y usa el modo que espera a que Wayland confirme el bloqueo. Se añadió un bloqueo tras diez minutos de inactividad como valor inicial. La prueba leyó el archivo sin errores y validó la selección de ese modo en un bus privado. Queda pendiente comprobar la suspensión y reanudación con logind real.
- En la migración, usar una sola instancia de las unidades de usuario `hypridle.service` y `hyprpaper.service` suministradas por los paquetes, ligadas a `graphical-session.target`. Adaptar Super+L a `loginctl lock-session` cuando hypridle esté activo y probado. El cambio de arranque se hará junto con la retirada del shell Noctalia. El greeter se mantiene.

## Atajos al migrar

`config/minimal-shell-binds.lua` se carga después de los atajos generales (`minimal-keys`). Super+Espacio abre Spotlight, Super+L solicita el bloqueo a logind y Super+Tab pasa a la ventana siguiente. Las teclas de volumen y silencio usan WirePlumber. Las multimedia usan Playerctl y requieren que la aplicación exponga MPRIS.

Se verificó que el módulo reemplaza los atajos sin duplicarlos. En un PipeWire privado, la salida de prueba subió del 30 al 35 %, volvió al 30 % y se silenció. Quedan por comprobar las teclas físicas, el micrófono y un reproductor con MPRIS. Los atajos de Noctalia para ajustes, centro de control, emoji, sesión, fondos, portapapeles y notificaciones se retiran al migrar hasta que exista un equivalente. Las teclas de brillo quedan pendientes de un dispositivo y método compatibles.

## Aplicaciones abiertas desde el lanzador

En una sesión UWSM, el lanzador abre cada aplicación con `uwsm app -- <id>.desktop`, en su propia unidad bajo `app-graphical.slice`. Antes las aplicaciones nacían dentro de `minimal-desktop-quickshell.service`. El 29 de noviembre, un reinicio del shell cerró así Dead by Daylight, Steam y Discord. Una prueba anidada verificó que la aplicación lanzada queda en su propia unidad y sigue viva al cerrarse Quickshell. Fuera de UWSM se usa el método de Quickshell.

**Regla de trabajo.** Los cambios se construyen y prueban en Hyprland anidado. Se aplican a la sesión real solo cuando el usuario lo indica o al reiniciar. Reiniciar `minimal-desktop-quickshell.service` cierra las aplicaciones abiertas antes de esta corrección.

## Menú de sesión

El icono de encendido al final de la barra y Super+Alt+C, el mismo atajo que usaba Noctalia, abren un panel de vidrio bajo el extremo derecho de la barra. Ofrece Bloquear (`loginctl lock-session`), Suspender (`systemctl suspend`), Cerrar sesión (`uwsm stop`), Reiniciar y Apagar. Las tres últimas piden una segunda pulsación. Se maneja con las flechas, Enter y Escape, y se cierra al pulsar fuera. Usa HyprGlass, con Kawase como respaldo. Con `NNDSK_SESSION_DRYRUN=1` solo registra el comando.

Se probó en Hyprland anidado con el modo de ensayo: la confirmación, los comandos y la navegación con el teclado. Después se aplicó a la sesión real y se comprobaron el atajo y el vidrio.

## Portapapeles

`nndsk-clipboard.service` guarda el historial con `wl-paste --watch cliphist store`, hasta 200 entradas. cliphist omite lo que un gestor de contraseñas marca como sensible (`CLIPBOARD_STATE`). Super+V, el mismo atajo de Noctalia, abre un panel de vidrio como el lanzador. Se puede buscar y moverse con las flechas. Enter copia la entrada elegida al portapapeles para pegarla con Ctrl+V, y Supr la borra del historial. Las imágenes aparecen como «Imagen PNG · ancho×alto · tamaño».

Se probó en Hyprland anidado con un historial aislado: dos textos, una imagen y un texto marcado como sensible, que no se guardó. También se comprobaron la búsqueda, la copia (verificada con `wl-paste`) y el borrado. La unidad se habilita en `--activate`.

## Selector de fondos

Super+Shift+W, el atajo de Noctalia, abre un panel de vidrio con miniaturas de `~/Pictures/Wallpapers` (JPG, PNG o WebP), cuatro por fila. La carpeta se puede cambiar con `NNDSK_WALLPAPERS`. Las miniaturas se decodifican a tamaño reducido y de forma asíncrona. Las flechas, Enter y el clic eligen. El fondo cambia en vivo con `hyprctl hyprpaper wallpaper` y se guarda en `hyprpaper.conf`, que es del usuario: chezmoi solo lo crea si falta (`create_`). El fondo actual se marca con un borde claro. Las rutas con comas se muestran atenuadas y no se aplican, porque hyprctl separa los argumentos por comas. El perfil crea la carpeta con un `.keep` vacío.

Se probó en Hyprland anidado con un hyprpaper propio. Se comprobaron la carpeta con enlaces simbólicos y espacios, el cambio en vivo (`listactive`), el archivo escrito, la marca del fondo actual y el bloqueo de rutas con comas.

## Centro de control

Super+X, el atajo de Noctalia, o un clic en el volumen de la barra abren un panel de vidrio bajo el extremo derecho de la barra. Tiene tres secciones:

- **Sonido:** silencio, volumen y la lista de salidas con su nombre corto (`node.nick`), por ejemplo «LG ULTRAGEAR» o «HyperX Quadcast». Al elegir una, pasa a ser la predeterminada.
- **Micrófono:** lo mismo para las entradas.
- **Red:** solo el estado.

No incluye Wi-Fi ni Bluetooth, porque el usuario no los usa en este equipo.

Se probó en Hyprland anidado conectado a un PipeWire privado (`PIPEWIRE_RUNTIME_DIR`, estado y configuración propios, bus D-Bus aparte). WirePlumber tenía desactivados los monitores de ALSA, Bluetooth y cámaras, y los dispositivos eran nodos nulos. Se verificaron con `wpctl` el cambio de salida, el volumen y el silencio del micrófono. El PipeWire real quedó intacto durante la prueba, con un juego en marcha.

## Centro de notificaciones y avisos

Tomado de una captura del Mac del usuario. El centro no tiene panel de fondo: el título «Centro de notificaciones» va sobre el fondo de pantalla, con un botón × circular de vidrio que borra todo. Cada aviso es una tarjeta de vidrio suelta (`NotificationTile.qml`). Lleva el icono de la aplicación, el título en negrita, la hora relativa a la derecha («Ahora», «Hace 5 min», «Ayer», «Hace 2 días») y el texto en hasta tres líneas. Al pasar el puntero aparece una × en la esquina superior izquierda. Los avisos de una misma aplicación se apilan y se despliegan al pulsarlos, con «Mostrar menos» y una × para borrar el grupo. Un clic en la hora de la barra o Super+A, el atajo de Noctalia, abren el centro. Mientras está abierto, los avisos emergentes se ocultan.

Los avisos emergentes usan la misma tarjeta, con 360 px de ancho y alineados con el centro. El más reciente va arriba y se muestran hasta tres. Las acciones aparecen como pastillas pequeñas de vidrio. Pasar el puntero detiene la expiración.

El historial (`NotificationHistory.qml`) guarda hasta 100 avisos en memoria y no escribe su contenido en disco. Se pierde al reiniciar el shell.

Se probó en Hyprland anidado con un bus D-Bus propio, para no competir con el dueño real de `org.freedesktop.Notifications`. Se comprobaron los avisos emergentes, el orden, las acciones con `notify-send -A`, el centro plegado y un grupo desplegado.

## Espacios y monitores

`minimal-workspaces.lua` da a cada monitor sus propios espacios, al estilo de los Spaces de macOS. Se carga después de `config.workspaces` para imponerse a sus reglas. Los monitores se ordenan de izquierda a derecha al leer la configuración: el primero tiene los espacios 1..N y el segundo N+1..2N. El valor de N está en `[workspaces] perMonitor` de `.chezmoidata.toml` y vale 5. La barra de cada monitor los numera siempre como 1..N. El activo va en una pastilla sutil, los que tienen ventanas en opacidad normal y los vacíos atenuados. Se cambian con un clic o con la rueda sobre los números. El espacio `gaming` de CachyOS no cambia.

| Atajo | Acción |
| --- | --- |
| Super+1…5 | Espacio N **del monitor bajo el ratón** |
| Super+Shift+1…5 | Llevar la ventana a ese espacio |
| Ctrl+Alt+Tab | Pasar al siguiente monitor |
| Super+Alt+←/→ | Enfocar el monitor de ese lado |
| Super+Alt+Shift+←/→ | Llevar la ventana al monitor de ese lado |

Reemplaza los atajos Super+1/2/3 y Super+Shift+1/2/3 de CachyOS, que apuntaban a monitores con nombre vacío. Se probó en Hyprland anidado con dos salidas. Se comprobaron el reparto 1–5 y 6–10 sobre reglas como las de CachyOS, Super+N según el monitor bajo el cursor, Super+Shift+N, Ctrl+Alt+Tab, que hubiera un solo atajo por combinación y la barra. Si se conecta otro monitor, el reparto se recalcula al recargar Hyprland.

## Selector de ventanas

Tecla + Tab abre en el monitor activo una tira de vidrio con los iconos de las ventanas de ambos monitores, ordenadas por uso reciente, como el Cmd+Tab de macOS. La tecla está en `[switcher] modifier` de `.chezmoidata.toml`: `ALT` o `SUPER`. El usuario eligió `ALT`, así que Alt+Tab abre el selector y Super+Tab mantiene el cambio instantáneo. Ya viene marcada la ventana anterior, así que una pulsación rápida vuelve a la última. Tab avanza, Shift+Tab retrocede, Escape cancela y al soltar la tecla se enfoca la elegida. El título de la marcada aparece debajo. La otra combinación con Tab conserva el cambio instantáneo de ventana de antes (`cycle_next`).

El orden reciente lo lleva el propio selector al cambiar la ventana activa, porque `refreshToplevels()` es asíncrono. Los iconos salen del `appId` de Wayland, con la clase de Hyprland como respaldo. Hyprland avisa de que se soltó la tecla con un atajo de liberación que no la consume. El panel también lo detecta si tiene el teclado. Como el panel toma el teclado en exclusiva, se cancela solo tras 10 s sin actividad. El foco se aplica 40 ms después de cerrar, porque antes Hyprland lo devolvía a la ventana anterior. El puntero no cambia la selección: si el panel aparecía bajo el ratón, marcaba otro icono.

Se probó en Hyprland anidado por IPC: un Alt+Tab, dos seguidos, Alt+Tab+Tab, Alt+Shift+Tab y Escape. `wtype` no dispara atajos de Hyprland, así que la liberación física de la tecla queda pendiente de una prueba manual.

## Detalle del monitor de sistema

Al dejar el puntero sobre CPU, GPU o RAM aparece un globo de vidrio (`BarTooltip.qml`) con el detalle de esa métrica, como en el Monitor de Actividad de macOS. El ToolTip de Qt quedaba recortado dentro de la barra de 30 px.

- **CPU:** modelo, uso, núcleos e hilos, temperatura del paquete y del núcleo más caliente, frecuencia media frente a la máxima, y carga media.
- **GPU:** nombre según lspci, uso, reloj, temperaturas del borde, de unión y de la memoria, VRAM, consumo y ventilador.
- **RAM:** en uso, disponible, en caché, memoria comprimida por zram (original frente a comprimida, con su algoritmo), swap y presión de memoria. La presión sale de PSI `some avg10`: baja por debajo del 10 %, media por debajo del 40 % y alta por encima.

Los datos detallados solo se leen mientras hay un globo abierto (`SystemStats.detailed`). Sin él se mantiene la lectura básica cada 2 s.

## Dock

Una cápsula de vidrio (iconos de 40 px centrados, 10 px entre ellos) centrada abajo en cada monitor (`Dock.qml`), con una zona reservada para que Hyprland no coloque ventanas debajo. Los juegos a pantalla completa lo cubren. Contiene:

- **Apps ancladas** en su orden y, tras un separador, las abiertas sin anclar. Un punto marca las abiertas y es más claro en la activa.
- **Clic:** abre la app con `uwsm app`, va a su última ventana o, si ya está activa, pasa a la siguiente. El clic central abre otra ventana.
- **Clic derecho** (`DockMenu.qml`): las ventanas abiertas (la activa con •), «Nueva ventana», las acciones del `.desktop`, «Mantener en el Dock» o «Quitar del Dock», y «Salir», que cierra sus ventanas.
- **Anclar desde Spotlight:** clic derecho en un resultado («… está en el Dock») o arrastrarlo hasta el Dock, que se resalta al recibirlo.

Las ancladas por defecto están en `[dock] pinned` de `.chezmoidata.toml`: Nautilus, Zen, Kitty, Discord y Steam. Los cambios del usuario se guardan en `~/.local/state/nndsk/dock.json`. Los juegos de Steam sin `.desktop` usan el icono `steam_icon_<id>`. Los iconos cuadrados (juegos de Steam y apps sin `.desktop`) se recortan con esquinas redondeadas. Con `[dock] style = "plates"`, todos los iconos van sobre una placa redondeada de vidrio claro, como en macOS. El valor por defecto es `"plain"`, el que eligió el usuario tras verlo en su escritorio.

Se probó en Hyprland anidado con un bus D-Bus y un `XDG_STATE_HOME` propios. Se comprobaron la lista de apps y ventanas, el clic, anclar y quitar (con `dock.json` escrito), el menú y la zona reservada: las ventanas terminan en y=407 y el Dock empieza en y=436. El arrastre entre Spotlight y el Dock cruza dos superficies de Wayland y no se pudo probar sin un puntero real. El clic derecho en Spotlight es la vía segura.

## Ventana sola

Con una sola ventana en mosaico en un espacio, Hyprland la estira a todo el espacio y el escritorio desaparece. `minimal-lone` decide según la app: una app normal (Nautilus, Steam, ajustes), sola, se ve como una **tarjeta** centrada con el fondo alrededor, del tamaño `loneWindowSize` (por defecto 72 % del ancho y 90 % del alto del área útil del monitor, sin barra ni Dock); una app de pantalla grande (`[windows] fill`: navegadores, editores de código, video) llena el espacio. Con dos o más ventanas, mosaico de siempre; la pantalla completa no usa márgenes.

**Super+M** alterna la ventana activa entre tarjeta y pantalla grande; la elección se recuerda por ventana mientras esté abierta. Es una regla por espacio (`hl.workspace_rule` con `gaps_out` por lado) que se recalcula al abrir, cerrar, mover, flotar o poner a pantalla completa una ventana y al cambiar los monitores, y solo se reescribe cuando cambia. La primera versión (v1.10) usó una regla fija `w[tv1]` con los márgenes en una tabla sin nombres: Hyprland la acepta, pero la interpreta como un margen de 1 px; los lados tienen que ir con nombre (`top`, `right`, `bottom`, `left`). Se probó en Hyprland anidado con la configuración completa: sola, tarjeta; con otra ventana, mosaico; al cerrar la otra, la de pantalla grande llena y la normal vuelve a tarjeta.

## Iconos de bandeja de X11 (Wine)

Wine (Battle.net, launchers de juegos) y algunas apps antiguas anuncian su icono con el protocolo de bandeja de X11 (XEmbed), que la barra no habla: sin quien lo reciba, Wine lo dibuja en una ventanita suelta. `nndsk tray` (servicio de usuario `nndsk-tray`, propio, en Go y sin dependencias de KDE) hace de puente:

- **Recibe el icono:** ocupa la bandeja del sistema de XWayland (`_NET_SYSTEM_TRAY_S0`, con un visual de 32 bits para la transparencia), acopla cada icono en un contenedor propio fuera de la pantalla y lee su imagen del pixmap del contenedor (XWayland lo redirige; en un X sin compositor lo redirige él), siguiendo los cambios con Damage.
- **Lo publica:** cada icono es un StatusNotifierItem en su propia conexión a D-Bus, con su imagen, el nombre de la app (de su proceso: «Battle.net») y el Id `nndsk-xembed-…`. Al cerrar la app, la conexión se cierra y el icono desaparece de la barra.
- **Entrega los clics:** el clic derecho sobre estos iconos (en `Tray.qml`) abre el menú propio de la app. A las ventanas que escuchan clics, como las de Wine, se los envía directamente; a las que no (GTK), con XTest, con el contenedor bajo el cursor (que pide a Hyprland). Las apps abren su menú donde está el puntero.

Se probó de punta a punta en Xvfb, sin pantalla, con una barra simulada: una app como Wine (imagen exacta, clic izquierdo, derecho y rueda, y retirada al cerrar) y una app GTK (clics con XTest). La prueba como Wine corre en cada cambio en GitHub. Para diagnosticar, con `NNDSK_TRAY_DEBUG=1` registra cada icono, su nombre, cada captura y cada cambio de estado: `systemctl --user stop nndsk-tray && systemd-run --user --unit nndsk-tray-debug --collect -E NNDSK_TRAY_DEBUG=1 nndsk tray`, y se lee con `journalctl --user -fu nndsk-tray-debug`. Conviene lanzarlo así y no desde una terminal: con `enable_swallow`, Hyprland ocultaría la terminal cada vez que el puente acopla un icono, porque sus contenedores pasarían por ventanas hijas de ella. Limitación: con escala de pantalla distinta de 1, la posición de los menús puede no coincidir con el cursor.

## Bloqueo y login

El bloqueo (`LockScreen.qml`) y el login (`greeter.qml`) comparten diseño, como en macOS. Muestran el fondo desenfocado con la hora grande y la fecha en español (`LockBackdrop.qml`) y una tarjeta de vidrio con avatar (`~/.face` o la inicial), nombre y una cápsula de contraseña que se sacude al rechazarla (`AuthCard.qml`).

- **Bloqueo:** usa el protocolo de bloqueo de Wayland (ext-session-lock), así que si Quickshell fallara, Hyprland mantiene la sesión bloqueada. La contraseña se verifica con PAM (`/etc/pam.d/hyprlock`). hypridle bloquea con `quickshell … ipc call lock lock` y, si el shell no responde, abre hyprlock como respaldo. Así suspender nunca deja el equipo sin bloquear. Super+L sigue pasando por `loginctl lock-session`.
- **Login:** greetd ejecuta `/var/lib/nndsk-greeter/session`, que arranca un Hyprland mínimo con `start-hyprland` (`system/nndsk-greeter/hyprland.lua`). Ese Hyprland abre `greeter.qml` y se cierra al lanzar la sesión «Hyprland (uwsm-managed)». El usuario `greeter` no puede leer la carpeta personal (700), así que `nndsk --setup-login` copia a `/var/lib/nndsk-greeter` el shell ya generado, el fondo, el avatar y los monitores de `local.lua`. Después, `nndsk-greeter-sync.path` vigila esos archivos y, cuando cambian, `nndsk-greeter-sync.service` repite la copia. El servicio de root nunca lee la carpeta personal directamente. Ejecuta `nndsk greeter-archive` con la identidad del usuario, que entrega un tar con sus propios permisos, y solo acepta archivos normales bajo `shell/` o llamados `wallpaper`, `face` o `monitors.lua`, sin rutas que escapen y con un tamaño máximo. `session`, `hyprland.lua` y `greeter.env` los escribe root desde `/usr/share/nndsk`. Solo ejecuta `/usr/bin/nndsk`, que pertenece a root. Abajo están la sesión y los botones de reiniciar y apagar, con confirmación.
- **Detalles de Quickshell:** no avisa cuando `WlSessionLock.locked` pasa a falso, así que el estado vive en `LockScreen`. Tras un rechazo cancela la sesión de greetd sin esperar la respuesta y registra un «unexpected greetd response» inofensivo.

Se probó en Hyprland anidado. El bloqueo, con configuraciones PAM de prueba (`pam_deny` y `pam_permit`) y teclas simuladas con `wtype`: rechazo, desbloqueo, nuevo bloqueo con foco en el campo y desbloqueo. El login, contra un greetd simulado (`tests/fake-greetd`) con la cadena completa (`session`, `start-hyprland`, `greeter.qml`): intento fallido, intento correcto, `start_session` con la orden de UWSM y cierre del Hyprland del login. Falta probar el login con el greetd real y la autenticación PAM real del bloqueo, que dependen del usuario.

## Bandeja y texto de bienvenida

Los menús de la bandeja (clic derecho, o clic izquierdo en los iconos que solo tienen menú) los dibuja el perfil en `TrayMenu.qml`. Es un panel de vidrio bajo el icono que lee las entradas por DBusMenu con `QsMenuOpener`. Muestra separadores, marcas, entradas deshabilitadas y submenús dentro del mismo panel, con «‹» para volver. No se usa el menú nativo de Qt, que exigía arrancar Quickshell en modo `QApplication` y no compartía el vidrio. Se probó en Hyprland anidado con los menús reales de Steam y Discord, sin activar ninguna entrada. Al principio, con un clic real el menú se cerraba al instante: el panel nacía con el puntero sobre la barra y el cierre al pulsar fuera (`HyprlandFocusGrab`) saltaba enseguida. Ahora ese cierre se arma 250 ms después de abrir, en todos los paneles que se abren desde la barra. El usuario confirmó que los menús funcionan.

Hyprland no dibuja su texto ni su logo de fondo (`misc.disable_splash_rendering` y `disable_hyprland_logo` en `minimal-windows.lua`). La frase sobre el fondo de pantalla la dibuja hyprpaper. `nndsk` añade `splash = false` al principio de `hyprpaper.conf`, conserva el fondo elegido y crea el archivo con el fondo por defecto si falta. hyprpaper lee el archivo al arrancar.

## Capturas de pantalla

El módulo `config/minimal-screenshots.lua` está preparado para cargarse después de los atajos de CachyOS al migrar. `Print` abre Slurp para seleccionar una región. `Super+Print` captura el monitor enfocado. Grim escribe la imagen y wl-clipboard la publica como PNG solo al terminar. Cancelar con Esc conserva el contenido anterior del portapapeles.

En Hyprland anidado se verificaron el registro de los dos atajos, la captura del monitor, una captura de geometría controlada y la cancelación real del selector. Queda por probar la selección manual y los atajos físicos al activar el perfil habitual.

## Estado de red

La barra lee NetworkManager a través de Quickshell. Muestra Ethernet cuando detecta un enlace cableado activo y Wi-Fi cuando hay una conexión inalámbrica activa. El texto no confunde un enlace activo con conectividad plena si NetworkManager informa acceso limitado o un portal. Se verificó Ethernet con el equipo conectado. Wi-Fi y desconexión física quedan pendientes de una prueba cuando estén disponibles.

## Vidrio para el shell

- Mantener Nautilus y Kitty con el fondo opaco compartido. Usar vidrio graphite para controles y superficies temporales del shell, empezando por el launcher. La barra superior es transparente, con texto claro para fondos oscuros y texto oscuro si Quickshell inicia con `NNDSK_LIGHT_BAR=1`. El dock de la referencia sirve como guía para el vidrio de las superficies flotantes.
- **Kawase elegido para el lanzador.** Se comparó con acrílico usando Super+Espacio en la sesión real. Kawase dio el acabado más uniforme y estable según el usuario. El lanzador mantiene el tinte graphite al 58 %, 18 px de radio y un borde claro tenue. El módulo `config/minimal-glass.lua` activa Kawase por namespace, con una sola lista para todas las superficies. El lanzador está en la prueba en vivo y la barra transparente se validó en Hyprland anidado con fondos de prueba claros y oscuros. [Opciones de Hyprland 0.57](https://wiki.hypr.land/0.57.0/configuring/core/config-options/#blur-variants)
- El indicador de volumen usa una cápsula de vidrio al 38 % bajo la barra superior, con un icono de altavoz, una línea continua y el porcentaje. Mantiene el desenfoque Kawase de las superficies flotantes. Aparece al cambiar el volumen o el silencio de la salida activa y se oculta en 1,4 segundos. Su capa está en la misma lista de `config/minimal-glass.lua`.
- Los avisos se apilan bajo la barra y muestran hasta tres tarjetas con icono, mensaje y acciones. El tinte graphite al 42 %, el reflejo superior y el borde fino se probaron en fondos claros y oscuros. El indicador de volumen se desplaza debajo de la pila si coinciden en el mismo monitor. El servicio solo se habilita con `NNDSK_NOTIFICATIONS=1`. En D-Bus aislado se verificaron entrega, acciones, cierre y expiración. La sesión habitual conserva a Noctalia como dueño de las notificaciones.
- El prototipo admite `NNDSK_OPAQUE_LAUNCHER=1` al iniciar Quickshell. Queda por completar la revisión de contraste y fluidez de Kawase en ambos monitores físicos a 144 Hz antes de la migración. [Guía de materiales de Apple](https://developer.apple.com/design/human-interface-guidelines/materials)

## Alternativas de refracción

HyprGlass es el efecto preferido para las superficies flotantes. Kawase es el respaldo y sigue siendo el efecto activo del lanzador temporal. Se compiló [HyprGlass](https://github.com/hyprnux/hyprglass/tree/309fffbbbbaac5f1c32791594d4e6e2d73d4ceca) en un directorio temporal contra los encabezados de Hyprland 0.57.2. Las pruebas del proyecto pasaron y su diagnóstico informó coincidencia de versión y shaders listos.

La comparación usó el mismo perfil de Quickshell y el mismo fondo en Hyprland anidado. El plugin se restringió al namespace de notificaciones y su configuración se aplicó con una recarga del compositor de prueba. Con el tinte original al 42 %, HyprGlass dejó pasar siluetas más definidas que Kawase y redibujó la tarjeta al mover el fondo. Se comprobó la descarga del plugin. La ventana anidada se abrió en HDMI-A-1 y la ventana de juego en DP-3 conservó el foco.

La configuración opcional `config/minimal-hyprglass.lua` aplica el mismo material al lanzador, al indicador de volumen y a las notificaciones. Se carga después del plugin y conserva las reglas Kawase para cuando el plugin está ausente. Se verificaron los tres elementos juntos en HDMI, con PipeWire y D-Bus privados. A 1120 px el lanzador puede cubrir parte de un aviso. En la vista de 1520 px se mantuvieron separados. La barra superior permanece transparente. La sesión habitual aún usa Kawase y Noctalia. La medición de rendimiento a 144 Hz se pospone hasta completar el perfil, por preferencia del usuario. La compilación se volverá a comprobar cuando cambie la versión de Hyprland. [HyprLiquid](https://github.com/zaregototsukai/hyprliquid) queda como segunda alternativa sin probar.

## Revisar el tema en un destino temporal

Desde la raíz del repositorio, con chezmoi instalado:

```bash
preview_dir=$(mktemp -d)
chezmoi --source "$PWD/chezmoi" --destination "$preview_dir" apply
```

Los archivos generados quedan bajo el destino temporal. Para probar el perfil de Quickshell en una sesión aislada, apuntar `quickshell --path` a `$preview_dir/.config/quickshell/minimal-desktop`. Abrir el lanzador con **Buscar** en la barra o con `quickshell --path "$preview_dir/.config/quickshell/minimal-desktop" ipc call launcher toggle`. El atajo global se integrará al migrar el shell.

## Contrato de nndsk

Desde la raíz del repositorio, con chezmoi disponible:

```bash
./nndsk --preview
```

El instalador trabaja en dos etapas separadas, cada una con vista previa, respaldo y restauración. Con `--destination DIRECTORIO` se puede ensayar en otro destino existente. Cada aplicación imprime la ruta de su respaldo. `--restore RUTA` recupera ese estado y se niega si detecta cambios posteriores.

```bash
./nndsk --apply                 # archivos, entradas y preferencias
./nndsk --preview-session       # diff del cambio de sesión
./nndsk --activate              # reemplaza el arranque de Noctalia en la próxima sesión
./nndsk --restore /ruta/al/respaldo
```

**Perfil (`--apply`).** Escribe con chezmoi la configuración completa de Hyprland (`hyprland.lua` y todos los módulos de `hypr/config`), Quickshell, servicios y temas. Antes de escribir nada, renderiza el perfil en una carpeta temporal y ejecuta `Hyprland --verify-config`: si Hyprland lo rechaza, no aplica nada. Después edita, sin duplicar, los archivos que pertenecen al usuario:

| Archivo | Cambio |
| --- | --- |
| `hypr/config/local.lua` | Se crea solo si falta, con la distribución de monitores de la sesión en curso. Nunca se sobrescribe |
| `hypr/hyprpaper.conf` | `splash = false` al principio; se conserva el fondo elegido |
| `gtk-4.0/gtk.css` | `@import url("nndsk-nautilus.css");` al final, después del tema activo |
| `kitty/kitty.conf` | `include nndsk-graphite.conf` al final, después del esquema base |
| `mimeapps.list` | `inode/directory=org.gnome.Nautilus.desktop` en `[Default Applications]` |

También escribe en dconf `icon-theme` (`Nndsk-Graphite`) y la vista de lista pequeña de Nautilus. El respaldo guarda el valor previo de cada clave. Si la clave no estaba definida, la restauración la vuelve a dejar sin definir. En un destino distinto del directorio personal, dconf usa un bus D-Bus propio y una base dentro del destino.

**Sesión (`--activate`).** Exige que el perfil ya esté aplicado. En el directorio personal también exige las unidades de los paquetes y un Quickshell compilado para el Qt instalado. Habilita para `graphical-session.target` las unidades `hyprpolkitagent`, `hyprpaper`, `hypridle`, `minimal-desktop-quickshell` y `nndsk-clipboard`, como enlaces en `graphical-session.target.wants` (igual que `systemctl --user enable`) para que el respaldo los cubra. No toca la configuración de Hyprland, que ya escribió el perfil sin Noctalia. Un respaldo del perfil anterior a las unidades no se puede restaurar mientras estén habilitadas. El procedimiento y la vuelta atrás están en [historia/MIGRATION.md](historia/MIGRATION.md).

`tests/rehearse-install` ensaya ambas etapas en un directorio temporal que imita un CachyOS recién instalado, sin tocar el directorio personal ni su dconf. Cubre vista previa sin escritura, aplicación, segunda ejecución sin cambios, activación, el orden de restauración (primero la sesión y después el perfil), conflictos, fallo parcial con restauración de archivos y dconf, y rechazo de enlaces. Requiere chezmoi en `PATH`.

La vista previa sobre el directorio personal del equipo de prueba no propone cambios en entradas ni en dconf porque ya se integraron a mano. Solo crearía los archivos nuevos e inertes del shell, la sesión y los servicios.

## Quickshell y Qt

Quickshell usa APIs privadas de Qt y debe compilarse con la misma versión de Qt que ejecuta. El paquete de los repositorios (0.3.2-1.1, compilado el 8 de octubre de 2026) se compiló con Qt 6.12.0. El equipo tiene Qt 6.12.1 y Quickshell avisa que puede fallar. El 29 de noviembre los repositorios aún no ofrecían una recompilación.

`nndsk --preview` lee la versión de Qt guardada en `/usr/bin/quickshell` y avisa si no coincide con `qt6-base`. `--activate` se niega en ese caso. `packages/rebuild-quickshell` recompila el PKGBUILD oficial de Arch (fijado en la versión 0.3.2) contra el Qt instalado, como usuario normal y sin instalar nada. Usa el pkgrel local `1.2`, que reemplaza al del repositorio (1.1) y queda por debajo de la recompilación oficial esperada (2 en Arch, 2.1 en CachyOS). Repetir la comprobación tras cada actualización de Qt.

## Agente polkit

Noctalia enlaza `libpolkit-agent-1` y es hoy el agente de autenticación gráfico. No hay otro agente instalado. Las autenticaciones con `pkexec` de esta sesión las atendió Noctalia. Al retirarlo, el perfil usa `hyprpolkitagent`, un paquete del repositorio con su propia unidad de usuario e independiente del shell. Se habilita solo en `--activate`, así nunca hay dos agentes registrados.

## Incidente con HyprGlass (29 de noviembre de 2026)

`packages/build-hyprglass` compila HyprGlass 309fffb contra Hyprland 0.57.2 y lo instala en `~/.local/lib/nndsk/hyprglass.so`. Cargado con `hyprctl plugin load` en la sesión real, funcionó sin problemas. Después se añadió a `minimal-hyprglass.lua` una llamada a `hl.plugin.load`. Mientras carga plugins (`CConfigManager::handlePluginLoads`), Hyprland vuelve a ejecutar la configuración Lua. El módulo aún no veía `hl.plugin.hyprglass` y volvía a pedir la carga. La recursión desbordó la pila (SIGSEGV), primero en la sesión en vivo y luego en cada inicio de sesión.

La recuperación se hizo desde la TTY3: se renombró el plugin a `hyprglass.so.disabled` y se restauró el respaldo de sesión que añadía el `require`. `Hyprland --verify-config` volvió a dar `config ok`. El módulo ya no llama a `hl.plugin.load` y `--activate` no lo carga.

HyprGlass sigue aprobado como material principal. Se probaron tres variantes en un Hyprland anidado en HDMI-A-1, sin quitar el foco a la sesión:

| Variante | Resultado |
| --- | --- |
| A. `hl.plugin.load(ruta)` sin condiciones, como indica el README de HyprGlass | Carga y configuración aplicadas, sin fallos durante 20 s |
| B. El cargador del incidente, condicionado a que `hl.plugin.hyprglass` no exista | SIGSEGV al arrancar. Reproduce el fallo |
| C. `hl.plugin.load(ruta)` en cada ejecución, condicionado solo a que el archivo exista | Sin fallos al arrancar, en dos recargas, en la recarga automática, sin archivo y en la primera carga durante una recarga |

La condición de B recurre porque Hyprland aún no publica `hl.plugin.hyprglass` en la segunda ejecución de la configuración. Hyprland omite un plugin ya cargado, así que repetir la llamada es seguro. `minimal-hyprglass.lua` usa la variante C y `--activate` vuelve a cargarlo después de los módulos del shell. Si el archivo del plugin no existe, el perfil usa Kawase.

## Configuración completa de Hyprland

Desde el 30 de noviembre de 2026 el perfil es dueño de toda la configuración de Hyprland, para poder partir de un CachyOS sin escritorio. Todos los módulos son propios del perfil (`config/minimal-*`): `minimal-apps` (apps de los atajos), `minimal-session` (arranque), `minimal-behavior` (entrada, gestos, rendimiento y animaciones), `minimal-windows` (aspecto), `minimal-keys` (atajos) y `minimal-rules` (reglas de ventanas y del espacio de juegos). Al principio se partió de la plantilla de CachyOS (`cachyos-hypr-noctalia` 1.2.6, GPL-1.0-only). El 30 de noviembre de 2026 esos 11 módulos se reescribieron desde cero, con estructura y redacción propias, para publicar el proyecto bajo MIT. Se comprobó que el comportamiento no cambió: en Hyprland anidado, las mismas 99 combinaciones de teclas, animaciones, reglas de espacios y opciones efectivas; en un intérprete de Lua con un `hl` simulado, la misma acción en cada atajo. Después, las reglas de juegos dejaron de forzar la pantalla completa en las ventanas `steam_app_*` (estiraba los launchers, como Battle.net desde Faugus, y sus menús): los juegos de Proton la piden solos, las que se etiquetan como juego (`xdg_tag`) la siguen recibiendo y Super+F la pone a mano. Antes, la pantalla completa forzada había quedado solo para ventanas en mosaico (los menús y avisos de Wine, flotantes y con la misma clase y título que el juego, se estiraban al monitor) y ya no se centran a la fuerza las ventanas sin título de Steam ni las flotantes de programas `.exe`: Wine las ubica junto al cursor o al icono. Las únicas diferencias de la reescritura son intencionadas: la barra de grupos pasa a la paleta graphite y se quitaron reglas sin efecto (apps de KDE que no se instalan y anulaciones de opacidad, que ya es 1). Al aplicar el perfil, `nndsk` retira los restos que ya no se cargan, con su respaldo como cualquier otro cambio: los 11 módulos de la plantilla en `~/.config/hypr/config/` y los temas GTK de Noctalia (`noctalia.css`, `noctalia-extensions.css`), cuyas importaciones también quita de `gtk.css`. `monitors.lua` usa una regla genérica, y la distribución de cada equipo va en `config/local.lua`. `hyprland.lua` carga ese archivo solo si existe (`package.searchpath`).

Se probó en Hyprland anidado con la configuración completa renderizada: `config ok`, sin errores ni atajos duplicados, con los atajos del shell cargados, espacios 1–5 desde el arranque y 6–10 al añadir una salida. Los espacios ahora se reparten también en `hyprland.start` y al cambiar los monitores: al leer la configuración durante el arranque todavía no hay monitores.

## Rendimiento del shell (1 de diciembre de 2026)

Quickshell usaba unos 425 MB de RAM tras 40 minutos en el equipo del usuario, con un uso de CPU casi nulo en reposo (0,08 %, unos 9 cambios de contexto por segundo; el monitor del sistema lee `/proc` directamente). El problema era solo la memoria. Datos de partida: el paquete de Arch ya enlaza jemalloc; el proceso tiene unos 50 hilos; el shell crea 14 ventanas de capa al arrancar, ninguna con carga diferida.

`scripts/measure-shell` mide la memoria del shell en un Hyprland anidado con una carpeta personal aislada, en reposo y después de abrir cada panel una vez (RSS en MB, y el tiempo de CPU del proceso). Resultados, de uno en uno y acumulados:

| Configuración | Reposo | Tras abrir los paneles |
| --- | --- | --- |
| Shell sin cambios (OpenGL, jemalloc por defecto) | 253 | 314 |
| + `dirty_decay_ms:500`, `muzzy_decay_ms:0` | 237 | 277 |
| + `narenas:2` | 187 | 204 |
| + backend Vulkan (`nndsk-shell`) | **141** | **159** |

En total, casi la mitad, con el mismo tiempo de CPU (0,31 s frente a 0,33 s al arrancar; 0,54 s frente a 0,60 s tras usar los paneles).

- **Arenas de jemalloc (`narenas:2`), el mayor ahorro.** jemalloc crea por defecto 4 arenas por núcleo, y cada una retiene sus páginas libres. Con unos 50 hilos, la memoria propia del proceso (anónima) era de 104 MB en reposo y bajó a 38 MB. Se probaron 1, 2 y 4 arenas: 1 deja 159 MB tras el uso, 2 deja 148 y 4 deja 163. El decaimiento (`dirty_decay_ms:500`) recorta además unos 20 MB tras el uso: Quickshell [documenta](https://git.outfoxxed.me/poz/quickshell/commit/a8506edbb931867d881d5b854f7d15cb74e9086f) que su motor QML y el recargador fragmentan el heap.
- **Vulkan.** `nndsk-shell` (en `~/.local/bin`) lanza Quickshell con `QSG_RHI_BACKEND=vulkan` solo si hay un controlador Vulkan real (AMD, Intel o NVIDIA) y un nodo de render. Si Quickshell falla en sus primeros 10 s con Vulkan, deja la marca `~/.local/state/nndsk/no-vulkan` y arranca con el backend por defecto; si también falla sin Vulkan, el culpable era otro y no deja la marca. `nndsk doctor` avisa si la marca existe. `NNDSK_RHI=opengl|vulkan` fuerza un backend. El lanzador existe para que un equipo sin Vulkan, o un controlador roto tras una actualización, nunca deje la sesión sin shell ni sin login.
- **Descartado con medición.**
  - Renderizado por software: bajaba a 121 MB, pero Qt no dibuja `ShaderEffect` con ese backend y el shell usa `MultiEffect` en el desenfoque del bloqueo y en el Dock.
  - Carga diferida de los paneles con `LazyLoader`: ganaba 8 MB en reposo y nada tras usarlos (la ventana se destruye, pero el RSS no baja: QTBUG-105915), con unos 23 ms de latencia en la primera apertura de cada panel.
  - Quitar el tema de plataforma `qt6ct`: no cambió nada (234 frente a 233 MB).
  - `hyprpaper`: sus 105 MB de RSS son 71 MB de bibliotecas compartidas de Mesa (LLVM y gallium, las que ya usan Quickshell y Hyprland); su memoria propia es de 36 MB.
- **Observado.** Abrir el selector de fondos por primera vez suma unos 31 MB con cualquier configuración de jemalloc y en cualquier orden de apertura, y los otros cinco paneles suman menos de 5 MB entre todos. Con `narenas:2` baja a unos 15. Las miniaturas ya usan `sourceSize`, `cache: false` y carga asíncrona, y no se cargan bibliotecas nuevas: es memoria dinámica del primer uso del selector.

## Resistencia a actualizaciones (2 de diciembre de 2026)

Quickshell se compila para una versión de Qt y HyprGlass para una de Hyprland, así que una actualización de Arch puede romperlos. Tres protecciones, todas con prueba en la CI:

- **El login nunca deja fuera** (`tests/greeter-session`). `system/nndsk-greeter/session` ejecuta el login gráfico y, si Hyprland se cae, termina con error, o Quickshell sale con un código distinto de cero (`hyprland.lua` deja la marca `failed` en una carpeta temporal), pasa a `agreety`, el login de texto de greetd, en la misma pantalla. Un inicio de sesión correcto no activa el respaldo: Quickshell sale con 0 tras lanzar la sesión (`Greetd.launch(…, true)`). Una salida en menos de 3 s también cuenta como fallo. Para que llegue al login tras `nndsk update`, `nndsk doctor` y el instalador comparan ahora `session` y `hyprland.lua` instalados con los del paquete (antes solo el vigilante los reinstalaba, y solo cuando cambiaba algo de la cuenta).
- **HyprGlass solo si coincide** (`tests/hyprglass-loader`). `minimal-hyprglass.lua` compara la versión registrada por `build-hyprglass` con `pacman -Q hyprland` y no carga un plugin de otra versión (se usa Kawase hasta recompilar). Sin registro de versión o sin pacman, carga como antes.
- **El aviso de pacman dice qué falta** (`tests/pacman-hook`). `packaging/nndsk-pacman-hook` comprueba como root la versión de Qt dentro del ejecutable de Quickshell, la misma comprobación que `nndsk doctor`, y avisa solo si no coincide («ANTES de reiniciar…»); y si Hyprland cambió, avisa de HyprGlass. Si todo está bien, no dice nada.

## Lupa del Dock (2 de diciembre de 2026)

Al pasar el puntero por el Dock, el icono de debajo crece hasta `[dock] magnification` veces (1,5 por defecto; 1 la desactiva) y sus vecinos menos, según la distancia (coseno suave, alcance de 2,4 iconos). En alto, la cápsula de vidrio crece solo la mitad que el icono más grande (`shelfGrowth = 0.5`) y los iconos, apoyados abajo, asoman por encima de ella (v1.24); con `1` crecería igual que el icono (v1.18) y con `0` no cambiaría (v1.19). La altura de la cápsula y la del tooltip solo dependen de si el puntero está dentro (`hoverBlend`, propiedad `growth`), nunca de dónde está la lupa: antes dependían de la altura del icono más grande en ese instante y la cápsula subía y bajaba al pasar de un icono a otro (en el Hyprland aislado, el borde superior queda en el mismo píxel con la lupa en cualquier icono, v1.25). Para que el icono que sobresale no pierda el puntero, la máscara de entrada incluye la cápsula y la fila de iconos, y los `HoverHandler` van en ambas (ancestros de los iconos).

- **Ancho fijo mientras el puntero está dentro (v1.23).** Como macOS: al entrar, la cápsula se ensancha **una sola vez** hasta el ancho que la lupa necesita en el peor caso (`maxExtra`, calculado una vez por cambio de lista de apps muestreando la lupa en cada punto del Dock) y no vuelve a cambiar mientras el puntero esté dentro; hay espacio de sobra y no hay desplazamientos de layout. Lo que sobra va repartido entre los huecos (`slackPerGap`), así que al mover el puntero solo cambia qué icono está grande. `hoverBlend` (0 a 1, 140 ms) anima la entrada y la salida, y `lensU` suaviza el movimiento de la lupa (60 ms). Antes el ancho seguía cada movimiento y los iconos se corrían bajo el cursor. En el Hyprland aislado, la cápsula midió lo mismo con la lupa en el icono central, el primero y el último.
- **Descartado:** (v1.19) la repisa fija en altura con los iconos sobresaliendo; (v1.21) la lupa pegada al cursor resuelta por bisección. Están en las etiquetas `v1.19` y `v1.21`.
- **Geometría.** La ventana del Dock es del tamaño máximo (transparente) y solo reserva el espacio en reposo (`exclusiveZone`), así las ventanas no se mueven al pasar el puntero. `mask: Region { item: pill }` deja pasar los clics fuera de la cápsula. Con `magnification = 1` la ventana mide 260×58, como antes.
- **El nombre aparece al instante** (`showDelay: 0`) y el globo espera 120 ms antes de ocultarse (`hideDelay`): al pasar entre dos iconos solo cambia de texto y de sitio. Sin esa gracia, un barrido continuo costaba 1,47 s de CPU cada 4 s; con ella, unos 0,5 s (en reposo, 0 a 0,01 s).
- **Error corregido de paso.** La lista de apps del Dock se calculaba antes de que `DesktopEntries` terminara de cargar y quedaba vacía en un escritorio sin ventanas. Ahora depende de la carga de las apps instaladas.

## Refactorización del shell (3 de diciembre de 2026)

- **`GlassSurface.qml`** reemplaza diez copias del fondo de vidrio (rectángulo translúcido con borde fino) de los paneles, menús, globos y el Dock: el aspecto del vidrio se ajusta en un solo sitio. Solo cambia el radio y, en el Lanzador opaco, el color (`tint`). Comprobado en el Hyprland aislado: el Lanzador, el centro de control y el Dock se ven igual.
- **`DockTile.qml`** es un icono del Dock (imagen con esquinas redondeadas, punto de app abierta, ratón). No conoce la lupa: recibe `zoom` y emite `pointerChanged`, `activated`, `launched` y `menuRequested`. `Dock.qml` bajó de 371 a 290 líneas y se queda con la lupa y el diseño de la fila. Comprobado: el borde superior de la cápsula sigue en el mismo píxel con la lupa en cualquier icono.
- **`DockLens.qml`** es la matemática de la lupa, sin interfaz ni compositor: centros en reposo, aumento de cada icono (`bump`, coseno suave), ancho máximo (`maxExtra`), espacio extra por hueco (`slackPerGap`) y alto (`growth`). El Dock solo la dibuja. `Dock.qml` bajó a 215 líneas. Como no depende de Hyprland, `tests/dock-lens` la prueba con `qml` en modo sin pantalla (20 comprobaciones, también en la CI), sobre todo el invariante de que **con el puntero dentro la fila ocupa siempre el mismo ancho con la lupa en cualquier punto** (error máximo 0,0000 px); al romper a propósito la fórmula del espacio entre iconos, la prueba falla con 3,44 px de error. La propiedad `animated` la apaga para que los valores sean inmediatos. De paso se quitó un resto de la v1.18: el ancho de la ventana sumaba dos veces el margen de la lupa. Comprobado en el Hyprland aislado: la cápsula sigue de x=246 a x=553 y con el borde superior en y=106 en cualquier posición.

## Recarga del shell al actualizar (2 de diciembre de 2026)

Al instalar v1.27, que añadió componentes QML nuevos (`GlassSurface`, `DockTile`, `DockLens`), el instalador avisó «Quickshell no confirmó la recarga». Causa real: Quickshell se recarga solo al cambiar cada archivo y lo hizo a mitad de la escritura, con `Launcher.qml` ya nuevo y `GlassSurface.qml` aún sin escribir (`GlassSurface is not a type`). Esa recarga falla y no se repite sola: el shell siguió con la configuración anterior en memoria (no se perdió ni la barra ni el Dock) hasta que se pidió otra. El instalador pedía esa recarga por IPC una sola vez; ahora la pide hasta cuatro veces en unos 6 s, con los archivos ya completos, y si de verdad no carga, muestra las líneas `caused by` del registro de Quickshell. La recarga manual por IPC (`quickshell --path ~/.config/quickshell/minimal-desktop ipc call shell reload`) funcionó a la primera.

## Iconos de apps sin icono en el Dock (2 de diciembre de 2026)

Un juego de Faugus (Wine/Proton) abre ventanas con clases como `steam_app_faugus5dd8f7d6`: no tienen `.desktop` ni el `steam_icon_<id>` que Steam instala, y el Dock caía al icono genérico gris `application-x-executable`, que no se leía. El icono de Battle.net tampoco existe en Faugus: `games.json` apunta a `battlenet.png`, pero solo hay un `icon_temp.png`. `DockModel.iconFor` ahora devuelve vacío cuando el tema no tiene el icono (`Quickshell.iconPath(name, true)`) y `DockTile` dibuja un **icono de letra**: la inicial de la app sobre una placa sobria (saturación 0,30, luminosidad 0,30) con un tono estable derivado del nombre de la clase, y un borde fino. Sirve para cualquier app sin icono, presente o futura. Comprobado en el Hyprland aislado con ventanas de clase `steam_app_faugus…` y una clase inventada: se ven como «B» y «Z» y responden a la lupa.

**El icono real del juego (v1.30).** Los programas de Wine no instalan su icono en el tema, pero lo llevan dentro del `.exe`. `internal/exeicon` lo extrae con código propio, sin dependencias: lee con `debug/pe` la sección `.rsrc`, toma el primer `RT_GROUP_ICON` (el de menor id, como hace Windows), elige la imagen más grande y con más color, y devuelve un PNG (los de Vista ya son PNG; los antiguos son BMP de 32 o 24 bits con máscara AND, que se convierten con la orientación correcta). `nndsk exe-icon --pid N` liga el proceso con su `.exe` por su `cmdline` (ruta de Windows) y su `WINEPREFIX` (la ruta se traduce sin distinguir mayúsculas y siguiendo `dosdevices`), y guarda el PNG en `~/.cache/nndsk/exe-icons` con una clave que incluye el tamaño y la fecha del archivo (si el juego se actualiza, se vuelve a extraer); un programa sin icono se recuerda para no reintentarlo. El Dock lo pide en segundo plano con `ExeIcons.qml` (una consulta por app, de una en una) y prueba los procesos de las ventanas de la app de menor a mayor PID, quedándose con el primero que tenga icono (estable aunque cambie la ventana activa): el escritorio de Wine, `explorer.exe /desktop`, suele tener el PID más bajo y no tiene icono; con «el más antiguo» (v1.30) se anotaba como sin icono y se mostraba la letra aunque Battle.net y WoW del mismo grupo sí lo tenían (v1.31). Hyprland solo rellena el PID de una ventana (`lastIpcObject`) al refrescar: se pide una vez por ventana. Si no hay icono, sigue la letra. Probado con el `Battle.net.exe` real (PNG de 256×256 con transparencia, el logo de Battle.net), con ejecutables sintéticos en la CI y en el Hyprland aislado con un proceso que se hace pasar por Wine: el Dock muestra el logo.

Segunda carrera en la recarga (v1.31): al instalar v1.30, `DockModel.qml` se escribió 4 ms antes que `ExeIcons.qml` y la recarga automática falló; una recarga posterior sí cargó (6 s después), pero el instalador avisó igual. El reintento de v1.28 reiniciaba la hora de referencia en cada petición por IPC, así que una recarga correcta registrada entre dos peticiones quedaba fuera de la búsqueda siguiente, y tras la última petición no volvía a comprobar. Ahora la hora de referencia no se mueve (se escribe todo antes de empezar a esperar) y se comprueba una vez más al final.


## Rebote al abrir una app (2 de diciembre de 2026)

Al abrir desde el Dock o desde Spotlight una app anclada y sin ventanas, su icono salta (22 px con iconos de 40, un salto cada 640 ms) hasta que aparece su ventana; siempre termina el salto en curso.

- **`DockBounce.qml`** guarda el estado y el reloj, fuera de los iconos: la lista del Dock recrea todos sus iconos con cada cambio de ventanas y una animación dentro de `DockTile` se cortaría. El reloj (`FrameAnimation`) solo corre mientras algo rebota. `DockModel` lo comparte con todos los monitores.
- **Cuándo termina:** la app tiene ventana, sale del Dock, aparece una app nueva sin anclar (suele ser la misma, con una clase de ventana distinta de su `.desktop`) o pasan 20 s (apps que arrancan en la bandeja).
- **Solo salta la imagen** (`face` en `DockTile`): la zona del ratón no se mueve, así el puntero no entra y sale con cada salto. El nombre se oculta mientras tanto. La ventana del Dock (transparente) es 22 px más alta para que quepa el salto con la lupa al máximo; el espacio reservado no cambia.
- **Límite:** los juegos abiertos desde otro lanzador (Battle.net desde Faugus) no rebotan, porque no tienen icono en el Dock hasta que abren su ventana.
- **Comprobado** con `tests/dock-bounce` (16 comprobaciones, también en la CI) y dibujando el Dock en un Quickshell sin pantalla, con una ventana normal en lugar de `PanelWindow`. No se probó en el Hyprland anidado: el usuario estaba jugando.

## Recarga del shell: la causa de fondo (2 de diciembre de 2026, v1.33)

Al instalar v1.32 volvió el aviso («DockBounce is not a type») y el shell siguió con la configuración anterior. Reproducido en un Quickshell sin pantalla (`QT_QPA_PLATFORM=offscreen`, `XDG_RUNTIME_DIR` propio y corto), con dos causas:

- **El recuadro de Quickshell tras una recarga deja sordo su IPC.** Mientras está abierto, cualquier `ipc call` responde «Not ready to accept queries yet.» **y sale con 0**. El instalador contaba esas peticiones como buenas y nunca llegaba a tocar `shell.qml`, que sí recarga en ese estado. Con `QS_NO_RELOAD_POPUP=1` el IPC responde siempre.
- **La carrera de escritura.** Quickshell recarga al cambiar cada archivo y chezmoi los escribe de uno en uno.

Cambios:

- El instalador llama a `shell hold` (`Quickshell.watchFiles = false`) antes de escribir, y a `shell reload` al terminar: una sola recarga, con todo escrito. La recarga devuelve la vigilancia; si el instalador se corta, vuelve al minuto. También al restaurar un respaldo. Con un shell anterior, sin `hold`, sigue el camino de antes.
- Una orden por IPC solo cuenta si sale con 0 **y no responde nada** (`ipcAccepted`); si no, se toca `shell.qml`.
- `nndsk-shell` exporta `QS_NO_RELOAD_POPUP=1` (desde el siguiente inicio de sesión). Los errores de recarga quedan en el registro.
- **Bloqueo de pantalla.** `hypridle` bloquea por el mismo IPC: con el recuadro abierto, la orden no hacía nada, salía con 0 y `hyprlock` no entraba como respaldo. `lock_cmd` pregunta ahora `isLocked` (desde el siguiente inicio de sesión).

Observado: la recarga automática de Quickshell 0.3.2 pierde a veces un cambio aunque la vigilancia esté activa (entre 2 y 4 de cada 6 ediciones seguidas a una recarga, con y sin `hold`). La petición por IPC cargó los archivos nuevos en las 24 corridas.

**Error de la v1.33, corregido en la v1.34.** `shell.qml` usaba `Timer` sin importar `QtQuick` y no cargaba: el shell en marcha siguió en memoria, pero un inicio de sesión nuevo se habría quedado sin shell. La prueba de entonces copiaba el bloque IPC a un archivo que sí tenía la importación. `tests/shell-load` (también en la CI) pasa `qmllint` a todos los archivos y carga el `shell.qml` completo en un Quickshell sin pantalla, con `PanelWindow` sustituido por una ventana normal, y le pide `hold` y `reload`. Rechaza la v1.33 por las dos vías. Regla: la etiqueta se publica después de que pase la CI.

## Fecha y calendario (v1.35)

La barra muestra la fecha junto a la hora («mié 2 dic  23:19»). El centro de notificaciones lleva arriba el calendario del mes (`CalendarCard.qml`), siempre de seis semanas para que no cambie de alto. Las flechas o la rueda cambian de mes, un clic en el título vuelve al actual y al abrir el centro se empieza siempre en el mes actual. El cálculo está aparte, en `CalendarMonth.qml` (`tests/calendar`, en la CI). Los nombres y el primer día de la semana salen de `LC_ALL`, `LC_TIME` o `LANG`, en ese orden, y no del idioma del sistema. Usa el reloj por minutos que ya tenía el shell: sin procesos ni temporizadores nuevos, y los días solo se recalculan al cambiar de mes. No hay eventos ni feriados.

## Un solo vidrio y velo del centro de notificaciones (v1.36)

Había tres opacidades según el panel (0,58, 0,42 en los avisos y 0,38 en el volumen) y dos superficies que no usaban `GlassSurface`. Ahora hay **un material para todas las superficies** (`surfaceOpacity` 0,58, `palette.glass`) y otro más ligero solo para los botones que van encima (`controlOpacity`, `palette.controlGlass`). Los avisos y el volumen también usan `GlassSurface`. Regla: una superficie nueva usa `GlassSurface` sin `tint` y el ajuste `nndsk-glass`.

- **Desenfoque.** `nndsk-glass` pasa de `blur_strength` 0,5 y 2 pasadas a 1,2 y 3: con una ventana de texto detrás, las letras competían con las del panel. Vale para todas las superficies.
- **Texto secundario.** Sobre vidrio usa `glassMutedText`, más claro que `mutedText`.
- **Velo.** `NotificationScrim.qml` oscurece el fondo tras el centro y solo existe mientras está abierto. Es una capa Top, bajo el centro, que no cubre la barra y deja pasar los clics. El ajuste `nndsk-veil` de HyprGlass, en modo `alpha`, desenfoca según la opacidad de cada punto, y por eso se desvanece con el degradado. Una regla `blur` de Hyprland lo corta en una línea (probado). Sin HyprGlass, el velo solo oscurece.
- **Límite.** Los paneles sin velo sobre una ventana totalmente blanca quedan en un contraste calculado de ~3,3 (antes ~2,0 en los avisos).

Probado en Hyprland anidado con una página blanca con texto detrás: centro (dos aperturas), avisos y centro de control. El consumo de GPU del desenfoque no se midió.
