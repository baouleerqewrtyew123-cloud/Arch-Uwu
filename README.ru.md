# arch-uwu — PinkDark

TUI-приложение для уже установленного Arch Linux (+ Hyprland), которое
применяет **твои собственные PinkDark-конфиги** (тёмно-розовая тема
`#1b1320` / `#ff8ad8` / `#c792ea`) и ничего кроме них.

## Что это за версия

Проект переделан под конкретную систему:

- Убраны Catppuccin-пресеты и все модули для софта, которого нет в системе:
  Discord, Telegram, KeePassXC, Zen Browser, btop, yazi, cava, eza, bat,
  tmux, pipes.sh, cbonsai, hyfetch, hyprsunset, wlogout, nwg-dock-hyprland,
  swappy, swww, звуки и т.п. Модуль SDDM удалён.
- Добавлены PinkDark-курсор (hyprcursor + Xcursor), три PinkDark-обои и
  модуль Wallpaper (hyprpaper), а также шкала Femboyness до **1000**.
- **Уведомления SwayNC** выезжают справа с пружиной, окна открываются и
  закрываются с `popin`, неактивные окна становятся заметно прозрачнее
  (55%), но остаются видны.
- **Hyprlock** снова в деле (раскладка вдохновлена
  FireDrop6000/hyprland-mydots): резкие PinkDark-обои блокировки, большие
  часы и русская дата, тонкое стеклянное поле пароля с анимированной
  ошибкой, компактный прозрачный плеер (трек, исполнитель, полоска
  перемотки с прошедшим и оставшимся временем, кликабельные
  prev/play-pause/next), значки в углах и видимый курсор мыши.
  `Super + L` блокирует сразу, Hypridle — через 5 минут простоя.
- Единственный пресет — **PinkDark** (палитра лежит в `internal/palette`).
- Модули больше ничего не генерируют «в стиле» темы: они применяют ровно
  твои файлы, встроенные в бинарник (`internal/pinkdark/configs/`).
- **Fastfetch** больше не подменяется на cat-конфиг. При открытии терминала
  работает твой `~/.config/fastfetch/config.jsonc`. Старые
  `arch-uwu.jsonc`, `arch-uwu-logo.txt` и `~/.config/fish/conf.d/arch-uwu.fish`
  (который запускал котика) удаляются при применении Fish/Fastfetch.

## Сборка и запуск

```bash
go build -o arch-uwu ./cmd/arch-uwu
./arch-uwu              # интерактивный TUI
./arch-uwu -status      # оценка Femboyness и проверки (только чтение)
./arch-uwu -no-humor    # без шуток
./arch-uwu -version
```

`install.sh` (необязательно) доустанавливает только базовые пакеты для
Hyprland-десктопа: `kitty`, `fish`, `waybar`, `swaync`, `rofi`, `cliphist`,
`wtype`, `jq`, `curl`, `wofi`, `fastfetch`, `neovim`, `firefox`, `hyprpaper`,
`hyprlock`, `hypridle`, `playerctl`, `hyprshot`, `hyprpicker`, `wl-clipboard`,
`xdg-desktop-portal*`. Если в системе есть видеокарта NVIDIA, скрипт
автоматически добавляет `opencl-nvidia` и `ocl-icd`; на других GPU OpenCL
для NVIDIA не ставится. Он ничего не ставит из Discord/Telegram/Zen Browser
и не перезаписывает конфиги — их применяет `./arch-uwu`.

## Что применяется (21 модуль)

| Меню | Модуль | Файлы |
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
| | **Firefox** | `<профиль>/user.js`, `chrome/userChrome.css`, `chrome/userContent.css` |
| | **Yazi** | `~/.config/yazi/theme.toml`, `~/.config/yazi/yazi.toml` |
| GTK / Qt Appearance | **GTK** | `~/.config/gtk-3.0/{settings.ini,gtk.css,colors.css}`, `gtk-4.0/*`, `~/.gtkrc-2.0` |
| | **KDE / Qt** | `~/.config/kdeglobals`, `~/.local/share/color-schemes/PinkDark.colors`, `~/.config/environment.d/50-pinkdark.conf` |
| | **Kvantum** | `~/.config/Kvantum/kvantum.kvconfig`, `PinkDark/PinkDark.kvconfig`, `PinkDark/PinkDark.svg` |
| Applications | **Clipboard** | `~/.config/rofi/config.rasi`, `pinkdark.rasi`, `scripts/clipboard.sh` (cliphist + rofi-wayland) |
| | **opencode** | `~/.config/opencode/cli.json`, `themes/pinkdark.json` |
| | **Vicinae** | `~/.config/vicinae/settings.json`, `~/.local/share/vicinae/themes/pinkdark.toml` |
| | **Zen Browser** | `<zen-профиль>/user.js`, `chrome/userChrome.css`, `chrome/userContent.css` |
| | **Zapret** | `/opt/zapret/config`, `/opt/zapret/ipset/zapret-hosts-user.txt` (через sudo, включает `zapret.service`) |

## Вкладка Applications

Первый пункт меню — установка и удаление повседневных программ. Для каждой
строки видно `installed` / `not installed`; `Enter` делает действие:

| Программа | Пакет | Установка | PinkDark |
|---|---|---|---|
| Yay (AUR helper) | `yay` | `git clone` AUR + `makepkg -si` | — |
| KIO Admin | `kio-admin` | `sudo pacman -S --needed --noconfirm ...` | — (проводник Dolphin от администратора) |
| Yazi | `yazi` | `sudo pacman -S --needed --noconfirm ...` | `theme.toml` + `yazi.toml` в стиле PinkDark |
| Ark | `ark` | `sudo pacman -S --needed --noconfirm ...` | Qt / KDE |
| Wget | `wget` | `sudo pacman -S --needed --noconfirm ...` | — |
| GitHub CLI (gh) | `github-cli` | `sudo pacman -S --needed --noconfirm ...` | — |
| Буфер обмена (cliphist + rofi) | `rofi` + `cliphist` + `wl-clipboard` + `wtype` + `jq` | `sudo pacman -S --needed --noconfirm ...` | frosted-меню rofi в PinkDark: текст, превью картинок, иконки/имена файлов; Super+V вставляет в активное поле |
| SwayNC (уведомления) | `swaync` | `sudo pacman -S --needed --noconfirm ...` | карточки с анимацией выезда, frosted glass (вместо Dunst) |
| Hyprshot (скриншоты) | `hyprshot` + `hyprpicker` | `sudo pacman -S --needed --noconfirm ...` | Print — область в буфер, Print+Insert — область на диск |
| Go | `go` | `sudo pacman -S --needed --noconfirm ...` | — |
| Python | `python` | `sudo pacman -S --needed --noconfirm ...` | — |
| Hyprpaper | `hyprpaper` | `sudo pacman -S --needed --noconfirm ...` | обои PinkDark + `~/.config/hypr/hyprpaper.conf` |
| Hyprlock | `hyprlock` + `hypridle` + `playerctl` | `sudo pacman -S --needed --noconfirm hyprlock hypridle playerctl` | экран блокировки + прозрачный плеер + `hypridle.conf` + скрипты + обои блокировки |
| OpenCL (NVIDIA) | `ocl-icd` + `opencl-nvidia` | `sudo pacman -S --needed --noconfirm ocl-icd opencl-nvidia` — только если найден GPU NVIDIA | — |
| Telegram | `telegram-desktop` | `sudo pacman -S --needed --noconfirm ...` | цветовая схема Qt / KDE |
| Discord | `discord` | `sudo pacman -S --needed --noconfirm ...` | GTK-тема (тёмная) |
| Zapret (DPI bypass) | `zapret-git` (AUR) | `yay -S --needed --noconfirm ...` | конфиг nfqws + хостлист Discord, включает `zapret.service` |
| KeePassXC | `keepassxc` | `sudo pacman -S --needed --noconfirm ...` | цветовая схема Qt / KDE |
| opencode | `opencode` | `sudo pacman -S --needed --noconfirm ...` | `cli.json` + `themes/pinkdark.json` |
| Vicinae | `vicinae-bin` (AUR) | `yay -S --needed --noconfirm ...` | `settings.json` + `themes/pinkdark.toml` |
| Neovim | `neovim` | `sudo pacman -S --needed --noconfirm ...` | LazyVim + PinkDark colorscheme |
| Firefox | `firefox` | `sudo pacman -S --needed --noconfirm ...` | `user.js` + `userChrome.css` + `userContent.css` |
| Zen Browser | `zen-browser-bin` (AUR) | `yay -S --needed --noconfirm ...` | те же `user.js` / `userChrome.css` для Zen-профиля |
| Remove Vim | `vim` | `sudo pacman -Rns --noconfirm vim` | — |

Если программа уже установлена, `Enter` на её строке применяет PinkDark-конфиг
(если он есть) с обычным подтверждением и бэкапом. После установки PinkDark
применяется автоматически. `sudo` спрашивается один раз через `sudo -v`,
пакеты ставятся через `sudo -n pacman` или `yay`. Для Hyprlock нужны
`hyprlock`, `hypridle` и `playerctl`; для Zen профиль должен существовать
(Zen нужно один раз запустить, чтобы появился профиль). `OpenCL (NVIDIA)`
перед установкой проверяет наличие GPU NVIDIA и на других видеокартах
ничего не делает. SDDM как системный вход в систему проект больше не
настраивает и не трогает.

Встроенные детали: `aliases.fish` содержит sudo-алиасы `uwu` и `www`
(`alias uwu='sudo'`, `alias www='sudo'`); кнопка Arch на Waybar
(`custom/launcher`) запускает `vicinae toggle`, а настройки и тема Vicinae
(`settings.json` + `pinkdark.toml`) лежат в репозитории и применяются модулем
Vicinae.

Профиль Firefox ищется в `~/.mozilla/firefox/profiles.ini` и
`~/.config/mozilla/firefox/profiles.ini` (по умолчанию используется тот, что
открывает Firefox). После применения Firefox нужно перезапустить.

При применении заодно удаляются старые следы прошлой версии arch-uwu:

- `~/.config/hypr/arch-uwu.{lua,conf}`
- `~/.config/kitty/arch-uwu.conf`
- `~/.config/fish/conf.d/arch-uwu.fish`
- `~/.config/fastfetch/arch-uwu.jsonc`, `arch-uwu-logo.txt`
- `~/.config/waybar/arch-uwu.css`

## TUI

| Пункт | Что делает |
|---|---|
| 01 Applications | установить/удалить: Yay, KIO Admin, Yazi, Ark, Wget, GitHub CLI, Clipboard, SwayNC, Hyprshot, Go, Python, Vicinae, Hyprpaper, Hyprlock, OpenCL (NVIDIA), Telegram, Discord, Zapret, KeePassXC, opencode, Neovim, Firefox, Zen Browser, Remove Vim |
| 02 Desktop Customization | Hyprland, Hyprlock, Cursor, Wallpaper |
| 03 Terminal / Bar / Launcher | Kitty, Fish, Fastfetch, Waybar, SwayNC, Wofi |
| 04 Application Themes | Neovim, Firefox |
| 05 GTK / Qt Appearance | GTK, KDE / Qt, Kvantum |
| 06 Femboyness Breakdown | счёт по категориям и проверкам |
| 07 Backup & Restore | снимки, откат, именные бэкапы, восстановление одного файла |
| 08 Apply Full PinkDark | применить все модули разом |
| 09 About | |
| 10 Exit | |

Клавиши: `↑↓` / `j k` / `1-9`, `Enter` — применить, `Esc` — назад, `q` — выход.
В списке модулей `Enter` на строке `[Apply all]` применяет всю группу.

Перед записью показывается список файлов и запрашивается подтверждение.
Перед каждой записью делается снимок в `~/.local/share/arch-uwu/backups`
(манифест + копии + SHA-256). При ошибке запись, проверка или валидация
(например, `hyprctl configerrors`) откатывают всё к прежнему состоянию.
Снимки можно восстановить целиком или по одному файлу.

## Femboyness

| Категория | Вес | Модули |
|---|---|---|
| Hyprland | 150 | Hyprland |
| Waybar | 100 | Waybar, SwayNC |
| Terminal | 150 | Kitty, Fish, Fastfetch, Wofi, Vicinae |
| GTK / Qt | 150 | GTK, KDE / Qt, Kvantum |
| Application themes | 200 | Neovim, Firefox, opencode, Zen Browser, Zapret, Clipboard |
| Login screen | 100 | Hyprlock (экран блокировки + плеер) |
| Cursor | 50 | Cursor (PinkDark) |
| Wallpaper | 50 | Wallpaper (PinkDark) |
| Overall consistency | 50 | все модули согласны с пресетом `pinkdark` |

Всего **1000**. Очки начисляются только по реальным проверкам файлов на диске
(`internal/femboyness`), поэтому «установлено» ≠ «применено».

Курсор: тема `PinkDark` (hyprcursor + Xcursor) встраивается в
`~/.local/share/icons/PinkDark`, а `XCURSOR_THEME` / `HYPRCURSOR_THEME`
прописываются в `hyprland.lua`, `environment.d` и GTK. Обои: три PNG
(`pinkdark-aurora.png`, `pinkdark-neko.png`, `pinkdark-grid.png`) ставятся
в `~/.local/share/arch-uwu/wallpapers`, `hyprpaper.conf` выбирает `neko`,
а `hyprpaper` запускается из `hyprland.lua`.

## Устройство

```
cmd/arch-uwu           точка входа
internal/pinkdark      модули и встроенные PinkDark-конфиги (configs/)
internal/palette       палитра PinkDark и единственный пресет
internal/apps          список приложений и команды pacman/yay
internal/module        контракт модуля (Detect / Paths / Plan / Check)
internal/engine        снимок → атомарная запись → проверка → reload → откат
internal/backup        снимки и восстановление
internal/registry      список и группы модулей
internal/tui           TUI на стандартной библиотеке Go (80×24)
internal/femboyness    подсчёт очков
```

Модуль — планировщик, а не писатель: `Detect()` ничего не меняет, `Plan()`
возвращает только отличающиеся файлы, `Check()` читает реальные файлы.
Повторный запуск идемпотентен.

## Тесты

```bash
go test ./...
go vet ./...
```

Тесты используют временный `HOME` и фейковые бинарники в `PATH`; настоящие
конфиги и процессы они не трогают.
