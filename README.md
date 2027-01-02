# arch-uwu — PinkDark

A TUI for an existing Arch Linux (+ Hyprland) desktop that applies **your own
PinkDark configs** (dark pink theme `#1b1320` / `#ff8ad8` / `#c792ea`) and
nothing else.

## What this version is

- The Catppuccin presets and every module for software that is not installed
  on the target system are gone: Discord, Telegram, KeePassXC, Zen Browser,
  btop, yazi, cava, eza, bat, tmux, pipes.sh, cbonsai, hyfetch, hyprsunset,
  wlogout, nwg-dock-hyprland, swappy, swww, sounds, etc. The SDDM theme
  module was removed.
- Added a PinkDark cursor (hyprcursor + Xcursor), three PinkDark wallpapers,
  the Wallpaper module (hyprpaper) and a **1000**-point Femboyness scale.
- **SwayNC notifications** slide in from the right with a spring, windows open
  and close with `popin`, and unfocused windows become much more transparent
  (55%) while staying readable.
- **Hyprlock** is back and wired in (layout inspired by
  FireDrop6000/hyprland-mydots): sharp PinkDark lock wallpaper, huge clock and
  Russian date, a slim glass password field with animated error state, a
  compact transparent music player (title, artist, seek bar with elapsed and
  remaining time, clickable prev/play-pause/next), corner status icons and a
  visible mouse cursor. `Super + L` locks now, Hypridle locks after 5 minutes.
- The only preset is **PinkDark** (`internal/palette`).
- Modules no longer generate "inspired by" theme files: they apply exactly
  your own files, embedded in the binary (`internal/pinkdark/configs/`).
- **Fastfetch** is no longer replaced by the cat config. Opening a terminal
  runs your `~/.config/fastfetch/config.jsonc`. The old `arch-uwu.jsonc`,
  `arch-uwu-logo.txt` and `~/.config/fish/conf.d/arch-uwu.fish` (the cat
  greeting) are removed when Fish/Fastfetch are applied.

## Build and run

```bash
go build -o arch-uwu ./cmd/arch-uwu
./arch-uwu              # interactive TUI
./arch-uwu -status      # Femboyness breakdown and checks (read-only)
./arch-uwu -no-humor    # disable all jokes
./arch-uwu -version
```

`install.sh` (optional) installs only the basic Hyprland desktop packages:
`kitty`, `fish`, `waybar`, `swaync`, `rofi`, `cliphist`, `wtype`, `jq`,
`curl`, `wofi`, `fastfetch`, `neovim`, `firefox`, `hyprpaper`, `hyprlock`,
`hypridle`, `playerctl`, `hyprshot`, `hyprpicker`, `wl-clipboard`,
`xdg-desktop-portal*`.
On a machine with an NVIDIA GPU it also adds `opencl-nvidia` and `ocl-icd`
automatically; on other GPUs no NVIDIA OpenCL packages are installed. It does
not install Discord/Telegram/Zen Browser and does not overwrite configs —
apply them with `./arch-uwu`.

## What is applied (21 modules)

| Menu | Module | Files |
|---|---|---|
| Desktop Customization | **Hyprland** | `~/.config/hypr/hyprland.lua`, `~/.config/hypr/scripts/hyprshot-arch-uwu.sh` |
| | **Hyprlock** | `~/.config/hypr/{hyprlock,hypridle}.conf`, `~/.config/Scripts/{player,network,layout,battery}-status`, `~/Pictures/Wallpaper/current_wallpaper.png` |
| | **Cursor** | `~/.local/share/icons/PinkDark/` (manifest.hl, hyprcursors/*.hlc, cursors/*) |
| | **Wallpaper** | `~/.local/share/arch-uwu/wallpapers/pinkdark-{aurora,neko,grid}.png`, `~/.config/hypr/hyprpaper.conf` |
| Terminal / Bar / Launcher | **Kitty** | `~/.config/kitty/kitty.conf` |
| | **Fish** | `~/.config/fish/config.fish`, `conf.d/pink.fish`, `conf.d/aliases.fish` |
| | **Fastfetch** | `~/.config/fastfetch/config.jsonc` |
| | **Waybar** | `~/.config/waybar/config.jsonc`, `style.css`, `~/.config/hypr/scripts/weather.sh` |
| | **SwayNC** | `~/.config/swaync/config.json`, `style.css` |
| | **Wofi** | `~/.config/wofi/config`, `style.css` |
| Application Themes | **Neovim** | `~/.config/nvim/init.lua`, `lua/config/{lazy,keymaps,options,autocmds}.lua`, `lua/plugins/{theme,ui}.lua` |
| | **Firefox** | `<profile>/user.js`, `chrome/userChrome.css`, `chrome/userContent.css` |
| | **Yazi** | `~/.config/yazi/theme.toml`, `~/.config/yazi/yazi.toml` |
| GTK / Qt Appearance | **GTK** | `~/.config/gtk-3.0/{settings.ini,gtk.css,colors.css}`, `gtk-4.0/*`, `~/.gtkrc-2.0` |
| | **KDE / Qt** | `~/.config/kdeglobals`, `~/.local/share/color-schemes/PinkDark.colors`, `~/.config/environment.d/50-pinkdark.conf` |
| | **Kvantum** | `~/.config/Kvantum/kvantum.kvconfig`, `PinkDark/PinkDark.kvconfig`, `PinkDark/PinkDark.svg` |
| Applications | **Clipboard** | `~/.config/rofi/config.rasi`, `pinkdark.rasi`, `scripts/clipboard.sh` (cliphist + rofi-wayland) |
| | **opencode** | `~/.config/opencode/cli.json`, `themes/pinkdark.json` |
| | **Vicinae** | `~/.config/vicinae/settings.json`, `~/.local/share/vicinae/themes/pinkdark.toml` |
| | **Zen Browser** | `<zen profile>/user.js`, `chrome/userChrome.css`, `chrome/userContent.css` |
| | **Zapret** | `/opt/zapret/config`, `/opt/zapret/ipset/zapret-hosts-user.txt` (via sudo, enables `zapret.service`) |

## Applications tab

The first menu item installs and removes the daily programs. Every row shows
`installed` / `not installed`; `Enter` performs the action:

| Program | Package | Install | PinkDark |
|---|---|---|---|
| Yay (AUR helper) | `yay` | `git clone` AUR + `makepkg -si` | — |
| KIO Admin | `kio-admin` | `sudo pacman -S --needed --noconfirm ...` | — (Dolphin file manager as administrator) |
| Yazi | `yazi` | `sudo pacman -S --needed --noconfirm ...` | `theme.toml` + `yazi.toml` in PinkDark |
| Ark | `ark` | `sudo pacman -S --needed --noconfirm ...` | Qt / KDE |
| Wget | `wget` | `sudo pacman -S --needed --noconfirm ...` | — |
| GitHub CLI (gh) | `github-cli` | `sudo pacman -S --needed --noconfirm ...` | — |
| Clipboard (cliphist + rofi) | `rofi` + `cliphist` + `wl-clipboard` + `wtype` + `jq` | `sudo pacman -S --needed --noconfirm ...` | PinkDark frosted rofi menu: text, image thumbnails, file icons/names; Super+V pastes into the active field |
| SwayNC (notifications) | `swaync` | `sudo pacman -S --needed --noconfirm ...` | animated slide-in cards, frosted glass (replaces Dunst) |
| Hyprshot (screenshots) | `hyprshot` + `hyprpicker` | `sudo pacman -S --needed --noconfirm ...` | Print — region to clipboard, Print+Insert — region to disk |
| Go | `go` | `sudo pacman -S --needed --noconfirm ...` | — |
| Python | `python` | `sudo pacman -S --needed --noconfirm ...` | — |
| Hyprpaper | `hyprpaper` | `sudo pacman -S --needed --noconfirm ...` | PinkDark wallpapers + `~/.config/hypr/hyprpaper.conf` |
| Hyprlock | `hyprlock` + `hypridle` + `playerctl` | `sudo pacman -S --needed --noconfirm hyprlock hypridle playerctl` | lock screen + transparent media player + `hypridle.conf` + scripts + lock wallpaper |
| OpenCL (NVIDIA) | `ocl-icd` + `opencl-nvidia` | `sudo pacman -S --needed --noconfirm ocl-icd opencl-nvidia` — only when an NVIDIA GPU is found | — |
| Telegram | `telegram-desktop` | `sudo pacman -S --needed --noconfirm ...` | Qt / KDE color scheme |
| Discord | `discord` | `sudo pacman -S --needed --noconfirm ...` | GTK (dark) theme |
| Zapret (DPI bypass) | `zapret-git` (AUR) | `yay -S --needed --noconfirm ...` | nfqws config + Discord hostlist, enables `zapret.service` |
| KeePassXC | `keepassxc` | `sudo pacman -S --needed --noconfirm ...` | Qt / KDE color scheme |
| opencode | `opencode` | `sudo pacman -S --needed --noconfirm ...` | `cli.json` + `themes/pinkdark.json` |
| Vicinae | `vicinae-bin` (AUR) | `yay -S --needed --noconfirm ...` | `settings.json` + `themes/pinkdark.toml` |
| Neovim | `neovim` | `sudo pacman -S --needed --noconfirm ...` | LazyVim + PinkDark colorscheme |
| Firefox | `firefox` | `sudo pacman -S --needed --noconfirm ...` | `user.js` + `userChrome.css` + `userContent.css` |
| Zen Browser | `zen-browser-bin` (AUR) | `yay -S --needed --noconfirm ...` | the same `user.js` / `userChrome.css` files in the Zen profile |
| Remove Vim | `vim` | `sudo pacman -Rns --noconfirm vim` | — |

If a program is already installed, `Enter` applies its PinkDark config (when
it has one) with the usual confirmation and backup. After an install PinkDark
is applied automatically. `sudo` is asked once via `sudo -v`; packages are
installed through `sudo -n pacman` or `yay`. Hyprlock needs `hyprlock`,
`hypridle` and `playerctl`; Zen needs its profile on disk (start Zen once so
it creates one). `OpenCL (NVIDIA)` checks for an NVIDIA GPU first and does
nothing on other cards. SDDM is no longer configured or touched by the
project as the system login manager.

Embedded details: `aliases.fish` contains the sudo aliases `uwu` and `www`
(`alias uwu='sudo'`, `alias www='sudo'`); the Arch button on Waybar
(`custom/launcher`) runs `vicinae toggle`, and the Vicinae settings and theme
(`settings.json` + `pinkdark.toml`) live in the repository and are applied by
the Vicinae module.

The Firefox profile is found through `~/.mozilla/firefox/profiles.ini` and
`~/.config/mozilla/firefox/profiles.ini` (the default profile Firefox opens).
Restart Firefox after applying.

Applying also removes the leftovers of the previous arch-uwu version:

- `~/.config/hypr/arch-uwu.{lua,conf}`
- `~/.config/kitty/arch-uwu.conf`
- `~/.config/fish/conf.d/arch-uwu.fish`
- `~/.config/fastfetch/arch-uwu.jsonc`, `arch-uwu-logo.txt`
- `~/.config/waybar/arch-uwu.css`

## TUI

| Item | What it does |
|---|---|
| 01 Applications | install/remove: Yay, KIO Admin, Yazi, Ark, Wget, GitHub CLI, Clipboard, SwayNC, Hyprshot, Go, Python, Vicinae, Hyprpaper, Hyprlock, OpenCL (NVIDIA), Telegram, Discord, Zapret, KeePassXC, opencode, Neovim, Firefox, Zen Browser, Remove Vim |
| 02 Desktop Customization | Hyprland, Hyprlock, Cursor, Wallpaper |
| 03 Terminal / Bar / Launcher | Kitty, Fish, Fastfetch, Waybar, SwayNC, Wofi |
| 04 Application Themes | Neovim, Firefox |
| 05 GTK / Qt Appearance | GTK, KDE / Qt, Kvantum |
| 06 Femboyness Breakdown | category score and checks |
| 07 Backup & Restore | snapshots, rollback, named backups, one-file restore |
| 08 Apply Full PinkDark | apply every module at once |
| 09 About | |
| 10 Exit | |

Keys: `↑↓` / `j k` / `1-9`, `Enter` applies, `Esc` goes back, `q` quits.
In a module list, `Enter` on `[Apply all]` applies the whole group.

Before writing, the list of files is shown and confirmation is asked. Every
apply snapshots the files into `~/.local/share/arch-uwu/backups` (manifest +
copies + SHA-256). A failed write, read-back or validation (for example
`hyprctl configerrors`) rolls everything back. Snapshots can be restored
entirely or file by file.

## Femboyness

| Category | Weight | Modules |
|---|---|---|
| Hyprland | 150 | Hyprland |
| Waybar | 100 | Waybar, SwayNC |
| Terminal | 150 | Kitty, Fish, Fastfetch, Wofi, Vicinae |
| GTK / Qt | 150 | GTK, KDE / Qt, Kvantum |
| Application themes | 200 | Neovim, Firefox, opencode, Zen Browser, Zapret, Clipboard |
| Login screen | 100 | Hyprlock (lock screen + media player) |
| Cursor | 50 | Cursor (PinkDark) |
| Wallpaper | 50 | Wallpaper (PinkDark) |
| Overall consistency | 50 | every module matches the `pinkdark` preset |

Total **1000**. Points come only from real checks of the files on disk
(`internal/femboyness`), so "installed" does not mean "applied".

Cursor: theme `PinkDark` (hyprcursor + Xcursor) is installed to
`~/.local/share/icons/PinkDark`, and `XCURSOR_THEME` / `HYPRCURSOR_THEME` are
written to `hyprland.lua`, `environment.d` and GTK. Wallpapers: three PNGs
(`pinkdark-aurora.png`, `pinkdark-neko.png`, `pinkdark-grid.png`) go to
`~/.local/share/arch-uwu/wallpapers`, `hyprpaper.conf` selects `neko`, and
`hyprpaper` is started from `hyprland.lua`.

## Layout

```
cmd/arch-uwu           entry point
internal/pinkdark      modules and embedded PinkDark configs (configs/)
internal/palette       PinkDark palette and the single preset
internal/apps          applications list and pacman/yay commands
internal/module        module contract (Detect / Paths / Plan / Check)
internal/engine        snapshot -> atomic write -> verify -> reload -> rollback
internal/backup        snapshots and restore
internal/registry      module list and groups
internal/tui           stdlib-only Go TUI (80x24)
internal/femboyness    score
```

A module is a planner, not a writer: `Detect()` changes nothing, `Plan()`
returns only differing files, `Check()` reads real files. Re-applying is
idempotent.

## Tests

```bash
go test ./...
go vet ./...
```

Tests use a temporary `HOME` and fake binaries in `PATH`; they never touch
real configs or processes.
