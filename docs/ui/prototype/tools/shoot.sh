#!/bin/sh
# 用法：tools/shoot.sh <名字> <hash> [宽] [高]   例：tools/shoot.sh ask 'demo=ask' 1440 900
CH=$(ls /tmp/chrome-headless-shell/*/*/chrome-headless-shell | head -1)
W=${3:-1440}; H=${4:-900}
cd "$(dirname "$0")/.."
TZ=Asia/Shanghai "$CH" --no-sandbox --hide-scrollbars --disable-gpu --window-size=$W,$H --virtual-time-budget=${VT:-3000} \
  --enable-logging=stderr --v=0 --screenshot="shots/$1.png" "file://$PWD/index.html#$2" 2>&1 | grep -E 'CONSOLE|Uncaught|ERROR:.*(js|JS)' | grep -v 'dbus\|gpu' | head -20
