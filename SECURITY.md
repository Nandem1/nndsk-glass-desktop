# Security / Seguridad

## Reporting a vulnerability / Reportar una vulnerabilidad

Please report security problems privately through
[GitHub private vulnerability reporting](https://github.com/Nandem1/nndsk-glass-desktop/security/advisories/new),
not in a public issue. Only the latest release is supported.

Reporta los problemas de seguridad en privado, desde
[el reporte privado de GitHub](https://github.com/Nandem1/nndsk-glass-desktop/security/advisories/new),
no en un issue público. Solo se da soporte a la última versión.

## Cómo protege nndsk tu equipo

**Privilegios.** `nndsk` corre siempre como tu usuario y se niega a correr como
root. Pide la contraseña de administrador una sola vez, solo para instalar
paquetes y el login. La mantiene vigente mientras trabaja y la olvida al salir
(`sudo -k`), así ningún otro programa usa sudo sin pedirla en los minutos
siguientes.

**Actualizaciones.** `nndsk update` usa solo HTTPS. Pregunta a la API de
GitHub cuál es la última versión y baja todo de la carpeta fija de esa
etiqueta. Antes de pedir la contraseña, comprueba la suma SHA-256 del paquete y
que traiga la versión anunciada. El paquete se compila en GitHub Actions a
partir de la etiqueta. Las acciones están fijadas por commit. El token de los
flujos es de solo lectura, salvo en el trabajo que publica, que no compila nada.
`NNDSK_RELEASES` cambia el origen (pruebas o una copia propia) y no exige HTTPS.

**Código de terceros.** Quickshell (cuando hay que recompilarlo) y HyprGlass se
descargan en un commit fijo, se compilan como usuario normal y solo el paquete
resultante se instala con pacman.

**Login (greetd).** La pantalla de login corre como el usuario sin privilegios
`greeter` y no tiene atajos para abrir una terminal. Al cambiar el fondo o el
tema, un servicio de root la actualiza con estas reglas:
- ejecuta solo `/usr/bin/nndsk`, que es de root;
- lee tu carpeta personal con tu identidad, no con la de root;
- acepta solo archivos normales con nombres conocidos y un tamaño acotado;
- escribe solo en `/var/lib/nndsk-greeter`, con `ProtectSystem=strict`.

**Límite de confianza.** El tema del login (QML) y `monitors.lua` vienen de la
cuenta que instaló el login y se ejecutan como `greeter`. Esa cuenta es la del
administrador, y quien la controle ya tiene sudo. En equipos con varios
usuarios, instala el login solo desde una cuenta de confianza.

**Sesión.**
- El bloqueo de pantalla usa `ext-session-lock` y verifica la contraseña con PAM
  (la misma regla de reintentos de `pam_faillock`). Si el shell falla con la
  pantalla bloqueada, Hyprland la mantiene bloqueada.
- El historial del portapapeles (cliphist, 200 entradas, en tu carpeta) omite lo
  que los gestores de contraseñas marcan como sensible. Se borra desde su panel
  (Super+V).
- `xhost +SI:localuser:root` deja abrir ventanas de X11 solo a programas de root
  de este equipo (como gparted), nunca a otros usuarios ni por red.
- Los comandos del shell pasan los datos como argumentos, nunca pegados dentro
  de una orden de `sh`.
