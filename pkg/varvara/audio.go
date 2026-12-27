// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0
//
// Pitch rates follow Varvara's reference audio.c, Copyright (c) 2021-2023
// Devine Lu Linvega, Andrew Alderwick, Bad Diode. The envelope follows the
// written specification instead.

package varvara

import (
	"math"

	"github.com/ha1tch/uxngo/pkg/vm"
)

// SampleRate is the rate of the interleaved stereo output.
const SampleRate = 44100

type voice struct {
	on, loop, ended  bool
	addr             uint16
	length           int
	pos, inc         float64
	t                int
	a, d, s, r       int // envelope sections in samples
	left, right, env float32
}

// Audio is the four-channel sampler. It is not safe for concurrent use.
type Audio struct {
	cpu    *vm.Uxn
	voices [4]voice
}

func (a *Audio) peek(p int) int { return int(a.cpu.Dev[p])<<8 | int(a.cpu.Dev[p+1]) }

func (a *Audio) dei(p uint8) uint8 {
	v := &a.voices[p>>4-3]
	switch p & 0x0f {
	case 0x2:
		return uint8(int(v.pos) >> 8)
	case 0x3:
		return uint8(int(v.pos))
	case 0x4:
		return uint8(v.env * 255)
	}
	return a.cpu.Dev[p]
}

// play starts or stops the note described by the device at base.
func (a *Audio) play(n int) {
	base := 0x30 + n*16
	v := &a.voices[n]
	pitch := a.cpu.Dev[base+0xf]
	length := a.peek(base + 0xa)
	if pitch == 0 || length == 0 {
		*v = voice{}
		return
	}
	note := max(int(pitch&0x7f), 20)
	rate := float64(SampleRate) / 261.6
	if length <= 256 {
		rate = float64(length) // short samples are a single cycle
	}
	adsr, unit := a.peek(base+0x8), SampleRate/15
	vol := a.cpu.Dev[base+0xe]
	*v = voice{
		on: true, loop: pitch&0x80 == 0,
		addr: uint16(a.peek(base + 0xc)), length: length,
		inc: 0.00058853 * math.Pow(2, float64(note-20)/12) * rate,
		a:   (adsr >> 12) * unit, d: (adsr >> 8 & 15) * unit,
		s: (adsr >> 4 & 15) * unit, r: (adsr & 15) * unit,
		left: float32(vol>>4) / 15, right: float32(vol&15) / 15,
	}
}

// envelope returns the amplitude at the current time, and false once over.
func (v *voice) envelope() (float32, bool) {
	t := v.t
	if v.a+v.d+v.s+v.r == 0 {
		return 1, true
	}
	if t < v.a {
		return float32(t) / float32(v.a), true
	}
	if t -= v.a; t < v.d {
		return 1 - 0.5*float32(t)/float32(v.d), true
	}
	if t -= v.d; t < v.s {
		return 0.5, true
	}
	if t -= v.s; t < v.r {
		return 0.5 - 0.5*float32(t)/float32(v.r), true
	}
	return 0, false
}

// Render fills out with interleaved stereo samples.
func (a *Audio) Render(out []float32) {
	clear(out)
	for n := range a.voices {
		v := &a.voices[n]
		for i := 0; v.on && i+1 < len(out); i += 2 {
			env, alive := v.envelope()
			if v.pos >= float64(v.length) && v.loop {
				v.pos = math.Mod(v.pos, float64(v.length))
			}
			if !alive || v.pos >= float64(v.length) {
				v.on, v.ended, v.env = false, true, 0
				break
			}
			v.env = env
			// Centre the unsigned sample before scaling, so silence stays at zero.
			x := float32(int(a.cpu.Ram[v.addr+uint16(int(v.pos))])-128) / 128 * env / 4
			out[i] += x * v.left
			out[i+1] += x * v.right
			v.pos += v.inc
			v.t++
		}
	}
}
