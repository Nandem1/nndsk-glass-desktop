-- Perfil nndsk: configuración completa de Hyprland 0.57 en Lua.
-- La distribución de monitores y los ajustes propios de cada equipo van en
-- config/local.lua, que el instalador crea si falta y nunca sobrescribe.

-- Base: apps de los atajos, arranque, comportamiento y aspecto
require("config.minimal-apps")
require("config.minimal-session")
require("config.minimal-behavior")
require("config.minimal-windows")

-- Monitores: regla genérica y, encima, la del equipo. Antes de los espacios,
-- que se reparten según la posición de cada monitor.
require("config.monitors")
if package.searchpath("config.local", package.path) then
    require("config.local")
end

-- Atajos: generales y luego los del shell, que reemplazan alguno de ellos
require("config.minimal-keys")
require("config.minimal-shell-binds")
require("config.minimal-screenshots")

-- Capas del shell con vidrio (Kawase y, si está instalado, HyprGlass)
require("config.minimal-launcher")
require("config.minimal-volume")
require("config.minimal-notifications")
require("config.minimal-hyprglass")

-- Reglas de ventanas y espacios
require("config.minimal-rules")
require("config.minimal-workspaces")
