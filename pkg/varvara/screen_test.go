package varvara

import (
	"io"
	"testing"
)

func TestSpriteAndPalette(t *testing.T) {
	m := New(nil, io.Discard, io.Discard)
	d := &m.CPU.Dev
	d[0x08], d[0x09] = 0x0f, 0x00 // colour 1 red = f
	copy(m.CPU.Ram[0x200:], []byte{0x80})
	d[0x2c], d[0x2d] = 0x02, 0x00
	m.CPU.Out(0x2f, 0x01)
	if r, g, _, _ := m.Screen.Image().At(0, 0).RGBA(); r != 0xffff || g != 0 {
		t.Errorf("pixel r=%x g=%x", r, g)
	}
}
