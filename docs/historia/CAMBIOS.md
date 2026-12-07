# Historial de cambios

Qué cambió, por qué y qué se midió, en el orden en que se escribió. El estado actual está en [PROFILE.md](../PROFILE.md).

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

## Refactorización del shell (2 de diciembre de 2026)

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

## Instalación de todo o nada (v1.37)

- Cerrar la terminal, Ctrl+C o un `kill` mientras se escribe una etapa la deshacen. Antes quedaban los archivos a medias y `--restore` rechazaba el respaldo.
- Si deshacer también falla, se dice y se indica el respaldo. Antes se anunciaba que todo estaba restaurado.
- Tras un corte sin aviso (`kill -9`, apagón), `--restore` acepta el respaldo y guarda en `reemplazados/` lo que sustituye.
- `tests/rehearse-install` provoca los tres casos.

## Piezas comunes del shell (v1.38)

- `OutsideClose`, `FocusedScreen` y `CloseButton` reúnen código que estaba copiado en varios paneles; `Theme` da nombre a los radios compartidos.
- `minimal-glass.lua` tiene la única lista de capas de vidrio, para el desenfoque Kawase y para HyprGlass. Reemplaza tres módulos, que el instalador retira.
- Sin cambio visual: las llamadas a Hyprland y las imágenes de los paneles renderizados sin pantalla coinciden con las de v1.37.

## Mantenimiento tras la auditoría (v1.40)

- **Instalador.** Al salir de la interfaz, las señales se siguen capturando mientras se deshace la etapa. Antes un tercer Ctrl+C o cerrar la terminal la dejaba a medias.
- **Login.** El shell se intercambia de forma atómica (`RENAME_EXCHANGE`). `--setup-login` guarda siempre la configuración de greetd que no sea la del perfil, y `--restore-login` la devuelve, se puede repetir y no toca una configuración ajena. Una imagen de más de 32 MiB se omite con un aviso en vez de impedir la sincronización. Los archivos se escriben a disco antes de renombrarlos.
- **Actualización.** Si `vercmp` falla se dice, en vez de anunciar que está al día.
- **Shell.** Un aviso expira aunque lleguen otros: con un array como modelo se recreaban todas las tarjetas. Con hyprlock activo, pedir el bloqueo al shell lo cerraba: Hyprland lo rechaza y Quickshell 0.3.2 termina con un error de Wayland. `lock_cmd` de hypridle mira antes si hyprlock está activo (`tests/lock-command`). Probado en Hyprland anidado con PAM de prueba: bloqueo, repetición, hyprlock activo, bloqueo posterior y shell ausente.
- **Publicación.** Solo el trabajo que publica el Release tiene permiso de escritura, y no compila nada. Sin probar hasta la próxima etiqueta.
- Se quitó `NNDSK_OPAQUE_LAUNCHER`, que nadie usaba.

## Lo que se echa de menos de macOS (v1.41)

Elegido por el usuario el 3 de diciembre de 2026, con capturas de su Mac (macOS 27) como referencia para las dos vistas grandes.

- **Spotlight hace cuentas.** «128*3» da el resultado primero; Intro lo copia. Sin `eval` (`tests/calculator`).
- **Lo que suena** en el centro de control: carátula, progreso y botones (MPRIS).
- **Capturas como en macOS.** Se guardan en `Imágenes/Capturas de pantalla` además de copiarse; Shift+Impr captura una ventana elegida con un clic; una miniatura de vidrio abajo a la derecha se abre o se arrastra. La primera versión nunca mostraba la miniatura: `ipc call screenshot show` choca con `quickshell ipc show`. Ahora `tests/shell-load` hace las llamadas como los guiones.
- **Hoja de atajos (Super+F1).** Sale de `hyprctl binds -j`: todos los atajos del perfil llevan descripción, y los del usuario con descripción también aparecen.
- **Todas las aplicaciones (Super+G):** cápsula de búsqueda y panel de vidrio con categorías, recientes y orden alfabético. Se probó a pantalla completa sobre un velo y el usuario lo corrigió con su captura: en macOS es un panel.
- **Todas las ventanas (Super+Ctrl+↑):** como Mission Control, sobre el fondo de pantalla, sin velo, con la franja de escritorios arriba.
- **Instalador:** `removeFile` y claves ordenadas con la biblioteca estándar; sin cambio de comportamiento.

Todo se probó en Hyprland anidado en DP-3 con HOME, runtime y D-Bus propios (entorno de systemd comprobado antes y después). Sin probar a mano: Shift+Impr, arrastrar la miniatura, escribir en la vista de apps, el + de escritorios y el coste de GPU de la vista de ventanas.

## El icono de cualquier ventana, no solo del Dock (v1.42)

Un juego de Steam lanzado dentro de gamescope salía con la letra: la ventana es de gamescope (sin `.desktop` ni icono) y la búsqueda del `.exe` miraba solo el proceso de la ventana, que era gamescope; el juego corre en un hijo. Además había tres copias de «qué icono tiene esta ventana» (Dock, vista de ventanas y Alt+Tab) y solo la del Dock sabía de Steam y de Wine. Ahora hay una, `WindowIcons.qml` (antes `ExeIcons.qml`, singleton), y `nndsk window-icon` (antes `exe-icon`, que sigue aceptándose para el shell sin actualizar) recorre el proceso y sus descendientes: el `SteamAppId` del entorno da el `steam_icon_<id>` del tema (el mayor), si no el icono del `.exe` (sin contar los programas del propio Wine, `C:\windows\…`, que también corren bajo el juego), y al final el `.jpg` con nombre de hash de `appcache/librarycache/<id>` (juegos sin acceso directo). Probado con `/proc` sintético en las pruebas y con la ventana real de Dead by Daylight en gamescope: da el icono de Steam de 256 px y, sin él, el del `.exe` (256 px). Sin probar: los juegos del lanzador de Epic, que no estaba abierto; si lanza con Proton o Wine, caen en el caso del `.exe`.

## El icono no llegaba a las ventanas abiertas después del shell (v1.43)

Con v1.42, Zenless Zone Zero en gamescope seguía con la letra, aunque `nndsk window-icon --pid` daba su icono y una instancia nueva de Quickshell también. La causa estaba en cómo se conseguía el PID: Quickshell no lo rellena al abrirse una ventana (solo al arrancar o si se le pide `refreshToplevels()`), y descarta la petición en silencio si ya hay otra en curso. `WindowIcons.qml` la pedía una sola vez por ventana: si se perdía, la ventana se quedaba sin PID y no se consultaba nunca. Por eso fallaba solo con las ventanas abiertas después del shell. Ahora el shell pasa la dirección de la ventana, que tiene desde el evento de apertura, y `nndsk window-icon --address A` pregunta el PID al socket de órdenes de Hyprland (`j/clients`); el shell ya no lee el PID de Quickshell ni pide actualizaciones. Probado con un socket de Hyprland simulado en las pruebas de Go, con las direcciones reales de la sesión, y con un Quickshell sin ventanas y un `nndsk` simulado: las direcciones llegan sin «0x», en orden estable, y el icono aparece sin ninguna actualización. Sin probar: un juego abierto de nuevo con el shell ya en marcha, que es el caso que fallaba.

## El icono se recuerda por ventana, no por dirección (medido)

Con v1.43, Dead by Daylight en gamescope volvió a salir con la letra, aunque `nndsk window-icon --address` con su dirección, y con el entorno del shell, daba su icono. Tras dos arreglos deducidos que no bastaron, se midió en un Hyprland anidado (en el monitor libre, sin foco, mientras se jugaba en el otro, con permiso del usuario): dos Quickshell sin ventanas miraban las mismas ventanas, uno con el `WindowIcons.qml` de v1.43 y otro con el nuevo; un `nndsk` envuelto anotaba cada consulta con la versión que la hacía, y un oyente de eventos comprobaba en cada evento si `j/clients` ya listaba la ventana.

- **Hyprland reutiliza las direcciones:** cinco ventanas abiertas una tras otra (tres de prueba, una sin icono y un «juego» con `SteamAppId=381210`) recibieron la misma dirección. En la sesión real, las ventanas del Hyprland anidado también.
- **El fallo de v1.43:** consultó una sola vez, con la primera ventana, cuando Hyprland aún no la listaba; guardó «sin icono» para esa dirección y las ventanas siguientes, el «juego» incluido, lo heredaron sin consultar.
- **Lo que se descartó por el camino:** olvidar el resultado al cerrar la ventana y no recordar el «no está en Hyprland» (con un código de salida propio) eran parches sobre la misma elección, la dirección como clave; la auditoría los quitó. En una medición anterior, sin atribuir cada consulta a su versión, se dio por hecho que v1.43 no consultaba nunca: era falso.

Diseño final: `WindowIcons.qml` recuerda el resultado en un `Map` cuya clave es el objeto de la ventana (cada ventana es un objeto nuevo aunque repita dirección; `revision` avisa de los cambios), consulta cada ventana una vez y solo cuando tiene escritorio (Quickshell puede crearla antes, si su título llega primero), y al cerrarse la quita del `Map` sin recalcular nada; si su consulta seguía en curso, el resultado no se guarda. Cada consulta queda en `qs log -c minimal-desktop`. El binario pierde `--pid` y el alias `exe-icon`, que ya no usaba nada. Con el mismo experimento, la versión nueva hace una consulta por ventana, unos 20 ms tras abrirse y con la ventana ya listada, ninguna al cerrar, y da al «juego» su icono (`steam_icon_381210`) en la dirección heredada; v1.43, la letra. `tests/window-icons` (Quickshell sin pantalla, `nndsk` simulado) prueba la clave por ventana, la consulta en curso y la ventana sin escritorio, y corre en la CI. Sin probar: el shell completo con un juego real abierto tras actualizar.

## Auditoría: lógica repetida o que se pisaba (medido)

Tras los iconos, se buscó el mismo patrón en todo el shell: buenas ideas repetidas en varios sitios, o parches que se pisan. Tres arreglos y una medición previa a cada uno, en el Hyprland anidado:

- **Lanzar apps, en tres sitios que ya diferían** (Dock, Spotlight y vista previa de capturas): `uwsm` se detectaba distinto en el Dock que en Spotlight, y solo Spotlight anotaba Recientes. Ahora `Apps.qml` es el único sitio que lanza apps (`launch`) y órdenes (`run`), y toda app lanzada cuenta en Recientes, venga de donde venga (elegido por el usuario). Recientes y las apps ancladas del Dock se guardan con `FileView.setText`, atómico y que crea la carpeta, en vez de un `sh` con `.tmp` y `mv` por cada cambio (dos cambios seguidos escribían el mismo `.tmp` a la vez). `tests/apps`, con y sin `uwsm`.
- **El orden de uso de las ventanas, duplicado y por dirección** (Dock y Alt+Tab, que además diferían): medido, una ventana abierta sin foco en la dirección de otra recién cerrada heredaba su puesto y salía antes que otra ventana usada. Ahora `RecentWindows.qml`, compartido, con la ventana (su objeto) como clave; al crearse toma la ventana activa (un singleton se crea al usarlo; en la primera medición se creó tarde y no tenía historial). `tests/recent-windows`.
- **La vista de ventanas ordenaba con datos viejos:** pedía `refreshToplevels()` y leía `lastIpcObject` enseguida, antes de la respuesta. Medido al abrirla: las ventanas nuevas sin datos (ordenadas como si estuvieran en `[0,0]`) y las demás con su posición anterior. Ahora `WindowPlacements.qml` pide las posiciones a Hyprland (`hyprctl -j clients`) y la vista se muestra cuando llegan; medido: al abrir, las mismas posiciones que 600 ms después. `tests/window-placements`.

Las pruebas de Quickshell sin pantalla comparten el arranque en `tests/lib/headless-quickshell` (ya eran tres). Revisado sin cambios: la recarga del shell en el instalador (varias capas, coherentes y documentadas) y el abrir y cerrar de los paneles (repetido, pero propio de cada uno). Sin probar: el shell completo tras actualizar, con las ventanas y apps de la sesión real.

## Fortnite: el antitrampas no deja leer el entorno

Con v1.44, Fortnite (lanzador de Epic, Proton) salía con la letra. Esta vez no hubo que deducir: el registro de `WindowIcons` mostró que la ventana se consultó ya abierta y que el binario respondió «la ventana no tiene icono conocido». El proceso del juego no deja leer `/proc/<pid>/environ` (EAC lo marca como no inspeccionable: «permission denied» aunque el archivo es del usuario), así que no había `WINEPREFIX` y la búsqueda del `.exe` se cortaba. Su línea de órdenes sí se lee, y la ruta está en `Z:`, que en Wine y Proton es `/`: no necesita el prefijo. Ahora `HostPath` sin prefijo traduce solo las rutas de `Z:` (antes, con un prefijo vacío, habría buscado `dosdevices` relativo a la carpeta actual). Prueba en Go con el entorno protegido, en `Z:` y en `C:`; medido sobre la ventana real: v1.44 sin icono, el arreglo da el icono de Fortnite (256 px). Limitación: un juego con el entorno protegido y la ruta en otra unidad sigue sin icono por su `.exe`; si es de Steam, lo da `steam_icon_<id>` por su clase o por gamescope.
