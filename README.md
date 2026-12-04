# nndsk glass desktop

A sober, macOS-inspired desktop for **CachyOS**: Hyprland with a graphite palette,
glass only on floating surfaces, and a shell written from scratch in Quickshell.
One installer takes a CachyOS *No Desktop* install to the full desktop.

[Español](README.es.md)

![CachyOS Hello alone on the desktop, shown as a centred card over the wallpaper, with the bar and the Dock](docs/capturas/escritorio.png)

| A lone window as a card | Spotlight over two tiled apps |
| --- | --- |
| ![Nautilus alone, shown as a centred card](docs/capturas/nautilus.png) | ![Spotlight searching applications over Nautilus and Kitty, tiled side by side](docs/capturas/spotlight.png) |

> The interface (shell, installer and documentation) is in Spanish.

## What you get

- **Shell** (Quickshell/QML): top bar with workspaces, CPU/GPU/RAM, tray, volume
  and clock; a Dock with pinned apps; Spotlight; an all-apps grid; control center with now playing; notifications
  with history; window switcher; clipboard history; wallpaper picker; session menu.
- **Tray icons from Wine and older apps** (Battle.net, game launchers) in the bar next to Steam and Discord, through `nndsk tray`, the profile's own XEmbed-to-StatusNotifierItem bridge.
- **Lock screen and login** with the same design: blurred wallpaper, clock,
  avatar and password. The login runs on greetd and stays in sync with your
  wallpaper and theme.
- **Glass** on floating surfaces with [HyprGlass](https://github.com/hyprnux/hyprglass),
  falling back to Hyprland's Kawase blur.
- **A lone window as a card**: alone on a workspace, an app shows as a centred card with the wallpaper around it, while browsers, editors and video players fill the screen; Super+M switches any window.
- **Graphite everywhere**: Hyprland borders and shadows, GTK 3/4 apps (Nautilus,
  dark by default), Kitty, folder icons, one palette in `chezmoi/.chezmoidata.toml`.
- **Installer** (`nndsk`, Go): packages, Quickshell rebuilt for the installed
  Qt, HyprGlass built for the installed Hyprland, profile, session and login,
  with progress, a full log, backups and restore. `nndsk doctor` checks the
  system after updates.

## Install

Start from a fresh CachyOS installed with **No Desktop**, logged in on the text
console with your user and a network connection.

```bash
curl -LO https://github.com/Nandem1/nndsk-glass-desktop/releases/latest/download/nndsk-x86_64.pkg.tar.zst
sudo pacman -U nndsk-x86_64.pkg.tar.zst
nndsk
```

Choose **Instalar todo**. It asks for your password once, updates the system,
installs everything (about five minutes, most of it compiling Quickshell) and
offers to reboot into the new login. The package's checksum is published next
to it as [`SHA256SUMS`](https://github.com/Nandem1/nndsk-glass-desktop/releases/latest/download/SHA256SUMS).

**Update:** `nndsk update` downloads the latest release, checks its checksum,
installs it and shows what changes in your profile.

**From source** (needs Go): `git clone` this repository, then
`cd packaging && makepkg -si`, or `go build -C installer -o ../nndsk ./cmd/nndsk`
and `./nndsk`. Details, text-mode options and every step on its own:
[docs/INSTALL.md](docs/INSTALL.md).

## Shortcuts

| Keys | Action |
| --- | --- |
| Super+Space | Spotlight: apps and quick maths ("128*3", Enter copies the result) |
| Super+Return / E / W | Terminal / Files / Browser |
| Super+Q / F | Close / Fullscreen |
| Super+M | A window alone: centred card ↔ fill the screen |
| Alt+Tab | Window switcher (release Alt to pick) |
| Super+1…5 · Super+Shift+1…5 | Go to / send to workspace on this monitor |
| Ctrl+Alt+Tab | Next monitor |
| Super+X · Super+A | Control center · Notifications |
| Super+V · Super+Shift+W | Clipboard · Wallpapers |
| Super+L · Super+Alt+C | Lock · Session menu |
| Super+G | All applications in a glass panel: type to filter, right-click pins to the Dock |
| Super+Ctrl+↑ | Every window on the desktop, like Mission Control |
| Super+F1 | Shortcut sheet: every profile shortcut, plus yours that have a description |
| Print · Super+Print · Shift+Print | Screenshot of a region · of the monitor · of a window (click it); saved to Pictures/Capturas de pantalla, copied, with a thumbnail you can click or drag |

The full list is in [`minimal-keys.lua`](chezmoi/dot_config/hypr/config/minimal-keys.lua)
and the `minimal-*` modules next to it.

## Make it yours

[docs/PERSONALIZAR.md](docs/PERSONALIZAR.md) (Spanish): where your own monitors,
shortcuts, window rules, startup apps, palette and Dock settings go so that
`nndsk` never overwrites them.

## If something breaks

[docs/RECOVERY.md](docs/RECOVERY.md): getting to a text console, going back to
the previous login, disabling HyprGlass after a Hyprland update, and restoring
the backups `nndsk` keeps of everything it changes.

## Credits

Built on [Hyprland](https://hypr.land), [Quickshell](https://quickshell.org),
[HyprGlass](https://github.com/hyprnux/hyprglass), [chezmoi](https://chezmoi.io),
[greetd](https://sr.ht/~kennylevinsen/greetd/) and
[Charm](https://charm.sh)'s Bubble Tea and Lip Gloss, on
[CachyOS](https://cachyos.org). HyprGlass and Quickshell are downloaded and
built on your machine, not bundled.

## License

[MIT](LICENSE).
