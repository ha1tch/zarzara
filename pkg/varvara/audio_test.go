package varvara

import (
	"io"
	"testing"
)

func TestNoteSoundsEndsAndCallsVector(t *testing.T) {
	m := New(nil, io.Discard, io.Discard)
	d := &m.CPU.Dev
	copy(m.CPU.Ram[0x200:], []byte{0xff, 0x00})
	// Vector at 0x0300 writes 7 to System/state.
	copy(m.CPU.Ram[0x300:], []byte{0x80, 7, 0x80, 0x0f, 0x17, 0x00})
	d[0x30], d[0x39], d[0x3b], d[0x3c], d[0x3e] = 0x03, 0x01, 2, 0x02, 0xf0
	m.CPU.Out(0x3f, 0x3c) // adsr 0001: release lasts 1/15 s
	out := make([]float32, SampleRate/15*2+8)
	m.Audio.Render(out)
	m.AudioVectors()
	var peak, right float32
	for i := 0; i < len(out); i += 2 {
		peak, right = max(peak, out[i]), max(right, out[i+1])
	}
	if peak == 0 || right != 0 {
		t.Errorf("left %v right %v", peak, right)
	}
	if halted, code := m.Halted(); !halted || code != 7 {
		t.Errorf("vector not run: %v %d", halted, code)
	}
}
