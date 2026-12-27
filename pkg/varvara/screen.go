// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package varvara

import (
	"image"

	"github.com/ha1tch/uxngo/pkg/vm"
)

// blending maps [sprite pixel][colour nibble] to a screen colour.
var blending = [4][16]uint8{
	{0, 0, 0, 0, 1, 0, 1, 1, 2, 2, 0, 2, 3, 3, 3, 0},
	{0, 1, 2, 3, 0, 1, 2, 3, 0, 1, 2, 3, 0, 1, 2, 3},
	{1, 2, 3, 1, 1, 2, 3, 1, 1, 2, 3, 1, 1, 2, 3, 1},
	{2, 3, 1, 2, 2, 3, 1, 2, 2, 3, 1, 2, 2, 3, 1, 2},
}

// Screen is the two-layer, four-colour display.
type Screen struct {
	W, H   int
	layers [2][]uint8
	cpu    *vm.Uxn
}

func newScreen(u *vm.Uxn, w, h int) *Screen {
	s := &Screen{cpu: u}
	s.resize(w, h)
	return s
}

func (s *Screen) resize(w, h int) {
	s.W, s.H = min(max(w, 8), 1024), min(max(h, 8), 1024)
	s.layers = [2][]uint8{make([]uint8, s.W*s.H), make([]uint8, s.W*s.H)}
}

func (s *Screen) size(p uint8) uint8 {
	v := s.W
	if p >= 0x24 {
		v = s.H
	}
	if p&1 == 0 {
		return uint8(v >> 8)
	}
	return uint8(v)
}

func (s *Screen) peek(p int) int { return int(s.cpu.Dev[p])<<8 | int(s.cpu.Dev[p+1]) }

func (s *Screen) poke(p, v int) { s.cpu.Dev[p], s.cpu.Dev[p+1] = uint8(v>>8), uint8(v) }

func (s *Screen) set(layer, x, y int, c uint8) {
	if x >= 0 && y >= 0 && x < s.W && y < s.H {
		s.layers[layer][y*s.W+x] = c
	}
}

func (s *Screen) deo(p uint8) {
	switch p {
	case 0x23:
		if w := s.peek(0x22); w != s.W {
			s.resize(w, s.H)
		}
	case 0x25:
		if h := s.peek(0x24); h != s.H {
			s.resize(s.W, h)
		}
	case 0x2e:
		s.pixel()
	case 0x2f:
		s.sprite()
	}
}

func (s *Screen) pixel() {
	ctrl, auto := s.cpu.Dev[0x2e], s.cpu.Dev[0x26]
	x, y := int(int16(s.peek(0x28))), int(int16(s.peek(0x2a)))
	layer := int(ctrl>>6) & 1
	if ctrl&0x80 != 0 {
		x0, x1, y0, y1 := x, s.W, y, s.H
		if ctrl&0x10 != 0 {
			x0, x1 = 0, x
		}
		if ctrl&0x20 != 0 {
			y0, y1 = 0, y
		}
		for j := max(y0, 0); j < min(y1, s.H); j++ {
			for i := max(x0, 0); i < min(x1, s.W); i++ {
				s.set(layer, i, j, ctrl&3)
			}
		}
		return
	}
	s.set(layer, x, y, ctrl&3)
	if auto&1 != 0 {
		s.poke(0x28, x+1)
	}
	if auto&2 != 0 {
		s.poke(0x2a, y+1)
	}
}

func (s *Screen) sprite() {
	ctrl, auto := s.cpu.Dev[0x2f], s.cpu.Dev[0x26]
	x, y := int(int16(s.peek(0x28))), int(int16(s.peek(0x2a)))
	addr := uint16(s.peek(0x2c))
	layer, colour, two := int(ctrl>>6)&1, ctrl&0x0f, ctrl&0x80 != 0
	flipX, flipY := ctrl&0x10 != 0, ctrl&0x20 != 0
	dx, dy := int(auto&1)*8, int(auto&2)*4
	if flipX {
		dx = -dx
	}
	if flipY {
		dy = -dy
	}
	// Extra sprites step across the axis that auto does not advance along.
	stepX, stepY := int(auto&2)*4, int(auto&1)*8
	if flipX {
		stepX = -stepX
	}
	if flipY {
		stepY = -stepY
	}
	for n := 0; n <= int(auto>>4); n++ {
		for row := 0; row < 8; row++ {
			lo, hi := s.cpu.Ram[addr+uint16(row)], uint8(0)
			if two {
				hi = s.cpu.Ram[addr+uint16(row)+8]
			}
			py := row
			if flipY {
				py = 7 - row
			}
			for col := 0; col < 8; col++ {
				bit := 7 - col
				px := col
				if flipX {
					px = 7 - col
				}
				v := lo>>bit&1 | (hi>>bit&1)<<1
				if v != 0 || colour%5 != 0 {
					s.set(layer, x+n*stepX+px, y+n*stepY+py, blending[v][colour])
				}
			}
		}
		if auto&4 != 0 {
			if two {
				addr += 16
			} else {
				addr += 8
			}
		}
	}
	if auto&1 != 0 {
		s.poke(0x28, x+dx)
	}
	if auto&2 != 0 {
		s.poke(0x2a, y+dy)
	}
	s.poke(0x2c, int(addr))
}

// Image composes both layers using the System colours.
func (s *Screen) Image() *image.RGBA {
	var pal [4][3]uint8
	for i := range pal {
		for c := range pal[i] {
			b := s.cpu.Dev[0x08+c*2+i/2]
			if i&1 == 0 {
				b >>= 4
			}
			pal[i][c] = (b & 0x0f) * 0x11
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, s.W, s.H))
	for i, bg := range s.layers[0] {
		c := bg
		if fg := s.layers[1][i]; fg != 0 {
			c = fg
		}
		copy(img.Pix[i*4:], []uint8{pal[c][0], pal[c][1], pal[c][2], 0xff})
	}
	return img
}
