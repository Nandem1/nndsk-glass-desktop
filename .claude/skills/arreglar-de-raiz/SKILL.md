---
name: arreglar-de-raiz
description: Cómo arreglar un fallo de verdad y auditar el diseño antes de construir: medir en vez de deducir, no guardar estado por identificadores que se reutilizan, no leer datos asíncronos antes de que lleguen, y parar cuando un arreglo necesita otro. Úsala antes de arreglar un fallo que ya se intentó arreglar, antes de añadir caché o estado sobre ventanas, procesos o datos de Hyprland, y al auditar el código.
---

# Arreglar de raíz

Lo aprendido con los iconos del Dock (v1.42–v1.44): tres arreglos deducidos, el
tercero causaba el fallo que decía arreglar. Se resolvió al medir y al quitar
código, no al añadirlo. Historia completa en `docs/historia/CAMBIOS.md`.

## Antes de escribir código

- **Busca si la decisión ya existe en otro sitio.** `grep` la lógica (lanzar apps,
  orden de ventanas, iconos), no solo el nombre del componente. Dos copias ya
  divergen; tres se unifican (regla del proyecto). Unifica también si dos copias
  comparten un fallo: se corrige en un solo sitio.
- **Pregunta qué identifica de verdad a la cosa.** Hyprland reutiliza la dirección
  de una ventana cerrada en la siguiente (medido: siempre). Los PID también se
  reutilizan. Para estado por ventana, la clave es el objeto de Quickshell
  (`Map` con el objeto; un `revision` para avisar de cambios) y se borra al
  cerrarse **sin recalcular** asociaciones.
- **Una petición asíncrona no se lee enseguida.** `refreshToplevels()` llega más
  tarde (y Quickshell la descarta si hay otra en curso): `lastIpcObject` leído en
  la misma función trae datos viejos o ninguno. Pide los datos con algo que tenga
  un final claro (`Process` + `onExited`) y actúa cuando lleguen. Nada de
  temporizadores «a ojo».
- **No recuerdes un fallo pasajero como definitivo** («la ventana aún no existe»
  no es «no tiene icono»). Mejor: no consultes hasta que el dato exista (una
  ventana sin escritorio aún no está abierta).
- **Efectos dentro de una asociación** (lanzar una consulta mientras se recalcula)
  dependen del orden de recálculo de Quickshell. Hazlos idempotentes por clave.
- **Un singleton se crea la primera vez que se usa**, quizá tarde: si sigue
  eventos, que tome el estado actual al crearse.

## Si un arreglo necesita otro arreglo

Para. Es la señal de que la elección de fondo está mal (en los iconos: la
dirección como clave; los parches «olvidar al cerrar» y «código 2» se tapaban uno
al otro). Audita: lista cada pieza, qué compensa y con qué choca, y propone
**quitar** antes que añadir. Pide confirmación antes de rehacer.

## Medir, no deducir

- Reproduce en un Hyprland anidado (skill `prueba-anidada`; el modo sin pantalla
  `HYPRLAND_HEADLESS_ONLY` no sirve: intenta tomar el *seat* real). Antes de
  abrirlo durante una partida, pide permiso.
- Compara **la versión anterior y la nueva sobre las mismas ventanas**: dos
  Quickshell sin ventanas (`QT_QPA_PLATFORM=offscreen`, D-Bus sin servicios),
  cada uno con su copia del componente.
- **Atribuye cada observación.** Un envoltorio del binario que anote hora,
  argumentos, resultado y qué versión llamó (`PROBE=old|new`). Sin atribución se
  concluyó que v1.43 «no consultaba nunca», y era falso.
- **Cronología de eventos:** un oyente de `.socket2.sock` que, en cada evento,
  pregunte a `.socket.sock` si `j/clients` ya lista la ventana.
- Para pedir mediciones a la instancia de prueba: `IpcHandler` y
  `quickshell ipc --pid`.
- Diseña el caso para que **distinga** las versiones: si las dos dan el mismo
  número, la medición no prueba nada.

## Pruebas

- Primero la que falla, contra el código actual, por el motivo esperado.
- Prueba comportamiento, no variables internas.
- Las de Quickshell sin pantalla usan `tests/lib/headless-quickshell`. Lo que se
  escribe en disco se comprueba desde bash al terminar: un `FileView` de la prueba
  no relee a tiempo.
- Una prueba que mide mal (un contador que siempre da 0) no vale: arréglala antes.
- Pasa a los scripts nuevos el `shellcheck` de la CI antes del commit. Un `$work` que
  define un archivo incluido con `.` no lo ve: `# shellcheck disable=SC2154` con el
  motivo, y una asignación vacía se escribe `VAR=''`.

## Al informar

Di qué se midió y qué no. Si una conclusión anterior resultó falsa, corrígela en
la respuesta y en `CAMBIOS.md`.
