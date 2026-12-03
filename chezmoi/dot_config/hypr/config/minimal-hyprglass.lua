-- HyprGlass for the floating shell surfaces. packages/build-hyprglass installs
-- the plugin for the running Hyprland version; without it the Kawase layer
-- rules remain.
--
-- Hyprland loads plugins after parsing and then runs this file again. Call
-- hl.plugin.load on every run, guarded only by the file existing: Hyprland
-- skips a plugin that is already loaded. Guarding on hl.plugin.hyprglass
-- recursed until Hyprland crashed (2026-11-29), because the namespace is not
-- visible yet during that second run. Tested nested: startup, reloads,
-- autoreload, missing file and first load during a reload.
local plugin = (os.getenv("HOME") or "") .. "/.local/lib/nndsk/hyprglass.so"

-- HyprGlass is built for one Hyprland version and build-hyprglass records it
-- next to the plugin. After a Hyprland update the old build must not load (the
-- Kawase rules remain until nndsk recompiles it), so the recorded version is
-- compared with the installed one. When either is unknown (no stamp, not
-- Arch) the plugin loads as before.
local function read_line(path)
    local handle = io.open(path, "rb")
    if not handle then
        return nil
    end
    local line = handle:read("*l")
    handle:close()
    return line and line:match("^%s*(.-)%s*$")
end

local function installed_hyprland()
    local pipe = io.popen("pacman -Q hyprland 2>/dev/null")
    if not pipe then
        return nil
    end
    local line = pipe:read("*l")
    pipe:close()
    return line and line:match("^hyprland%s+(%S+)")
end

local file = io.open(plugin, "rb")
if file then
    file:close()
    local built = read_line((os.getenv("HOME") or "") .. "/.local/lib/nndsk/hyprglass.hyprland-version")
    local installed = built and installed_hyprland()
    if not (built and installed and built ~= installed) then
        hl.plugin.load(plugin)
    end
end

local glass = hl.plugin.hyprglass
if not glass then
    return
end

glass.config({
    enabled = false,
    layers = { enabled = true, live_resample = true, live_resample_fps = 24 },
})

glass.preset("nndsk-glass", {
    blur_strength = 1.2,
    blur_iterations = 3,
    edge_height = 12,
    edge_thickness_px = 10,
    refraction_strength = 0.65,
    chromatic_aberration = 0.0,
    fresnel_strength = 0.20,
    specular_strength = 0.36,
    fresnel_reflection = 0.24,
    lens_distortion = 0.0,
    tint_color = 0xa9b7ce00,
    brightness = 1.04,
    contrast = 1.0,
    saturation = 0.95,
    adaptive_dim = 0.03,
    glass_opacity = 0.90,
    bevel_strength = 0.22,
    bevel_size = 2.0,
})

-- Each namespace uses the shape the shell already draws in QML.
for _, namespace in ipairs({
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
}) do
    glass.layer(namespace, {
        preset = "nndsk-glass",
        mask_mode = "contour",
        mask_threshold = 0.10,
        mask_feather = 0.08,
    })
end

-- The dark veil behind the notification center: blur only, no glass edge. In
-- alpha mode the blur follows the opacity of each pixel, so it fades out with
-- the gradient instead of ending on a line (a Hyprland blur rule would cut it).
glass.preset("nndsk-veil", {
    blur_strength = 1.5,
    blur_iterations = 3,
    edge_height = 0,
    edge_thickness_px = 0,
    refraction_strength = 0.0,
    chromatic_aberration = 0.0,
    fresnel_strength = 0.0,
    specular_strength = 0.0,
    fresnel_reflection = 0.0,
    lens_distortion = 0.0,
    tint_color = 0x00000000,
    brightness = 1.0,
    contrast = 1.0,
    saturation = 1.0,
    adaptive_dim = 0.0,
    glass_opacity = 1.0,
    bevel_strength = 0.0,
})
glass.layer("minimal-desktop-notification-scrim", {
    preset = "nndsk-veil",
    mask_mode = "alpha",
    mask_threshold = 0.01,
    mask_feather = 0.40,
})
