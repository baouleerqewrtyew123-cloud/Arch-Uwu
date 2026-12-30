<div align="center">

**English** · [Русский](README.ru.md)

</div>

<div align="center">
  <img src="assets/hero-en.svg" width="100%" alt="arch-uwu — Arch Linux Hyprland rice engine в стиле Catppuccin Mocha Lavender">
</div>

<p align="center">
  <img src="https://img.shields.io/badge/GO-1.24%2B%20%C2%B7%20stdlib%20only-171013?style=for-the-badge&logo=go&logoColor=f5e6e9" alt="Go 1.24+ · stdlib only">
  <img src="https://img.shields.io/badge/LINUX-Arch-171013?style=for-the-badge&logo=archlinux&logoColor=f5e6e9" alt="Linux · Arch">
  <img src="https://img.shields.io/badge/TUI-171013?style=for-the-badge&logo=windowsterminal&logoColor=f5e6e9" alt="TUI">
  <img src="https://img.shields.io/badge/VERSION-0.6.0-171013?style=for-the-badge&logo=git&logoColor=f5e6e9" alt="Version 0.6.0">
  <img src="https://img.shields.io/badge/LICENSE-GPL--3.0--or--later-171013?style=for-the-badge&logo=opensourceinitiative&logoColor=f5e6e9" alt="License GPL-3.0-or-later">
</p>

<div align="center">
  <img src="assets/divider.svg" width="100%" alt="">
</div>

**A TUI that turns an already installed Arch Linux into a coherent Catppuccin Mocha (Lavender) rice.**

`arch-uwu` is a rice engine for Hyprland desktops. You run it, pick a theme preset, pick what to restyle, look at the exact list of files that will change, confirm — and your terminal, bar, launcher, GTK/Qt apps, wallpapers, cursor, sounds, animations and login screen all end up in one pastel palette.

The TUI itself is **not** a package manager, an installer or a system optimizer: it never installs or removes programs, and it never touches your configs without a backup and an automatic rollback. For a fresh Hyprland desktop there is a separate optional bootstrap script, [`install.sh`](install.sh) (see below).

> The whole project is a little bit of a joke: it measures your **Femboyness** percentage, throws `uwu` memes at you and ships an ASCII cat. All jokes can be switched off with `-no-humor`. The jokes never get in the way of real work.

<div align="center">
  <img src="assets/divider.svg" width="100%" alt="">
</div>

## 📥 Download & quick start

There is no prebuilt binary yet — arch-uwu is a single Go program with **no external dependencies**, so it builds in seconds (Go 1.24+; Linux only, the TUI is `//go:build linux`).

```bash
git clone https://github.com/baouleerqewrtyew123-cloud/Arch-Uwu.git
cd Arch-Uwu
go build -o arch-uwu ./cmd/arch-uwu
./arch-uwu
```

Or download the repository as a ZIP from the green **Code** button on GitHub and run `go build` inside the unpacked folder.

**Requirements:** an already installed Arch Linux with a Hyprland session (or at least the apps you want to restyle in `$PATH`), Go 1.24+, a terminal of at least **80×24**, and `python3` only if you want to run the smoke test.

### 🚀 Bootstrap installer (`install.sh`)

Run this **inside a terminal in your Hyprland session** as a normal user (not root):

```bash
git clone https://github.com/baouleerqewrtyew123-cloud/Arch-Uwu.git
cd Arch-Uwu
bash install.sh
```

It prepares a ready-to-use Hyprland desktop and only asks for `sudo` once:

- **Kitty** — installs it, or offers to update it if it is already installed.
- **Hyprland helpers** — `wl-clipboard`, `cliphist`, `xdg-desktop-portal` with the Hyprland and GTK backends, **Waybar** (status bar), `hyprpolkitagent` (authentication agent), **wofi** (launcher), `fish` and `fastfetch`.
- **AUR helper yay** — built and installed from the AUR if it is missing.
- **Apps via pacman** — Discord, Telegram (`telegram-desktop`), KeePassXC, Firefox, opencode, Neovim (the old `vim` is removed first), Fastfetch and **Zen Browser** (`zen-browser-bin` from the AUR via `yay`/`paru`/`makepkg`). Also installs **`sddm-silent-theme`** through `yay -S sddm-silent-theme` when it is not installed yet.
- **Fish** — becomes the login shell, and its `~/.config/fish/config.fish` gets the interactive `fastfetch` block inside a managed `# >>> arch-uwu >>>` block.
- **Stars for sudo** — creates `/etc/sudoers.d/10_pwfeedback` with `Defaults pwfeedback` so the sudo password is shown as `**` instead of an empty prompt (validated with `visudo -cf`).
- **Configs** — writes [`configs/fastfetch/config.jsonc`](configs/fastfetch/config.jsonc) (the uwu-key Fastfetch layout) to `~/.config/fastfetch/config.jsonc`, plus the dark-pink **wofi** `config` and `style.css`. Existing files are backed up as `<file>.bak.<timestamp>` first.
- **Cat mascot** — prints a cat with meme phrases at every step: happy `(=^▽^=)` on success and crying `(=T_T=)` on errors.

An Arch `PKGBUILD` is included, but its `url` and checksum are placeholders and it has not been tested with `makepkg` — treat it as a starting point.

> arch-uwu changes your configs. Run it once, look at what it shows in the confirmation dialog, and make sure your own backups exist. (It makes its own, too — see `Backup & Restore`.)

<div align="center">
  <img src="assets/divider.svg" width="100%" alt="">
</div>

## 🕹️ Usage

```
arch-uwu              start the interactive TUI
arch-uwu -status      print the Femboyness breakdown and exit (read-only, writes nothing)
arch-uwu -no-humor    disable all jokes
arch-uwu -version     print the version
```

### TUI

| Menu entry | What it does |
|---|---|
| 01 Desktop Customization | Hyprland settings, live preview, apply, remove |
| 02 Terminal / Bar / Launcher | Kitty, Fish, Fastfetch, Waybar, Rofi |
| 03 Application Themes | 11 app themes, per-app selection |
| 04 GTK / Qt Appearance | GTK 3/4, Qt, Kvantum, Hyprlock, Hypridle, SwayNC, wlogout, dock, Swappy, screenshot binds, Hyprsunset |
| 05 Wallpapers | generate / import wallpapers, swww transitions, timer |
| 06 Cursor, Sounds & Login | cursor theme & size, sounds, SDDM login theme |
| 07 Animation Settings | animation presets and knobs |
| 08 Femboyness Breakdown | your score, category by category, with the failing checks |
| 09 Backup & Restore | list snapshots, full or single-file restore, named backups, Restore Defaults |
| 10 Apply Full Rice | apply everything usable in one go |
| 11 About | version, status, credits |
| 12 Exit | |

Keys: `↑↓` / `j k` / digits to navigate (10–12 use a two-key window), `Enter` to select, `Esc` back, `q` quits; the mouse works for menus and rows.

### Femboyness categories

| Category | Weight | Category | Weight |
|---|---|---|---|
| Hyprland | 15 | App themes | 15 |
| Waybar | 10 | Login / lockscreen | 10 |
| Terminal | 10 | Effects | 5 |
| GTK / Qt | 10 | Consistency | 5 |
| Wallpapers | 10 | Cursor | 5 |
| | | Sounds | 5 |

Total = 100. Levels: 0–10 Vanilla Arch · 11–25 Suspiciously Custom · 26–40 Terminal Enjoyer · 41–60 Certified Rice Enthusiast · 61–75 Lavender Developer · 76–90 Advanced Unixporn Creature · 91–99 Senior Femboy Arch · 100 Ultimate Arch-Uwu Transcendence.

How the score is computed (`internal/femboyness`): per category, points = weight × passed/total checks over all usable modules in that category. A category with no usable module scores 0 and is shown as "stage N". A check passes only if the setting really takes effect on disk. Consistency needs at least two palette-using themed modules and gives points only when **all** of them agree on one preset. Installed-but-unthemed programs never earn points; nothing is awarded for "you have it installed".

<div align="center">
  <img src="assets/divider.svg" width="100%" alt="">
</div>

## ✨ Features

### Core
- **Hand-rolled TUI** — fixed 80×24 canvas, truecolor ANSI, keyboard + mouse, modals, progress, rounded panels. Written with the Go standard library only: **zero external dependencies** (no Bubble Tea, no Lip Gloss).
- **Palette presets** — Catppuccin Mocha in four flavours: **Lavender**, **Mauve**, **Pink** and **Minimal**. Every theme, config and generated wallpaper takes its colours from one place (`internal/palette`); no hardcoded hex anywhere.
- **Backup & restore** — every write is snapshotted first (manifest + copies + SHA-256). Restore is byte-exact and can itself be undone. Up to 50 automatic backups are kept, named backups (`n`) are never pruned, a single file (`f`) can be restored from any snapshot.
- **Automatic rollback** — the engine snapshots → writes atomically → reads back → reloads the app → validates. If any step fails (including `hyprctl configerrors`), everything is rolled back to the previous state.
- **Restore Defaults** — removes only what arch-uwu created (managed blocks, generated files, our own includes); your own keys, comments and files stay untouched.
- **Idempotent** — running it twice writes nothing the second time; `Plan()` only returns files that actually differ.
- **Skipped, not faked** — modules whose program is missing are reported and skipped. There are no dead buttons: every menu entry has a real module behind it.

### What gets themed

| Area | Modules |
|---|---|
| **Hyprland** | Full Hyprland config — decoration, blur, shadows, gaps, borders, animations, binds — written to a managed `arch-uwu.conf` / `arch-uwu.lua`, with live preview via `hyprctl keyword` / `hyprctl eval`. Supports both legacy `.conf` and **Hyprland 0.55+/0.57+ Lua mode** (`hyprland.lua` + `require("arch-uwu")`). |
| **Terminal, bar, launcher** | **Kitty** (colours, font, size, opacity), **Fish** (prompt + greeting), **Fastfetch** (5 selectable ASCII cat logos), **Waybar** (colours + optional Top/Bottom/Floating/Minimal layouts, separators, 12/24 h clock), **Rofi**. |
| **Application themes** | **Neovim** (LazyVim), **Firefox** (userChrome/user.js), **btop**, **yazi**, **cava**, **eza**, **bat**, **tmux**, **pipes.sh**, **cbonsai**, **hyfetch** — per-app include/exclude, apply selected, remove one theme. |
| **Desktop / GTK / Qt** | **GTK 3 & 4**, **qt5ct / qt6ct**, **Kvantum**, **Hyprlock**, **Hypridle**, **Hyprsunset**, **SwayNC**, **wlogout**, **nwg-dock-hyprland**, **Swappy**, **Grim/Slurp screenshot binds**. |
| **Wallpapers** | Six wallpapers **drawn by the program itself** with Go's `image` package (not downloaded, not embedded art), import of your own images, **swww** transitions, an optional rotating timer, optional Hyprlock background. |
| **Cursor & sounds** | Cursor theme and size via Hyprland env, Qt/Xwayland `XCURSOR_*` and GTK; listings of installed themes (never installed). Sounds: GTK sound theme, login and greeting sounds played at session start (`pw-play` → `paplay` → `aplay`), volume, previews, your own files. |
| **Animations** | Five animation presets (Smooth, Liquid Glass, Lavender Dream, Minimal, Maximum Aesthetic), speed, intensity, bezier curve, per-group on/off — written to Hyprland in both `.conf` and Lua form. |
| **Login screen** | **SDDM** theme picker: uses an *already installed* Catppuccin Mocha theme and writes `/etc/sddm.conf.d/zz-arch-uwu.conf`. The only step that uses `sudo`, asked once after showing the file list; the program itself never runs as root and never sees your password. |

Details worth knowing:

- **Kitty** gets its own `arch-uwu.conf` + an `include` line; the font option only accepts fonts that really exist (`fc-list : family`) — arch-uwu never installs fonts.
- **Waybar** always gets `arch-uwu.css` imported at the top of `style.css`. A layout other than "keep my config" **replaces** your `config`/`config.jsonc` after confirmation: the original is kept as `<name>.arch-uwu-orig` and restored when you switch back to "keep my config" or run Restore Defaults.
- **Neovim** theming applies only with LazyVim (writes `lua/plugins/arch-uwu.lua`); **Firefox** needs a restart; **btop** refuses to apply while btop is running; **eza** keeps a copy of your `theme.yml`; **bat** requires a bat that ships the "Catppuccin Mocha" theme; **pipes.sh / cbonsai** need Fish; **hyfetch** merges the preset into `hyfetch.json` (copy kept).
- **Screenshot binds** — picks keys from a preset list, scans your own Hyprland files first and *skips* any key you already use instead of overriding it.
- **Opt-in, not imposed** — Hypridle and Hyprsunset are off by default and never replace a config of your own; they are only created when you have none.
- **Cursor** — theme list is scanned from `~/.icons`, `$XDG_DATA_HOME/icons`, `/usr/share/icons`; lavender/catppuccin/pastel/purple/paw/neko themes are listed first. Live switch via `hyprctl setcursor` only works for hyprcursor themes, otherwise re-login.
- **Sounds** — only real hooks: GTK sound-theme settings in `settings.ini`, and login/greeting sounds played by Hyprland at session start. arch-uwu does not run a daemon.
- **SDDM** — picks an already installed `catppuccin*mocha*` theme (accent word in the name wins; latte/frappe/macchiato never). It writes only a drop-in `/etc/sddm.conf.d/zz-arch-uwu.conf`, never edits `/etc/sddm.conf`, and refuses if `/etc/sddm.conf` sets another theme.

<div align="center">
  <img src="assets/divider.svg" width="100%" alt="">
</div>

## 🧠 How it works

### How it behaves

- It never installs or removes programs. A missing app → a clear message and a **skip**.
- It leaves system settings that are not related to customization alone. User configs need no root; elevation is used only where it is really needed (SDDM, `/usr/share`, `/etc`).
- A config is never overwritten without a backup, and user settings are kept: edits go only inside managed blocks (`fsx.UpsertBlock`) or in files arch-uwu generates with its own header.
- Before applying, it shows the list of files that will change and asks for confirmation.
- No fake features, no dead buttons, no stubs: a feature counts as done only when it is really applied **and** verified. Menu entries without a module are dimmed and unselectable.
- Images and sounds are not downloaded without the user's consent. Assets are generated in code (the wallpapers are drawn) or imported by the user.
- Re-running is safe (idempotent), and a failure rolls back automatically.
- The list of what was tested and what was not is at the bottom of this README.

### Module contract (`internal/module`)

A module is a **planner, never a writer**:

- `Detect()` → Installed (in `PATH`), Running, ConfigFound, Note. Must not modify anything. `Usable()` = Installed && ConfigFound.
- `Paths()` → every file it may touch (used for manual backups).
- `Plan()` → `[]Change{Path, Content, Mode, Delete, Desc}`; **omit files that already match** (empty = up to date). Return `*module.NotUsableError` when the app is missing/unconfigured (recorded as "skipped", not as a failure).
- `Check()` → `[]Check{Name, OK, Detail}` read **from the real files on disk**. A check passes only if the setting would actually take effect (e.g. Hyprland checks that `hyprland.conf` really `source`s our file).
- Optional: `Remover.Remove()` (Restore Defaults — must remove only what we created), `Live.Reload/Validate` (talk to the running app; a Validate error ⇒ engine rolls back), `Themed.Preset()` (preset ID or "" — feeds the Consistency score), `UsesPalette()`.

### Engine pipeline (`internal/engine`)

`snapshot all target paths → atomic write each change → read-back verify → Live.Reload → Live.Validate`. Any failure ⇒ `backup.Restore` + reload again, returns `*RollbackError`. A reload failure alone is only a warning. `engine.Restore` snapshots the current state first, so a restore can be undone. Applying (Full Rice, themes, restore) passes the **same** plans that were shown in the confirmation.

`fsx.WriteAtomic` preserves symlinks (stow/chezmoi) and existing permissions. Nothing writes a user config with `os.WriteFile` directly — everything goes through the engine so backup/verify/rollback apply.

### Privileged step (SDDM only)

The program never runs as root. User files are written as the user. Root-owned files are staged as base64 and moved in **one** two-phase `sh` script via `sudo -n sh -s` on stdin, after the user confirms the file list. `internal/privileged` first runs `sudo -v` on the user's terminal (the password is typed into `sudo`, arch-uwu never sees it), so a second prompt is impossible and a failure while staging changes nothing. Backup entries remember they are root-owned; restoring them uses the same single batch.

### Hyprland module (reference implementation)

- Writes `~/.config/hypr/arch-uwu.conf` (header `# managed by arch-uwu …`, `Remove` refuses to delete a file without it) and appends ONE managed block to `hyprland.conf`: `source = ~/.config/hypr/arch-uwu.conf` (last, so it wins). In Lua mode (Hyprland 0.55+): writes `arch-uwu.lua` and adds `require("arch-uwu")`.
- `Settings → Directives()` is the single source for both the generated file and live `hyprctl keyword` preview, so they can't drift.
- `Validate` fails only on `hyprctl configerrors` lines mentioning `arch-uwu.conf`, so a typo in your own config never triggers a rollback.
- Animation choices are recorded in a `uwu-anim:` header comment and read back by `Load()`, so hand-edits are detected.
- Syntax targets Hyprland ≥ 0.45 (`decoration:shadow:*`); older versions are rejected by Validate and rolled back.

### TUI notes (`internal/tui`)

- Raw mode via ioctl, hand-written SGR mouse + key parser, ANSI truecolor helpers. Fixed 80×24 canvas, centered; smaller terminals show a "too small" message.
- Single UI goroutine; long work runs via `App.async`, input is ignored while `busy`.
- Screens implement `Screen{Update, View}`; clickable regions are registered per frame in canvas coordinates, so the mouse works on menus and option rows. Tests walk every screen and scroll position and assert that all hit rects fit inside 80×24.
- `a.Refresh()` re-reads real state (runs subprocesses) after operations, never per frame.

### Project layout

```
cmd/arch-uwu            entry point (flags: -status, -no-humor, -version)
internal/palette        Catppuccin Mocha colours + presets — the single source of colour
internal/module         Module interface: Detect/Paths/Plan/Check + optional Remover/Live/Themed
internal/fsx            atomic write, managed blocks (UpsertBlock/Remove)
internal/backup         snapshots, restore, retention, named backups
internal/engine         Plans(), Run() pipeline, Restore()
internal/femboyness     categories, weights, calculator, levels
internal/privileged     sudo-auth + one-shot root batch for SDDM files
internal/registry       the ONE place modules are registered
internal/modules/*      one package per app / area:
  hyprland              reference module (settings, render, Lua mode, animations)
  themed                helper for "own theme file + one managed include" modules
  kitty fish fastfetch waybar rofi     stage 2
  apps                  stage 3: 11 application themes
  desktop               stage 4–6: GTK/Qt, Hyprlock, SwayNC, wlogout, dock, Swappy,
                        screenshot binds, Hypridle, Hyprsunset, cursor, wallpapers,
                        sounds, SDDM
internal/humor          optional jokes
internal/tui            hand-rolled UI (80×24 canvas, input parser, styles, screens)
scripts/smoke.py        pty end-to-end test of the TUI (fake HOME, fake Hyprland)
scripts/realcheck.sh    read-only diagnostic report for a real machine
```

### Adding a module

1. Create `internal/modules/<name>` implementing `module.Module` — copy `internal/modules/hyprland` as a template (including its test style), or use the `internal/modules/themed` helper for simple apps (own theme file + one managed include). A `themed.Spec` supports options (written into line 3 of the file header as `uwu-opts:`), `Prepare` (refuse an impossible selection), `Takeover` (opt-in replacement of one user file, original kept as `.arch-uwu-orig`), `Edits` (comment out conflicting user lines and restore them), `Off` (opt-in module disabled by default), `RequiresP`, `Notes`, `ExtraChecks`.
2. Colours come from `internal/palette` using the active preset — never hardcode hex.
3. Prefer our own file + one managed include; otherwise a managed block (`fsx.UpsertBlock` with the right comment syntax); otherwise ask before replacing (the backup covers it).
4. `Check()` must read disk and require the config to be loaded by the app (not just "file exists").
5. Implement `Remover` and `Themed`; implement `Live` if the app can reload/validate (e.g. `waybar` SIGUSR2, `kitty @ load-config`, `hyprctl reload`, `swaync-client -R/-rs`).
6. Register it in `registry.New()`. Menu, Apply Full Rice, backups, Restore Defaults and Femboyness pick it up automatically.
7. Tests: render→parse round trip for every preset, apply→check→remove restores bytes exactly, idempotent second plan is empty, missing app ⇒ NotUsable, deleting styling lowers checks, rejected config ⇒ rollback.
8. Run `gofmt -l .`, `go vet ./...`, `go test ./...`, the smoke test.

<div align="center">
  <img src="assets/divider.svg" width="100%" alt="">
</div>

## 🧪 Development & testing

```bash
go build -o arch-uwu ./cmd/arch-uwu
go vet ./... && gofmt -l .            # gofmt should print nothing
go test ./...
python3 -I scripts/smoke.py ./arch-uwu   # pty end-to-end test of the TUI (fake HOME, fake Hyprland)
./arch-uwu -status                       # read-only score
```

### What is tested and what is not

- **Verified in a real environment:** build, `go vet`, `gofmt`, `go test ./...`, `go test -race` (engine, backup, privileged, tui), the smoke test, all unit tests: every module × preset × option round trip, rollback on rejected configs, backup/restore + retention + root entries, TUI layout and hit-rects inside 80×24, whole-rice apply + idempotence + Restore Defaults lowering the score. Real `tmux 3.4`, real `sh` and real `texlua` are used wherever a test can use them (generated Lua is executed against a stub `hl`).
- **Tested against real programs:** tmux (its theme really takes effect) and `texlua` (Lua syntax). Everything else was written from upstream docs/source and tested with **fake binaries** in a temporary `$HOME`.
- **Not yet verified on a real desktop:** Hyprland (conf and Lua modes — keywords, preview, `hyprctl configerrors`), swww, Waybar, Kitty, Rofi, Fastfetch, Fish, GTK/Qt apps, Kvantum, SwayNC, wlogout, nwg-dock, Swappy, Hyprlock, Hypridle, Hyprsunset, a real SDDM and the real `sudo` password prompt inside the TUI, and mouse hit areas on several screens. Expect rough edges on a real machine.
- **Known limitations:** fixed 80×24 layout (not responsive); no CI; `PKGBUILD` untested (`url`/checksum placeholders); there are no editable "Femboyness settings" (menu 08 is read-only) because no setting would change anything; SwayNC's `transition-time` is not wired (arch-uwu does not own that file); Waybar and the dock have no animation settings.
- **Not implemented on purpose:** `nwg-look` (it only writes the same keys the GTK modules already write), system font and folder icons (behaviour/system-wide changes, not styling) — left out rather than faked.

If something breaks on your machine, run `sh scripts/realcheck.sh`: it writes `uwu-report.txt` (system info, program versions, build, vet, tests, smoke, read-only `-status`) without touching your configs.

<div align="center">
  <img src="assets/divider.svg" width="100%" alt="">
</div>

## ⚖️ License

**GPL-3.0-or-later** — see [`LICENSE`](LICENSE). You may use, study, change and share arch-uwu, and every modified version you distribute must stay free under the same terms.

*I use Arch btw.*

<div align="center">
  <img src="assets/divider.svg" width="100%" alt="">
</div>
<p align="center">
  <sub>🖤 <b>arch-uwu</b> · GPL-3.0-or-later · made with ♥ and uwu</sub>
</p>
