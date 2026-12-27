// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

// Package headless runs a machine with no window or sound card.
package headless

import (
	"encoding/binary"
	"image"
	"image/png"
	"os"

	"github.com/ha1tch/zarzara/pkg/host"
	"github.com/ha1tch/zarzara/pkg/varvara"
)

// Video runs for Frames frames and writes the last one to Path.
type Video struct {
	Frames int
	Path   string
	Err    error
	n      int
	last   *image.RGBA
}

func (v *Video) Poll(image.Point) host.Input {
	v.n++
	return host.Input{Quit: v.n > v.Frames}
}

func (v *Video) Present(f *image.RGBA) error { v.last = f; return nil }

func (v *Video) Close() {
	if v.last == nil {
		return
	}
	f, err := os.Create(v.Path)
	if err != nil {
		v.Err = err
		return
	}
	v.Err = png.Encode(f, v.last)
	if err := f.Close(); v.Err == nil {
		v.Err = err
	}
}

// WAV records 16-bit stereo audio, one sixtieth of a second per Pump.
type WAV struct {
	Path string
	Err  error
	src  host.Source
	pcm  []byte
}

func (w *WAV) Open(s host.Source) error { w.src = s; return nil }

func (w *WAV) Pump() {
	buf := make([]float32, varvara.SampleRate/60*2)
	w.src.Render(buf)
	for _, x := range buf {
		w.pcm = binary.LittleEndian.AppendUint16(w.pcm, uint16(int16(x*32767)))
	}
}

func (w *WAV) Close() {
	le := binary.LittleEndian
	h := []byte("RIFF")
	h = le.AppendUint32(h, uint32(36+len(w.pcm)))
	h = append(h, "WAVEfmt "...)
	h = le.AppendUint32(h, 16)
	h = le.AppendUint16(h, 1)
	h = le.AppendUint16(h, 2)
	h = le.AppendUint32(h, varvara.SampleRate)
	h = le.AppendUint32(h, varvara.SampleRate*4)
	h = le.AppendUint16(h, 4)
	h = le.AppendUint16(h, 16)
	h = append(h, "data"...)
	h = le.AppendUint32(h, uint32(len(w.pcm)))
	w.Err = os.WriteFile(w.Path, append(h, w.pcm...), 0o644)
}
