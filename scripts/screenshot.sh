#!/bin/sh
# Runs a ROM in the window under Xvfb and captures the display.
# Usage: scripts/screenshot.sh file.rom out.png   (after building ./zarzara)
cd "$(dirname "$0")/.." || exit 1
[ $# = 2 ] || { echo "usage: $0 file.rom out.png" >&2; exit 2; }
exec scripts/xvfb.sh sh -c '
	./zarzara -scale 1 "$1" </dev/null &
	pid=$!
	sleep 3
	win=$(xdotool search --name Zarzara | head -n 1)
	import -window "$win" "$2"
	status=$?
	kill $pid
	exit $status
' sh "$1" "$2"
