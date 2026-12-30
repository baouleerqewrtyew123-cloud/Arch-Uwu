#!/usr/bin/env bash
# arch-uwu bootstrap installer for an existing Arch Linux + Hyprland desktop.
#
# Run it from a terminal inside your Hyprland session as a normal user:
#   bash install.sh
#
# What it does:
#   1. installs Kitty (or offers to update it when it is already installed);
#   2. installs the Wayland/Hyprland helpers: wl-clipboard, cliphist,
#      xdg-desktop-portal (+ Hyprland/GTK backends), Waybar, hyprpolkitagent,
#      Wofi (launcher), Fish and Fastfetch;
#   3. installs the AUR helper yay, then Discord, Telegram, KeePassXC, Firefox,
#      opencode, Neovim (removing the old vim first), Zen Browser
#      (zen-browser-bin), sddm-silent-theme and Fastfetch;
#   4. makes Fish the login shell and adds the interactive Fastfetch block to
#      ~/.config/fish/config.fish (inside a managed "# >>> arch-uwu >>>" block);
#   5. enables asterisks in the sudo password prompt via
#      /etc/sudoers.d/10_pwfeedback (Defaults pwfeedback);
#   6. writes the arch-uwu Fastfetch config (config.jsonc) and the dark-pink
#      Wofi launcher config.
#
# Existing configs are backed up as <file>.bak.<timestamp> before replacing.
set -uo pipefail

REPO_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
CONFIG_DIR="$REPO_DIR/configs"
STAMP="$(date +%Y%m%d-%H%M%S)"
FAILED=()

CAT_IDLE='(=^.^=)'
CAT_HAPPY='(=^▽^=)'
CAT_CRY='(=T_T=)'

log()  { printf '\033[1;35m[arch-uwu] %s\033[0m %s\n' "$CAT_IDLE" "$*"; }
ok()   { printf '\033[1;32m[arch-uwu] %s\033[0m %s\n' "$CAT_HAPPY" "$*"; }
warn() { printf '\033[1;33m[arch-uwu] %s\033[0m %s\n' "$CAT_CRY" "$*" >&2; }
err()  { printf '\033[1;31m[arch-uwu] %s\033[0m %s\n' "$CAT_CRY" "$*" >&2; }

mascot() {
    local face="$1" phrase="$2"
    printf '\033[1;35m   /\\_/\\   \n  %s \n   > ^ <   \033[0m  %s\n\n' "$face" "$phrase"
}

ask() {
    local prompt="$1" reply=""
    if [[ ! -t 0 ]]; then
        return 1
    fi
    read -r -p "$prompt [y/N] " reply || return 1
    case "${reply,,}" in
        y|yes|д|да) return 0 ;;
        *) return 1 ;;
    esac
}

mascot "( ^.^ )" "уву! Котик запускает установку Arch-Uwu и уже точит лапки~"

if [[ ${EUID} -eq 0 ]]; then
    err "Не запускайте install.sh от root: он сам вызовет sudo там, где нужно."
    exit 1
fi

if ! command -v pacman >/dev/null 2>&1; then
    err "pacman не найден. Этот скрипт рассчитан на Arch Linux."
    exit 1
fi

if [[ -z "${HYPRLAND_INSTANCE_SIGNATURE:-}" ]]; then
    warn "Hyprland не обнаружен в текущей среде (HYPRLAND_INSTANCE_SIGNATURE пуст). Продолжаю."
fi

if ! command -v sudo >/dev/null 2>&1; then
    err "sudo не найден. Он нужен для установки пакетов и смены shell."
    exit 1
fi

if [[ ! -d "$CONFIG_DIR" ]]; then
    err "Не найдена папка configs рядом со скриптом: $CONFIG_DIR"
    exit 1
fi

# Ask for the sudo password once and keep the timestamp alive for the whole run.
log "Запрашиваю права sudo..."
if ! sudo -v; then
    err "Не удалось получить права sudo."
    exit 1
fi
( while true; do sudo -n true 2>/dev/null || exit; sleep 60; done ) &
SUDO_KEEPALIVE_PID=$!
trap 'kill "$SUDO_KEEPALIVE_PID" 2>/dev/null || true' EXIT

pkg_installed() { pacman -Qq "$1" >/dev/null 2>&1; }

pacman_install() {
    sudo pacman -S --needed --noconfirm "$@"
}

ensure_build_tools() {
    if ! command -v git >/dev/null 2>&1 || ! command -v makepkg >/dev/null 2>&1; then
        log "Ставлю base-devel и git (нужны для сборки из AUR)..."
        pacman_install base-devel git || return 1
    fi
}

# Build and install the yay AUR helper once, as a normal user.
install_yay() {
    if command -v yay >/dev/null 2>&1; then
        log "yay уже установлен: $(yay --version 2>/dev/null | head -n1)"
        return 0
    fi
    log "Ставлю AUR-хелпер yay..."
    ensure_build_tools || return 1
    local tmp rc
    tmp="$(mktemp -d)" || return 1
    if ! git clone --depth=1 https://aur.archlinux.org/yay.git "$tmp/yay"; then
        rm -rf "$tmp"
        return 1
    fi
    ( cd "$tmp/yay" && makepkg -si --noconfirm )
    rc=$?
    rm -rf "$tmp"
    if [[ $rc -eq 0 ]] && command -v yay >/dev/null 2>&1; then
        log "yay установлен."
        return 0
    fi
    return 1
}

install_aur() {
    local pkg="$1" helper tmp rc
    # yay is installed by this script; paru is accepted as a fallback.
    for helper in yay paru; do
        if command -v "$helper" >/dev/null 2>&1; then
            log "AUR: $helper -S --needed --noconfirm $pkg"
            # Run outside the repo: a PKGBUILD in the current directory would
            # make yay/paru treat this as a local build.
            ( cd /tmp && "$helper" -S --needed --noconfirm "$pkg" )
            return $?
        fi
    done

    # No AUR helper: build with makepkg.
    ensure_build_tools || return 1
    tmp="$(mktemp -d)" || return 1
    log "AUR: git clone https://aur.archlinux.org/${pkg}.git"
    if ! git clone --depth=1 "https://aur.archlinux.org/${pkg}.git" "$tmp/$pkg"; then
        rm -rf "$tmp"
        return 1
    fi
    ( cd "$tmp/$pkg" && makepkg -si --noconfirm )
    rc=$?
    rm -rf "$tmp"
    return $rc
}

backup_file() {
    local dest="$1"
    if [[ -f "$dest" ]]; then
        local bak="${dest}.bak.${STAMP}"
        cp -a -- "$dest" "$bak" && log "Бэкап: $bak"
    fi
}

install_config() {
    local src="$1" dest="$2"
    if [[ ! -f "$src" ]]; then
        warn "Нет файла конфига: $src"
        FAILED+=("config:$src")
        return 1
    fi
    mkdir -p -- "$(dirname -- "$dest")"
    if [[ -f "$dest" ]] && cmp -s -- "$src" "$dest"; then
        log "Без изменений: $dest"
        return 0
    fi
    backup_file "$dest"
    install -Dm644 -- "$src" "$dest" && log "Записан: $dest"
}

# Write the Fastfetch block into Fish's config.fish inside a managed block.
# Everything outside the markers is left byte-for-byte intact.
write_fish_config() {
    local block_src="$1"
    local cfg="$HOME/.config/fish/config.fish"
    local tmp

    if [[ ! -f "$block_src" ]]; then
        warn "Нет файла блока Fish: $block_src"
        FAILED+=("config:$block_src")
        return 1
    fi

    mkdir -p -- "$(dirname -- "$cfg")"
    tmp="$(mktemp)" || return 1

    if [[ -f "$cfg" ]]; then
        awk '
            /^# >>> arch-uwu >>>$/ { skip = 1; next }
            /^# <<< arch-uwu <<<$/ { skip = 0; next }
            !skip { print }
        ' "$cfg" > "$tmp"
    fi

    if [[ -s "$tmp" ]] && [[ -n "$(tail -c 1 "$tmp")" ]]; then
        printf '\n' >> "$tmp"
    fi
    {
        printf '# >>> arch-uwu >>>\n'
        cat -- "$block_src"
        printf '# <<< arch-uwu <<<\n'
    } >> "$tmp"

    if [[ -f "$cfg" ]] && cmp -s -- "$tmp" "$cfg"; then
        log "Без изменений: $cfg"
        rm -f -- "$tmp"
        return 0
    fi
    backup_file "$cfg"
    install -Dm644 -- "$tmp" "$cfg" && log "Записан: $cfg"
    rm -f -- "$tmp"
}

# ---------------------------------------------------------------------------
# 1. Kitty: install, or offer an update if it is already there.
# ---------------------------------------------------------------------------
log "Шаг 1/6: Kitty"
if pkg_installed kitty; then
    if ask "kitty уже установлена. Обновить kitty?"; then
        pacman_install kitty || { warn "Не удалось обновить kitty"; FAILED+=("kitty (update)"); }
    else
        log "kitty оставлена как есть."
    fi
else
    pacman_install kitty || { warn "Не удалось установить kitty"; FAILED+=("kitty"); }
fi

# ---------------------------------------------------------------------------
# 2. Wayland / Hyprland helpers + bar/shell + auth agent + launcher.
# ---------------------------------------------------------------------------
log "Шаг 2/6: wl-clipboard, cliphist, xdg-desktop-portal, Waybar, hyprpolkitagent, wofi, fish, fastfetch"
CORE_PKGS=(
    wl-clipboard
    cliphist
    xdg-desktop-portal
    xdg-desktop-portal-hyprland
    xdg-desktop-portal-gtk
    waybar
    hyprpolkitagent
    wofi
    fish
    fastfetch
)
if ! pacman_install "${CORE_PKGS[@]}"; then
    warn "Часть базовых пакетов не установилась (возможно, устарела база pacman — попробуйте sudo pacman -Syu)."
    FAILED+=("core packages")
fi

# ---------------------------------------------------------------------------
# 3. AUR helper yay, applications via pacman, AUR: Zen Browser + SDDM theme.
# ---------------------------------------------------------------------------
log "Шаг 3/6: yay, Discord, Telegram, KeePassXC, Firefox, opencode, Neovim, Zen Browser, sddm-silent-theme"

if ! install_yay; then
    warn "Не удалось установить yay — AUR-пакеты попробую собрать через makepkg."
    FAILED+=("yay")
fi

if pkg_installed vim; then
    log "Удаляю старый vim перед установкой neovim..."
    if ! sudo pacman -Rns --noconfirm vim; then
        warn "Не удалось удалить vim через pacman -Rns (возможно, от него зависит другой пакет)."
        FAILED+=("remove vim")
    fi
fi

APPS=(
    discord
    telegram-desktop
    keepassxc
    firefox
    opencode
    neovim
    fastfetch
)
if ! pacman_install "${APPS[@]}"; then
    warn "Часть приложений не установилась."
    FAILED+=("apps")
fi

if pkg_installed zen-browser || pkg_installed zen-browser-bin; then
    log "Zen Browser уже установлен."
elif pacman -Si zen-browser >/dev/null 2>&1; then
    pacman_install zen-browser || { warn "Не удалось установить zen-browser"; FAILED+=("zen-browser"); }
else
    log "zen-browser отсутствует в официальных репозиториях — ставлю zen-browser-bin из AUR..."
    if ! install_aur zen-browser-bin; then
        warn "Не удалось установить zen-browser-bin из AUR."
        FAILED+=("zen-browser-bin")
    fi
fi

# SDDM Silent theme: only when it is not installed yet ("если нет в файле").
if pkg_installed sddm-silent-theme; then
    log "sddm-silent-theme уже установлен."
else
    log "sddm-silent-theme отсутствует — ставлю: yay -S sddm-silent-theme"
    if ! install_aur sddm-silent-theme; then
        warn "Не удалось установить sddm-silent-theme из AUR."
        FAILED+=("sddm-silent-theme")
    fi
fi

# ---------------------------------------------------------------------------
# 4. Fish as the default shell.
# ---------------------------------------------------------------------------
log "Шаг 4/6: Fish как shell по умолчанию"
FISH_BIN="$(command -v fish || true)"
TARGET_USER="$(id -un)"
LOGIN_SHELL="$(getent passwd "$TARGET_USER" | awk -F: '{print $7}')"

if [[ -z "$FISH_BIN" ]]; then
    warn "fish не найден в PATH — не могу сделать его shell по умолчанию."
    FAILED+=("fish shell")
elif [[ "$LOGIN_SHELL" == "$FISH_BIN" ]]; then
    log "Fish уже является shell по умолчанию."
else
    if [[ ! -f /etc/shells ]] || ! grep -qxF -- "$FISH_BIN" /etc/shells; then
        printf '%s\n' "$FISH_BIN" | sudo tee -a /etc/shells >/dev/null
    fi
    if sudo chsh -s "$FISH_BIN" "$TARGET_USER"; then
        log "Shell по умолчанию изменён на $FISH_BIN (потребуется перелогин)."
    else
        warn "Не удалось сменить shell через chsh."
        FAILED+=("chsh fish")
    fi
fi

# ---------------------------------------------------------------------------
# 5. Sudo password feedback: show ******** instead of an empty prompt.
# ---------------------------------------------------------------------------
log "Шаг 5/6: звёздочки при вводе пароля sudo (pwfeedback)"
PW_FILE="/etc/sudoers.d/10_pwfeedback"
if [[ -f "$PW_FILE" ]] && sudo grep -qE '^[[:space:]]*Defaults[[:space:]]+pwfeedback([[:space:]]|$)' "$PW_FILE"; then
    log "$PW_FILE уже содержит 'Defaults pwfeedback'."
else
    PW_TMP="$(mktemp)" || PW_TMP=""
    if [[ -n "$PW_TMP" ]]; then
        if [[ -f "$PW_FILE" ]]; then
            sudo cat -- "$PW_FILE" > "$PW_TMP"
        else
            printf '# Show asterisks while typing the sudo password (pwfeedback)\n' > "$PW_TMP"
        fi
        if ! grep -qE '^[[:space:]]*Defaults[[:space:]]+pwfeedback([[:space:]]|$)' "$PW_TMP"; then
            printf 'Defaults pwfeedback\n' >> "$PW_TMP"
        fi
        if sudo visudo -cf "$PW_TMP" >/dev/null; then
            sudo install -Dm440 -o root -g root -- "$PW_TMP" "$PW_FILE" \
                && log "Записан $PW_FILE (sudo будет показывать ** при вводе пароля)."
        else
            warn "visudo отверг $PW_TMP — не трогаю $PW_FILE."
            FAILED+=("sudo pwfeedback")
        fi
        rm -f -- "$PW_TMP"
    fi
fi

# ---------------------------------------------------------------------------
# 6. Configs: Fish, Fastfetch, Wofi.
# ---------------------------------------------------------------------------
log "Шаг 6/6: конфиги Fish, Fastfetch и Wofi"
write_fish_config "$CONFIG_DIR/fish/fastfetch.fish"
install_config "$CONFIG_DIR/fastfetch/config.jsonc" "$HOME/.config/fastfetch/config.jsonc"
install_config "$CONFIG_DIR/wofi/config" "$HOME/.config/wofi/config"
install_config "$CONFIG_DIR/wofi/style.css" "$HOME/.config/wofi/style.css"

# ---------------------------------------------------------------------------
# Summary
# ---------------------------------------------------------------------------
printf '\n'
if [[ ${#FAILED[@]} -eq 0 ]]; then
    mascot "( ^▽^ )/" "мяу! Всё готово, котик радуется и мурчит~"
    ok "Готово! Перезапустите сессию Hyprland (или перелогиньтесь), чтобы применился Fish и новые программы."
else
    mascot "( T_T )" "няяя... котик плачет: часть шагов не удалась"
    warn "Готово с предупреждениями. Не удалось завершить:"
    for item in "${FAILED[@]}"; do
        printf '  - %s\n' "$item" >&2
    done
    exit 1
fi
