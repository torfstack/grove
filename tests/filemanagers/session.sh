#!/bin/bash
set -euo pipefail
test -f /.dockerenv
test "$HOME" = /home/tester
scripts=$(dirname "$(realpath "$0")")
source /etc/os-release
cd "$HOME"
export XDG_DATA_DIRS=/usr/local/share:/usr/share QT_QPA_PLATFORMTHEME=kde
openbox >/tmp/wm.log 2>&1 &
/tmp/fixture.test -test.run '^TestFileManagerGuest$' &
fixture=$!
for _ in {1..100}; do if test -f /tmp/fixture-ready; then break; fi; sleep .1; done
test -f /tmp/fixture-ready
python3 "$scripts/check.py"
for phase in online offline; do
    if [[ $phase == offline ]]; then
        touch /tmp/stop-fixture
        wait "$fixture"
    fi
    for fm in nautilus dolphin; do
        "$fm" "$HOME/Files" >/tmp/$fm.log 2>&1 &
        pid=$!
        sleep 4
        scrot -o /tmp/$fm.png
        python3 "$scripts/pixels.py" "$fm" "$phase" /tmp/$fm.png
        if [[ $phase == online ]]; then
            case "$ID/$fm" in
                ubuntu/dolphin) xdotool mousemove 580 245 click 3 ;;
                *)
                    if [[ $ID == ubuntu ]]; then
                        xdotool mousemove 480 260 click 1
                    else
                        xdotool mousemove 580 245 click 1
                    fi
                    xdotool key Home
                    sleep .4
                    xdotool key Shift+F10
                    ;;
            esac
            sleep .6
            scrot /tmp/$fm-menu.png
            case "$ID/$fm" in
                arch/nautilus) xdotool mousemove 525 788 click 1 ;;
                */nautilus) xdotool mousemove 525 705 click 1 ;;
                debian/dolphin) xdotool mousemove 730 569 click 1 ;;
                */dolphin) xdotool key End Up Up Return ;;
            esac
            sleep 1
            diff <(printf '%s\n' --status --account 2) /tmp/activated
            mv /tmp/activated /tmp/$fm-activation
            echo "$fm status action PASS"
        fi
        kill "$pid" || true
        wait "$pid" || true
        sleep 1
    done
done
