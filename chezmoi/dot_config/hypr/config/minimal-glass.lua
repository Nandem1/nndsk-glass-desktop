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

-- The application grid (Super+G) is a uniform whole-screen veil: a plain blur
-- rule has no edge to cut, so it blurs with or without HyprGlass (which gives it
-- the nndsk-veil preset in minimal-hyprglass.lua, not the glass one).
hl.layer_rule({
    name = "minimal-desktop-apps-blur",
    match = { namespace = "^minimal-desktop-apps$" },
    blur = true,
})

return layers
