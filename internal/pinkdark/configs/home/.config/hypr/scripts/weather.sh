#!/usr/bin/env bash
# PinkDark weather for Waybar and the lock screen.
#
# Usage:
#   weather.sh waybar   -> JSON for Waybar custom/weather (text, tooltip, class)
#   weather.sh lock     -> Pango markup for the lock-screen weather label
#   weather.sh text     -> plain one-line text
#
# Source priority:
#   1. Yandex Weather (https://yandex.ru/pogoda) - auto-located by IP, no API key
#   2. wttr.in JSON fallback (also no API key)
#   3. stale cache if the network is down
#
# The result is cached for 10 minutes in ~/.cache/arch-uwu/weather.cache.
set -u

MODE="${1:-text}"
CACHE_DIR="${XDG_CACHE_HOME:-$HOME/.cache}/arch-uwu"
CACHE_FILE="$CACHE_DIR/weather.cache"
TTL="${ARCH_UWU_WEATHER_TTL:-600}"
UA="Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0 Safari/537.36"

city="" condition="" temp="" feels="" wind="" humidity="" pressure="" ws="cloudy" source=""

load_cache() {
    local ignore_ttl="${1:-0}" now mtime
    [[ -r "$CACHE_FILE" ]] || return 1
    if [[ "$ignore_ttl" != "1" ]]; then
        now=$(date +%s)
        mtime=$(stat -c %Y "$CACHE_FILE" 2>/dev/null) || return 1
        (( now - mtime <= TTL )) || return 1
    fi
    # shellcheck disable=SC1090
    source "$CACHE_FILE" 2>/dev/null || return 1
    [[ -n "$temp" && -n "$city" ]]
}

save_cache() {
    mkdir -p "$CACHE_DIR" 2>/dev/null || return 0
    local tmp="$CACHE_FILE.$$"
    {
        printf 'city=%q\n' "$city"
        printf 'condition=%q\n' "$condition"
        printf 'temp=%q\n' "$temp"
        printf 'feels=%q\n' "$feels"
        printf 'wind=%q\n' "$wind"
        printf 'humidity=%q\n' "$humidity"
        printf 'pressure=%q\n' "$pressure"
        printf 'ws=%q\n' "$ws"
        printf 'source=%q\n' "$source"
    } >"$tmp" 2>/dev/null && mv -f "$tmp" "$CACHE_FILE" 2>/dev/null
    rm -f "$tmp" 2>/dev/null
}

classify() {
    local c
    c="${1,,}"
    case "$c" in
        *гроза*|*молни*)                    ws="thunder" ;;
        *снег*|*метель*|*пург*|*град*|*гололед*|*гололёд*) ws="snow" ;;
        *дождь*|*ливень*|*морос*)           ws="rain" ;;
        *туман*|*дымк*|*мгла*)              ws="fog" ;;
        *малооблач*|*переменн*)              ws="partly" ;;
        *ясно*|*солнеч*)                     ws="clear" ;;
        *облач*|*пасмур*)                    ws="cloudy" ;;
        *)                                   ws="cloudy" ;;
    esac
}

# Parse the auto-located Yandex Weather page. It contains a visually hidden
# summary right in the HTML, e.g.:
#   Москва, погода сейчас: Пасмурно. ... Температура воздуха -2°, ощущается
#   как −7°. Скорость ветра 3,8 м/с, южный. Давление 747 мм рт. ст..
#   Влажность 89%.
# plus an H1 with the city: <h1>Погода в Москве<p> (Москва, Россия)</p></h1>.
fetch_yandex() {
    local html fact prefix body h1 loc parts part i
    html=$(curl -fsSL --connect-timeout 3 --max-time 6 -A "$UA" \
        -H 'Accept-Language: ru-RU,ru;q=0.9' \
        'https://yandex.ru/pogoda' 2>/dev/null) || return 1
    [[ -n "$html" ]] || return 1

    fact=$(printf '%s' "$html" | grep -o '[^<>]*погода сейчас:[^<]*' | head -n 1) || return 1
    [[ -n "$fact" ]] || return 1

    prefix="${fact%%, погода сейчас:*}"
    body="${fact#*погода сейчас: }"
    condition="${body%%.*}"
    condition="${condition//$'\u200c'/}"
    condition="${condition//$'\u200b'/}"
    condition="${condition//$'\u2060'/}"
    condition="${condition#"${condition%%[![:space:]]*}"}"
    condition="${condition%"${condition##*[![:space:]]}"}"

    if [[ "$fact" =~ Температура\ воздуха\ ([+−-]?[0-9]+)° ]]; then
        temp="${BASH_REMATCH[1]//−/-}"
    fi
    if [[ "$fact" =~ ощущается\ как\ ([+−-]?[0-9]+)° ]]; then
        feels="${BASH_REMATCH[1]//−/-}"
    fi
    if [[ "$fact" =~ Скорость\ ветра\ ([0-9.,]+)\ м/с,\ ([а-яёА-ЯЁ]+) ]]; then
        wind="${BASH_REMATCH[1]} м/с, ${BASH_REMATCH[2]}"
    elif [[ "$fact" =~ Скорость\ ветра\ ([0-9.,]+)\ м/с ]]; then
        wind="${BASH_REMATCH[1]} м/с"
    fi
    if [[ "$fact" =~ Влажность\ ([0-9]+)% ]]; then
        humidity="${BASH_REMATCH[1]}"
    fi
    if [[ "$fact" =~ Давление\ ([0-9]+)\ мм ]]; then
        pressure="${BASH_REMATCH[1]}"
    fi
    [[ -n "$temp" ]] || return 1

    # Prefer the city from "(район, Город, Россия)" over the district name.
    city=""
    h1=$(printf '%s' "$html" | grep -o '<h1[^>]*>[^<]*<p[^>]*>[^<]*' | head -n 1)
    loc=$(printf '%s' "$h1" | sed 's/.*> (//; s/).*//')
    if [[ -n "$loc" ]]; then
        IFS=',' read -ra parts <<<"$loc"
        for ((i = ${#parts[@]} - 1; i >= 0; i--)); do
            part="${parts[$i]}"
            part="${part#"${part%%[![:space:]]*}"}"
            part="${part%"${part##*[![:space:]]}"}"
            case "$part" in
                ""|Россия|Российская\ Федерация|*область|*край|*республика*) continue ;;
            esac
            city="$part"
            break
        done
    fi
    if [[ -z "$city" ]]; then
        city="${prefix:-Погода}"
    fi

    source="Яндекс Погода"
    classify "$condition"
}

# Fallback: wttr.in returns JSON for the IP-located city and needs no key.
fetch_wttr() {
    local json
    command -v jq >/dev/null 2>&1 || return 1
    json=$(curl -fsSL --connect-timeout 3 --max-time 6 -A "$UA" \
        -H 'Accept-Language: ru-RU,ru;q=0.9' \
        'https://wttr.in/?format=j1&lang=ru' 2>/dev/null) || return 1
    [[ -n "$json" ]] || return 1

    city=$(printf '%s' "$json" | jq -r '.nearest_area[0].areaName[0].value // "Погода"' 2>/dev/null)
    condition=$(printf '%s' "$json" | jq -r '.current_condition[0].lang_ru[0].value // .current_condition[0].weatherDesc[0].value // "Облачно"' 2>/dev/null)
    temp=$(printf '%s' "$json" | jq -r '.current_condition[0].temp_C // empty' 2>/dev/null)
    feels=$(printf '%s' "$json" | jq -r '.current_condition[0].FeelsLikeC // empty' 2>/dev/null)
    wind=$(printf '%s' "$json" | jq -r '(.current_condition[0].windspeedKmph // "0") + " км/ч"' 2>/dev/null)
    humidity=$(printf '%s' "$json" | jq -r '.current_condition[0].humidity // empty' 2>/dev/null)
    pressure=$(printf '%s' "$json" | jq -r '.current_condition[0].pressure // empty' 2>/dev/null)
    [[ -n "$city" && -n "$temp" ]] || return 1
    [[ -n "$feels" ]] || feels="$temp"
    [[ -n "$condition" ]] || condition="Облачно"

    source="wttr.in"
    classify "$condition"
}

if ! load_cache; then
    if fetch_yandex || fetch_wttr; then
        save_cache
    elif load_cache 1; then
        :
    else
        city="Погода"
        condition="нет данных"
        temp="—"
        feels="—"
        wind=""
        humidity=""
        pressure=""
        ws="unknown"
        source=""
    fi
fi

case "$ws" in
    clear)   icon="󰖙"; color="#f9e2af" ;;
    partly)  icon="󰖕"; color="#d8a8ff" ;;
    cloudy)  icon="󰖐"; color="#c792ea" ;;
    fog)     icon="󰖑"; color="#b9a5b8" ;;
    rain)    icon="󰖗"; color="#89b4fa" ;;
    snow)    icon="󰼶"; color="#89dceb" ;;
    thunder) icon="󰖓"; color="#ff6b9d" ;;
    *)       icon="󰖐"; color="#c792ea"; ws="unknown" ;;
esac

plain_temp="$temp°"
[[ "$temp" == "—" ]] && plain_temp="—"

case "$MODE" in
    icon)
        # Big condition-coloured Nerd Font icon for the lock-screen weather card.
        printf "<span foreground='%s'>%s</span>" "$color" "$icon"
        ;;
    temp)
        printf "<span foreground='#f3e6f1' weight='bold'>%s</span>" "$plain_temp"
        ;;
    city)
        esc() { printf '%s' "$1" | sed 's/&/\&amp;/g; s/</\&lt;/g; s/>/\&gt;/g'; }
        printf "<span foreground='#ffd9f2' weight='bold'>%s</span>" "$(esc "$city")"
        ;;
    cond)
        esc() { printf '%s' "$1" | sed 's/&/\&amp;/g; s/</\&lt;/g; s/>/\&gt;/g'; }
        if [[ "$feels" == "—" ]]; then
            printf "<span foreground='#d8b4e2'>%s</span>" "$(esc "$condition")"
        else
            printf "<span foreground='#d8b4e2'>%s</span><span foreground='#b9a5b8'> · ощущается %s°</span>" \
                "$(esc "$condition")" "$feels"
        fi
        ;;
    details)
        esc() { printf '%s' "$1" | sed 's/&/\&amp;/g; s/</\&lt;/g; s/>/\&gt;/g'; }
        line=""
        [[ -n "$wind" ]] && line="Ветер $wind"
        [[ -n "$humidity" ]] && line+="${line:+ · }Влажность $humidity%"
        [[ -n "$pressure" ]] && line+="${line:+ · }$pressure мм"
        printf "<span foreground='#b9a5b8'>%s</span>" "$(esc "$line")"
        ;;
    waybar)
        text="$icon  $plain_temp"
        tip="$city · $condition · $plain_temp"
        [[ "$feels" != "—" ]] && tip+=", ощущается как $feels°"
        [[ -n "$wind" ]] && tip+=" · ветер $wind"
        [[ -n "$humidity" ]] && tip+=" · влажность $humidity%"
        [[ -n "$pressure" ]] && tip+=" · $pressure мм рт. ст."
        [[ -n "$source" ]] && tip+=$'\n'"Источник: $source"
        if command -v jq >/dev/null 2>&1; then
            jq -cn --arg text "$text" --arg tooltip "$tip" --arg class "$ws" \
                '{text: $text, tooltip: $tooltip, class: $class}'
        else
            esc() { printf '%s' "$1" | sed 's/\\/\\\\/g; s/"/\\"/g' | tr '\n' ' '; }
            printf '{"text":"%s","tooltip":"%s","class":"%s"}\n' "$(esc "$text")" "$(esc "$tip")" "$(esc "$ws")"
        fi
        ;;
    lock)
        esc() { printf '%s' "$1" | sed 's/&/\&amp;/g; s/</\&lt;/g; s/>/\&gt;/g'; }
        c_city=$(esc "$city")
        c_cond=$(esc "$condition")
        if [[ "$temp" == "—" ]]; then
            printf "<span foreground='%s' weight='bold'>%s  %s</span><span foreground='#b9a5b8'>  ·  %s</span>" \
                "$color" "$icon" "$c_city" "$c_cond"
        else
            printf "<span foreground='%s' weight='bold'>%s  %s</span><span foreground='#f3e6f1'>  ·  %s</span><span foreground='#ffd9f2' weight='bold'>  %s°</span><span foreground='#b9a5b8'>  ·  ощущается как %s°</span>" \
                "$color" "$icon" "$c_city" "$c_cond" "$temp" "$feels"
        fi
        ;;
    *)
        if [[ "$temp" == "—" ]]; then
            printf '%s %s · %s\n' "$icon" "$city" "$condition"
        else
            printf '%s %s · %s · %s°C (ощущается как %s°C)\n' "$icon" "$city" "$condition" "$temp" "$feels"
        fi
        ;;
esac
