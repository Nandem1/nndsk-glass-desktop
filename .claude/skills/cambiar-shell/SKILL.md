---
name: cambiar-shell
description: Reglas y errores ya cometidos al cambiar el shell (QML de Quickshell, Theme, reglas de capa y HyprGlass en Lua). Úsala antes de editar chezmoi/dot_config/quickshell o chezmoi/dot_config/hypr.
---

# Cambiar el shell

## Antes de escribir
- Busca si ya existe el componente (`GlassSurface`, `CloseButton`, `OutsideClose`, `FocusedScreen`, radios de `Theme`…).
- Una capa nueva solo necesita su namespace en la lista de `minimal-glass.lua` (desenfoque y HyprGlass).
- El material es el mismo en todas las superficies. Si un panel se lee mal, se arregla el
  material común o el velo de detrás, no ese panel.

## Errores ya cometidos
- **«Timer is not a type»:** faltaba `import QtQuick`. Probar el bloque dentro de otro
  archivo no lo detecta; `tests/shell-load` sí.
- **Canvas:** un `addColorStop` fuera de 0–1 lanza un error y deja el Canvas inservible. Una
  capa mide 0 de alto un momento al mostrarse: no dibujes con tamaño 0 y repinta al cambiar.
- **IPC que «funciona» sin hacer nada:** con el aviso de recarga abierto, `quickshell ipc`
  responde «Not ready» con código 0. Comprueba la respuesta, no solo el código.
- **Recargas a medias:** escribir varios archivos recarga el shell a mitad. El instalador usa
  `shell hold` y `shell reload`.
- **Velo con borde recto:** la regla `blur` con `ignore_alpha` corta en una línea. Para
  difuminar con el degradado, HyprGlass en modo `alpha`.
- **Cargar HyprGlass:** no condiciones `hl.plugin.load` a `hl.plugin.hyprglass`; recursión
  hasta la caída de Hyprland.
- **Avisos que no expiraban:** un `Repeater` con un array recalculado recrea todos los
  delegados en cada cambio. Si tienen temporizadores o animaciones, usa `ScriptModel`.
- **qmllint** no conoce los tipos `Hyprland*` con el Quickshell de Arch. Se excluyen solo del
  análisis estático.

- **Estado por dirección de ventana:** Hyprland reutiliza la dirección de la ventana
  cerrada en la siguiente. La clave es el objeto (skill `arreglar-de-raiz`).
- **`lastIpcObject` justo después de `refreshToplevels()`:** aún trae los datos de
  antes. Pide los datos con un final claro (`WindowPlacements`).

## Al terminar
1. `tests/shell-load` y la prueba del componente.
2. Si se ve, captura antes y después. Sin abrir ventanas: `QT_QPA_PLATFORM=offscreen
   QT_QUICK_BACKEND=software qml` con `grabToImage`. El vidrio real solo se ve anidado
   (skill `prueba-anidada`).
