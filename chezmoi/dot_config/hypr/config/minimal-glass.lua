-- Shell layers drawn as glass: the one list for the Kawase blur rules below and
-- for HyprGlass (minimal-hyprglass.lua). A new panel only needs its namespace here.
local layers = {
    "minimal-desktop-launcher",
    "minimal-desktop-volume",
    "minimal-desktop-notifications",
    "minimal-desktop-session",
    "minimal-desktop-clipboard",
    "minimal-desktop-wallpapers",
    "minimal-desktop-control",
    "minimal-desktop-notification-center",
    "minimal-desktop-switcher",
    "minimal-desktop-traymenu",
    "minimal-desktop-tooltip",
    "minimal-desktop-dock",
    "minimal-desktop-dockmenu",
    "minimal-desktop-screenshot",
    "minimal-desktop-shortcuts",
    "minimal-desktop-apps",
}

-- ignore_alpha keeps the space around and between the surfaces clear.
for _, namespace in ipairs(layers) do
    hl.layer_rule({
        name = namespace .. "-glass",
        match = { namespace = "^" .. namespace .. "$" },
        blur = true,
        ignore_alpha = 0.15,
    })
end

return layers
