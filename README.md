# Zarzara

A Go implementation of Varvara, running on [uxngo](https://github.com/ha1tch/uxngo).

Go 1.22 or later is required.

```bash
scripts/setup-linux.sh                    # Ubuntu 24.04 packages, once
go build -tags x11 ./cmd/zarzara          # window (raylib, needs cgo)
go build -tags headless ./cmd/zarzara     # no window or graphics libraries
./zarzara file.rom [args...]
./zarzara -frames 120 -o shot.png file.rom   # headless build only
```

Without `-tags x11`, raylib on Linux also builds Wayland support, which needs
the Wayland development headers.

## Zoom

Cmd+PageUp and Cmd+PageDown (Win on a PC) zoom the window in and out in whole
steps. On a Mac laptop, PageUp and PageDown are Fn+Up and Fn+Down. Some desktops
keep Win shortcuts for themselves.

## Virtual framebuffer

These use Xvfb with Mesa's software GLX:

```bash
scripts/xvfb.sh ./zarzara roms/bur_uxn/life.rom
scripts/screenshot.sh roms/bur_uxn/life.rom life.png
scripts/keytest.sh                        # keyboard check against a real window
scripts/windowtest.sh                     # scaling and zoom check
```

`xvfb-run` merges stderr into stdout.

## Devices

| Device | State |
|---|---|
| System | Colours, state, stack pointers, expansion (16 banks). No debug port or metadata |
| Console | Output, arguments and stdin |
| Screen | Pixel, fill, sprite, auto, resize |
| Controller, Mouse, Datetime | Implemented |
| Audio | Four channels, ADSR, note-end vectors. The duration port is ignored |
| File | Two devices: read, write, append, delete, stat, directories |

Drivers live under `pkg/host`; see also `docs/EXTENDING.md`.

The File devices are confined to the ROM's own directory; `-root` chooses
another. A ROM can overwrite and delete anything under it, itself included.

Until the uxngo changes are published, `go.mod` expects a patched copy in `../uxngo`.

## Licence

Apache 2.0, <https://www.apache.org/licenses/LICENSE-2.0>.

Copyright (c) 2026 haitch <h@ual.li>, <https://oldbytes.space/@haitchfive>
