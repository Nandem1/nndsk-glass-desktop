---
name: publicar
description: Pasos para publicar una versión v* de nndsk. Úsala cuando haya que subir cambios, crear una etiqueta o comprobar un Release.
---

# Publicar una versión

1. Árbol limpio y pruebas de `CLAUDE.md` en verde, incluidas `tests/rehearse-install`,
   `shellcheck` y `staticcheck`. Si una herramienta no está, instálala como dice
   `CLAUDE.md`; no la des por pasada (v1.44 falló en la CI por `shellcheck`).
2. Revisa `git diff` buscando datos personales: correo, IP, nombre del equipo, rutas
   `/home/<usuario>`. También en las capturas.
3. Commit con la dirección `noreply` de GitHub, nunca con un correo real.
4. Sube solo `main`. Las demás ramas locales no se publican.
5. **Espera a que `ci` pase en ese mismo commit.** Solo entonces:
   `git tag -a vX.Y -m …` y sube la etiqueta.
6. Mira el flujo `release` hasta el final y comprueba la última versión con
   `gh api repos/{owner}/{repo}/releases/latest -q .tag_name`.
7. No instales nada en la sesión: quien usa el equipo ejecuta `nndsk update`. Di qué
   cambia, y si hace falta cerrar la sesión.

Una etiqueta publicada no se mueve. Si algo falla, sale otra versión.
