#!/bin/sh
# Real-machine report for arch-uwu. Writes only to a temp dir and ./uwu-report.txt.
# Usage: sh scripts/realcheck.sh   (needs Go; run from the project root)
set -u
OUT="$PWD/uwu-report.txt"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
{
echo "== arch-uwu real-machine report  $(date -u +%FT%TZ)"
echo "== system"; uname -sr; echo "XDG_SESSION_TYPE=${XDG_SESSION_TYPE:-}"; echo "WAYLAND_DISPLAY=${WAYLAND_DISPLAY:-}"
echo "== go"; go version 2>&1
echo "== program versions (found / missing)"
for p in hyprctl Hyprland waybar kitty fish fastfetch rofi swww swww-daemon nvim firefox btop yazi cava eza bat tmux hyfetch \
         hyprlock hypridle hyprsunset swaync wlogout nwg-dock-hyprland swappy grim slurp kvantummanager qt5ct qt6ct sddm sudo pw-play paplay aplay; do
  if command -v "$p" >/dev/null 2>&1; then
    v=$("$p" --version 2>&1 </dev/null | head -n1)
    echo "FOUND   $p: $v"
  else echo "MISSING $p"; fi
done
echo "== hyprctl (live Hyprland only)"
command -v hyprctl >/dev/null 2>&1 && { hyprctl version 2>&1 | head -n3; hyprctl configerrors 2>&1 | head -n10; }
echo "== build"
go build -o "$TMP/arch-uwu" ./cmd/arch-uwu 2>&1 && echo "build ok"
echo "== go vet"; go vet ./... 2>&1 | tail -n 20
echo "== go test (sandboxed HOME; real binaries from your PATH where tests use them)"
HOME="$TMP/home" XDG_CONFIG_HOME="$TMP/home/.config" XDG_DATA_HOME="$TMP/home/.local/share" \
  go test -count=1 ./... 2>&1 | grep -v "no test files" | tail -n 60
echo "== smoke"
python3 -I scripts/smoke.py "$TMP/arch-uwu" 2>&1 | grep -v '^PASS' | tail -n 30
echo "== -status on YOUR real config (read-only)"
"$TMP/arch-uwu" -status 2>&1 | head -n 80
echo "== done"
} >"$OUT" 2>&1
echo "Report written to $OUT - send it to Claude."
