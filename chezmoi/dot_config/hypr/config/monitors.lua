-- Perfil nndsk: cualquier monitor con su modo preferido, colocado automáticamente.
-- La distribución de cada equipo (qué monitor va a la izquierda, frecuencias,
-- escala) se define en config/local.lua, que el perfil nunca sobrescribe.
hl.monitor({
    output   = "",
    mode     = "preferred",
    position = "auto",
    scale    = "auto",
})
