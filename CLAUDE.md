# nndsk glass desktop

Perfil de escritorio para CachyOS: Hyprland (Lua), Quickshell (QML), greetd, chezmoi
y un instalador en Go. El repositorio es público: ni correos, ni IP, ni nombres de
equipo en archivos, capturas o commits.

## Mapa

- `chezmoi/`: lo que se instala en la carpeta personal (`dot_config/hypr`, `dot_config/quickshell/minimal-desktop`).
- `installer/`: el binario `nndsk` (`internal/installer` aplica y restaura, `internal/tui` es la interfaz).
- `system/`, `packages/`, `packaging/`: login, HyprGlass y Quickshell compilados, paquete de pacman.
- `tests/`: pruebas de punta a punta. `docs/`: manual, recuperación e historia.

## Comprobar un cambio

```bash
cd installer && gofmt -l . && go vet ./... && staticcheck ./... && go test -race ./...
grep -rlE --exclude-dir=.git '^#!/(usr/)?bin/(env )?(ba)?sh' . | xargs shellcheck --severity=warning
tests/rehearse-install      # instalador: aplica, corta, restaura (necesita Hyprland)
tests/shell-load            # carga el shell entero: detecta imports que faltan
tests/outside-close; tests/calendar; tests/dock-lens; tests/dock-bounce; tests/window-icons
tests/apps; tests/recent-windows; tests/window-placements
tests/greeter-session; tests/hyprglass-loader; tests/pacman-hook; tests/lock-command
```

La CI pasa `shellcheck` a todo script y falla con un aviso. En este equipo no están
`shellcheck` ni `staticcheck`, y faltar no es pasar: sin sudo,
`python3 -m venv /tmp/sc && /tmp/sc/bin/pip install shellcheck-py` (y `PATH=/tmp/sc/bin:$PATH`),
y `go run honnef.co/go/tools/cmd/staticcheck@latest ./...`. v1.44 falló en la CI por esto.

## Reglas

- **Nada en vivo.** No se reinicia ni recarga la sesión de quien usa el equipo. Se prueba
  aislado, y el cambio llega con `nndsk update` cuando esa persona quiera.
- **Primero la prueba que falla**, luego el arreglo. Una prueba que nunca falló no prueba nada.
- **El instalador escribe todo o nada.** Todo cambio de archivos pasa por `ApplyStage` y
  su respaldo. Los errores de deshacer no se ignoran, y no se anuncia éxito sin comprobarlo.
- **Un solo vidrio.** Las superficies usan `GlassSurface` y `Theme`. Ni colores, ni
  opacidades, ni ajustes de HyprGlass propios de un panel.
- **Sin sobrediseño.** Se extrae lo que ya está repetido tres veces o más. Ni interfaces, ni
  clases base, ni opciones para casos que no existen.
- **Sin sudo interactivo en las pruebas:** un aviso abandonado cuenta como intento fallido en
  `faillock`. Usa `sudo -n`.
- **Mira cada captura antes de añadirla.** No puede mostrar usuario, equipo ni IP: una ya se coló.
- Textos de la interfaz, documentación y comentarios de Go en español; comentarios de
  Lua en inglés.

## Arquitectura viva

El código y el comportamiento comprobado son la verdad; `docs/` es el mapa mental. Antes de un
trabajo no trivial lee solo lo que toca: `docs/PROFILE.md` es la entrada, y `SECURITY.md` para
todo lo que corre como root.

- Si cambian límites, contratos, login o permisos, integraciones, unidades, reglas o
  publicación, usa la skill
  [`living-architecture`](https://github.com/Nandem1/nndsk-stack) (se instala aparte) en modo MAINTAIN y actualiza en el mismo
  cambio solo los documentos afectados. Lo estético y las refactorizaciones sin efecto no
  necesitan documentos.
- `docs/historia/` es registro: se añade a `CAMBIOS.md`, no se reescribe.
- Un cambio no trivial termina con un «Architecture Impact» breve. Si es complejo o
  arriesgado, pide antes de publicar un REVIEW independiente de la skill.
- No des por probado ni publicado lo que no comprobaste.

Antes de arreglar un fallo que ya se intentó arreglar, de guardar estado sobre ventanas o procesos, o al auditar, lee la skill `arreglar-de-raiz`. Antes de tocar QML o Lua, lee la skill `cambiar-shell`. Antes de abrir un Hyprland
anidado, `prueba-anidada`. Antes de etiquetar una versión, `publicar`.
