-- Blur visible notification cards while leaving the space between them clear.
hl.layer_rule({
    name = "minimal-desktop-notifications-glass",
    match = { namespace = "^minimal-desktop-notifications$" },
    blur = true,
    ignore_alpha = 0.15,
})

hl.layer_rule({
    name = "minimal-desktop-notification-center-glass",
    match = { namespace = "^minimal-desktop-notification-center$" },
    blur = true,
    ignore_alpha = 0.15,
})
