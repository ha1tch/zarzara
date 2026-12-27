#!/bin/sh
# Types at the real window under Xvfb and checks what reaches Controller/key.
set -e
cd "$(dirname "$0")/.."
go build -tags x11 -o zarzara ./cmd/zarzara
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# A dummy ALSA device, so that the audio path runs without a sound card.
printf 'pcm.!default { type null }\nctl.!default { type null }\n' >"$tmp/.asoundrc"
# A ROM that copies Controller/key to the console on each controller event.
printf '\240\001\007\200\200\067\000\200\203\026\200\030\027\000' >"$tmp/keys.rom"
scripts/xvfb.sh sh -c '
	HOME="$1" ./zarzara "$1/keys.rom" </dev/null >"$1/out" 2>"$1/err" &
	pid=$!
	sleep 3
	xdotool search --name Zarzara windowfocus --sync
	for k in a Return BackSpace Tab Escape Delete ctrl+h ctrl+shift+h b; do
		xdotool key --delay 150 "$k"
		sleep 0.2
	done
	kill -0 $pid && echo alive >"$1/alive"
	kill $pid
' sh "$tmp"
got=$(tr -d '\000' <"$tmp/out" | od -An -tx1 | tr -d ' \n')
want=610d08091b7f684862
if [ "$got" = "$want" ] && [ -f "$tmp/alive" ]; then
	echo "keytest: ok ($got)"
else
	echo "keytest: FAIL: got $got, want $want" >&2
	grep -v '^ALSA' "$tmp/err" | head -n 20 >&2
	exit 1
fi
