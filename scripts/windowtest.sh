#!/bin/sh
# Checks the window under Xvfb: the picture must fill it, and
# Super+PageUp/PageDown must zoom it. It cannot reproduce macOS Retina scaling.
set -e
cd "$(dirname "$0")/.."
go build -tags x11 -o zarzara ./cmd/zarzara
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
scripts/xvfb.sh sh -c '
	./zarzara -scale 2 roms/bur_uxn/darena.rom </dev/null >/dev/null 2>&1 &
	pid=$!
	sleep 3
	win=$(xdotool search --name Zarzara | head -n 1)
	xdotool windowfocus --sync "$win"
	# Window size, and the color 4 pixels in from the bottom right corner.
	state() {
		sleep 1
		# Without a window manager a grown window can leave the screen.
		xdotool windowmove --sync "$win" 0 0
		sleep 1
		import -window "$win" "$1/shot.png"
		set -- "$1" $(identify -format "%w %h" "$1/shot.png")
		pixel=$(convert "$1/shot.png" -crop "1x1+$(($2 - 4))+$(($3 - 4))" -format "%[fx:r>0.1?1:0]" info:)
		echo "$2x$3 $pixel"
	}
	state "$1"
	for k in Prior Prior Next Next Next; do
		xdotool keydown super; xdotool key --delay 150 $k; xdotool keyup super
		state "$1"
	done
	kill $pid
' sh "$tmp" >"$tmp/got"
# 512x320 on a 1600x1200 display: zoom 3 is the most that fits.
printf '%s 1\n' 1024x640 1536x960 1536x960 1024x640 512x320 512x320 >"$tmp/want"
if diff "$tmp/want" "$tmp/got"; then
	echo "windowtest: ok"
else
	echo "windowtest: FAIL (< wanted, > got)" >&2
	exit 1
fi
