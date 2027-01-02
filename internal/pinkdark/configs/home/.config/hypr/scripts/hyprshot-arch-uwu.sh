#!/bin/sh
# arch-uwu screenshot helper around Hyprshot (region mode).
#   copy -> frozen selection, PNG to clipboard only (Print)
#   save -> frozen selection, PNG to ~/Pictures/Screenshots only (Print+Insert)
# A non-blocking flock ignores key presses while the selection menu is already open.
set -u

mode="${1:-copy}"
lock="${XDG_RUNTIME_DIR:-/tmp}/hyprshot-arch-uwu.lock"

exec 9>"$lock" || exit 0
if ! flock -n 9; then
    exit 0
fi

case "$mode" in
    copy)
        hyprshot -m region --clipboard-only -z
        ;;
    save)
        dir="$HOME/Pictures/Screenshots"
        mkdir -p "$dir" || exit 1
        file="$dir/Screenshot-$(date +%Y-%m-%d_%H-%M-%S).png"
        hyprshot -m region -z --raw > "$file" || true
        # Hyprshot's helper writes the PNG asynchronously after slurp exits,
        # so wait briefly for the file to appear instead of racing it.
        i=0
        while [ ! -s "$file" ] && [ "$i" -lt 20 ]; do
            sleep 0.05
            i=$((i + 1))
        done
        if [ -s "$file" ]; then
            notify-send -a Hyprshot -i "$file" "Скриншот сохранён" "$file"
        else
            rm -f "$file"
        fi
        ;;
    *)
        exit 2
        ;;
esac
