#!/usr/bin/env bash
# arch-uwu PinkDark bootstrap for an existing Arch Linux + Hyprland desktop.
#
# Run it from a terminal as a normal user:
#   bash install.sh
#
# It only installs the core tools the PinkDark configs need. It never installs
# Discord, Telegram, KeePassXC, Zen Browser, yay, login managers or anything
# else from the old project, and it never writes configs: apply them with
# ./arch-uwu after building. On a machine with an NVIDIA GPU it also installs
# OpenCL (opencl-nvidia + ocl-icd).
set -euo pipefail

REPO_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

log()  { printf '\033[1;35m[arch-uwu]\033[0m %s\n' "$*"; }
ok()   { printf '\033[1;32m[arch-uwu]\033[0m %s\n' "$*"; }
err()  { printf '\033[1;31m[arch-uwu]\033[0m %s\n' "$*" >&2; }

if [[ ${EUID} -eq 0 ]]; then
    err "Не запускайте install.sh от root: он сам вызовет sudo там, где нужно."
    exit 1
fi

# True when a PCI display controller from NVIDIA (vendor 0x10de) is present.
# Works without lspci or the NVIDIA driver installed.
has_nvidia_gpu() {
    local dev class vendor
    for dev in /sys/bus/pci/devices/*; do
        [[ -r "$dev/vendor" && -r "$dev/class" ]] || continue
        vendor=$(<"$dev/vendor")
        class=$(<"$dev/class")
        [[ "$vendor" == "0x10de" && "$class" == 0x03* ]] && return 0
    done
    if command -v nvidia-smi >/dev/null 2>&1 && nvidia-smi -L >/dev/null 2>&1; then
        return 0
    fi
    return 1
}

if command -v pacman >/dev/null 2>&1; then
    PKG=(kitty fish waybar swaync rofi cliphist wtype jq curl wofi fastfetch neovim firefox hyprpaper
         hyprlock hypridle playerctl hyprshot hyprpicker wl-clipboard xdg-desktop-portal
         xdg-desktop-portal-hyprland xdg-desktop-portal-gtk)
    if has_nvidia_gpu; then
        PKG+=(opencl-nvidia ocl-icd)
        log "Найдена видеокарта NVIDIA — ставлю OpenCL: opencl-nvidia + ocl-icd."
    else
        log "Видеокарта NVIDIA не найдена — OpenCL для NVIDIA пропускаю."
    fi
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
