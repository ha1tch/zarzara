#!/bin/sh
# Runs a command on a virtual framebuffer with Mesa's software GLX.
# Usage: scripts/xvfb.sh command [args...]
#        scripts/xvfb.sh ./zarzara roms/bur_uxn/life.rom
export LIBGL_ALWAYS_SOFTWARE=1
exec xvfb-run -a -s "-screen 0 1600x1200x24 +extension GLX" "$@"
