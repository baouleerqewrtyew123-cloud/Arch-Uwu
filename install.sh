#!/usr/bin/env bash
# arch-uwu PinkDark bootstrap for an existing Arch Linux + Hyprland desktop.
#
# Run it from a terminal as a normal user:
#   bash install.sh
#
# It only installs the core tools the PinkDark configs need. It never installs
# Discord, Telegram, KeePassXC, Zen Browser, yay, SDDM themes or anything else
# from the old project, and it never writes configs: apply them with
# ./arch-uwu after building.
set -euo pipefail

REPO_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

log()  { printf '\033[1;35m[arch-uwu]\033[0m %s\n' "$*"; }
ok()   { printf '\033[1;32m[arch-uwu]\033[0m %s\n' "$*"; }
err()  { printf '\033[1;31m[arch-uwu]\033[0m %s\n' "$*" >&2; }

if [[ ${EUID} -eq 0 ]]; then
    err "Не запускайте install.sh от root: он сам вызовет sudo там, где нужно."
    exit 1
fi

if command -v pacman >/dev/null 2>&1; then
    PKG=(kitty fish waybar dunst wofi fastfetch neovim firefox hyprpaper
         wl-clipboard xdg-desktop-portal xdg-desktop-portal-hyprland
         xdg-desktop-portal-gtk)
    log "Проверяю базовые пакеты: ${PKG[*]}"
    sudo -v
    sudo pacman -S --needed --noconfirm "${PKG[@]}"
else
    log "pacman не найден — пропускаю установку пакетов."
fi

if command -v go >/dev/null 2>&1; then
    log "Собираю arch-uwu..."
    (cd "$REPO_DIR" && go build -o arch-uwu ./cmd/arch-uwu)
    ok "Готово. Запустите: cd $REPO_DIR && ./arch-uwu"
else
    err "Go не установлен — установите go, затем: go build -o arch-uwu ./cmd/arch-uwu"
    exit 1
fi
