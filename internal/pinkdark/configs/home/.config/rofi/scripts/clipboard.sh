#!/usr/bin/env bash
# arch-uwu clipboard menu: cliphist + rofi-wayland (script mode).
# Rows show text previews, image thumbnails and file icons/names.
# Selecting an item copies it and pastes it into the previously focused field.

set -u

cache="${XDG_CACHE_HOME:-$HOME/.cache}/arch-uwu-clipboard"
icons="/usr/share/icons/breeze-dark/mimetypes/32"
mkdir -p "$cache"

paste_into_active_window() {
    local class="${AW_CLASS:-}"
    (
        # wait until rofi has closed and focus is back on the target window
        i=0
        while pgrep -x rofi >/dev/null 2>&1 && [ "$i" -lt 40 ]; do
            sleep 0.05
            i=$((i + 1))
        done
        sleep 0.12
        case "$class" in
            kitty|Alacritty|alacritty|org.wezfurlong.wezterm|foot|com.mitchellh.ghostty)
                wtype -M ctrl -M shift -k v -m shift -m ctrl
                ;;
            *)
                wtype -M ctrl -k v -m ctrl
                ;;
        esac
    ) </dev/null >/dev/null 2>&1 &
}

if [ "${ROFI_RETV:-0}" = "1" ]; then
    id="${ROFI_INFO:-}"
    [ -n "$id" ] || exit 0
    printf '%s' "$id" | cliphist decode | wl-copy || exit 0
    paste_into_active_window
    exit 0
fi

# Initial call: build the menu rows.
# Delimit rows by \x1f inside row options, per rofi-script(5).
file_icon() {
    case "${1,,}" in
        png|jpg|jpeg|bmp|webp|svg|gif)     echo "$icons/image-x-generic.svg" ;;
        mp4|mkv|webm|avi|mov|m4v)          echo "$icons/video-x-generic.svg" ;;
        mp3|flac|wav|ogg|opus|m4a)         echo "$icons/audio-x-generic.svg" ;;
        zip|tar|gz|xz|zst|7z|rar)          echo "$icons/package-x-generic.svg" ;;
        pdf)                               echo "$icons/application-pdf.svg" ;;
        *)                                 echo "$icons/text-x-generic.svg" ;;
    esac
}

declare -A seen_thumbs=()
count=0
while IFS= read -r line; do
    [ -n "$line" ] || continue
    id="${line%%	*}"
    preview="${line#*	}"
    [ -n "$id" ] && [ "$id" != "$line" ] || continue
    count=$((count + 1))
    [ "$count" -le 80 ] || break

    clean="$(printf '%s' "$preview" | tr '\t\r\n' '   ')"

    if [[ "$preview" == "[[ binary data"* ]]; then
        # Image in clipboard history: make (and cache) a thumbnail.
        thumb="$cache/$id.png"
        if [ ! -s "$thumb" ]; then
            raw="$cache/raw-$id"
            if printf '%s' "$id" | cliphist decode > "$raw" 2>/dev/null; then
                if command -v magick >/dev/null 2>&1; then
                    magick "$raw" -thumbnail 220x220 -strip "$thumb" 2>/dev/null || mv "$raw" "$thumb"
                else
                    mv "$raw" "$thumb"
                fi
            fi
            rm -f "$raw"
        fi
        dims="$(printf '%s' "$clean" | sed -n 's/.* \([0-9][0-9]*x[0-9][0-9]*\) .*/\1/p')"
        label="Картинка${dims:+ $dims}"
        if [ -s "$thumb" ]; then
            printf '%s\0icon\x1f%s\x1finfo\x1f%s\x1fdisplay\x1f%s\n' "image $label" "$thumb" "$id" "$label"
        else
            printf '%s\0icon\x1f%s\x1finfo\x1f%s\x1fdisplay\x1f%s\n' "image $label" "$icons/image-x-generic.svg" "$id" "$label"
        fi
        continue
    fi

    # File list copied from a file manager (text/uri-list)?
    if [[ "$preview" == *"file://"* ]]; then
        decoded="$(printf '%s' "$id" | cliphist decode 2>/dev/null | tr -d '\r')"
        if [ -n "$decoded" ] && ! printf '%s\n' "$decoded" | grep -qv '^\(file://\|$\)'; then
            names=()
            paths=()
            while IFS= read -r uri; do
                [ -n "$uri" ] || continue
                path="$(printf '%b' "${uri#file://}" | sed 's/%20/ /g')"
                paths+=("$path")
                names+=("$(basename "$path")")
            done <<< "$decoded"
            if [ "${#names[@]}" -gt 0 ] && [ -e "${paths[0]}" ]; then
                label="$(IFS=', '; echo "${names[*]}")"
                (( ${#names[@]} > 2 )) && label="${names[0]}, ${names[1]} +$(( ${#names[@]} - 2 ))"
                filter="$(printf '%s ' "${names[@]}")"
                icon="$(file_icon "${names[0]}")"
                first="${paths[0]}"
                if [ -f "$first" ] && [[ "${first,,}" =~ \.(png|jpe?g|webp|gif|bmp|svg)$ ]]; then
                    thumb="$cache/file-$id.png"
                    if [ ! -s "$thumb" ] && command -v magick >/dev/null 2>&1; then
                        magick "$first" -thumbnail 220x220 -strip "$thumb" 2>/dev/null || true
                    fi
                    [ -s "$thumb" ] && icon="$thumb"
                fi
                printf '%s\0icon\x1f%s\x1finfo\x1f%s\x1fdisplay\x1f%s\n' "$filter" "$icon" "$id" "$label"
                continue
            fi
        fi
    fi

    # Plain text entry: no file icon, just the text itself.
    printf '%s\0info\x1f%s\n' "$clean" "$id"
done < <(cliphist list)

if [ "$count" -eq 0 ]; then
    printf '\0message\x1fБуфер обмена пуст\n'
fi
