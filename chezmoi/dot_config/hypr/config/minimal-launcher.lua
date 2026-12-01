-- Enable compositor blur only for the Quickshell launcher, clipboard, wallpaper, control, switcher, tray menu, tooltip, dock and session layers.
hl.layer_rule({
    name = "minimal-desktop-launcher-glass",
    match = { namespace = "^minimal-desktop-launcher$" },
    blur = true,
    ignore_alpha = 0.15,
})

hl.layer_rule({
    name = "minimal-desktop-session-glass",
    match = { namespace = "^minimal-desktop-session$" },
    blur = true,
    ignore_alpha = 0.15,
})

hl.layer_rule({
    name = "minimal-desktop-clipboard-glass",
    match = { namespace = "^minimal-desktop-clipboard$" },
    blur = true,
    ignore_alpha = 0.15,
})

hl.layer_rule({
    name = "minimal-desktop-wallpapers-glass",
    match = { namespace = "^minimal-desktop-wallpapers$" },
    blur = true,
    ignore_alpha = 0.15,
})

hl.layer_rule({
    name = "minimal-desktop-control-glass",
    match = { namespace = "^minimal-desktop-control$" },
    blur = true,
    ignore_alpha = 0.15,
})

hl.layer_rule({
    name = "minimal-desktop-switcher-glass",
    match = { namespace = "^minimal-desktop-switcher$" },
    blur = true,
    ignore_alpha = 0.15,
})

hl.layer_rule({
    name = "minimal-desktop-traymenu-glass",
    match = { namespace = "^minimal-desktop-traymenu$" },
    blur = true,
    ignore_alpha = 0.15,
})

hl.layer_rule({
    name = "minimal-desktop-tooltip-glass",
    match = { namespace = "^minimal-desktop-tooltip$" },
    blur = true,
    ignore_alpha = 0.15,
})

hl.layer_rule({
    name = "minimal-desktop-dock-glass",
    match = { namespace = "^minimal-desktop-dock$" },
    blur = true,
    ignore_alpha = 0.15,
})

hl.layer_rule({
    name = "minimal-desktop-dockmenu-glass",
    match = { namespace = "^minimal-desktop-dockmenu$" },
    blur = true,
    ignore_alpha = 0.15,
})
