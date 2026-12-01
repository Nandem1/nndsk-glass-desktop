-- The volume indicator is a transient, pointer-transparent layer.
hl.layer_rule({
    name = "minimal-desktop-volume-glass",
    match = { namespace = "^minimal-desktop-volume$" },
    blur = true,
    ignore_alpha = 0.15,
})
