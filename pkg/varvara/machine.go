// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

// Package varvara implements Varvara devices on the uxngo CPU. It has no
// window: a host calls Frame and draws the image that Screen.Image returns.
package varvara

import (
	"io"
	"time"

	"github.com/ha1tch/uxngo/pkg/console"
	"github.com/ha1tch/uxngo/pkg/vm"
)

// Machine is one Varvara computer.
type Machine struct {
	CPU    *vm.Uxn
	Screen *Screen
	Audio  *Audio
	Now    func() time.Time
	// Root is the only directory the File devices may use. If it is empty,
	// every file operation fails.
	Root  string
	files [2]fileDevice
	extra [banks][]byte // banks above 0, allocated on first use
}

// New returns a machine with the ROM loaded and a 512x320 screen.
func New(rom []byte, stdout, stderr io.Writer) *Machine {
	m := &Machine{CPU: vm.NewUxn(), Now: time.Now}
	m.CPU.Load(rom)
	// A ROM too large for bank 0 continues in the banks above it.
	for n, rest := 1, rom[min(len(rom), 0xff00):]; n < banks && len(rest) > 0; n++ {
		rest = rest[copy(m.bank(n), rest):]
	}
	for i := range m.files {
		m.files[i] = fileDevice{m: m, base: 0xa0 + i*16}
	}
	m.Screen = newScreen(m.CPU, 512, 320)
	m.Audio = &Audio{cpu: m.CPU}
	console.Attach(m.CPU, stdout, stderr)
	in, out := m.CPU.DEI, m.CPU.DEO
	m.CPU.DEI = func(u *vm.Uxn, p uint8) uint8 {
		switch {
		case p >= 0x30 && p < 0x70:
			return m.Audio.dei(p)
		case p >= 0x22 && p <= 0x25:
			return m.Screen.size(p)
		case p >= 0xc0 && p <= 0xca:
			return dateByte(m.Now(), p)
		}
		return in(u, p)
	}
	m.CPU.DEO = func(u *vm.Uxn, p, v uint8) {
		out(u, p, v)
		m.Screen.deo(p)
		if p == 0x03 {
			m.expand(uint16(m.peek(0x02)))
		}
		if p >= 0xa0 && p < 0xc0 {
			m.files[(p-0xa0)>>4].deo(int(p & 0x0f))
		}
		if p >= 0x30 && p < 0x70 && p&0x0f == 0x0f {
			m.Audio.play(int(p>>4) - 3)
		}
	}
	return m
}

// Reset runs the ROM's reset vector.
func (m *Machine) Reset() { m.CPU.Eval(0x0100) }

// Frame runs the screen vector. Hosts call it 60 times a second.
func (m *Machine) Frame() { m.vector(0x20) }

// AudioVectors runs the vector of each note that has ended since the last call.
func (m *Machine) AudioVectors() {
	for n := range m.Audio.voices {
		if m.Audio.voices[n].ended {
			m.Audio.voices[n].ended = false
			m.vector(0x30 + n*16)
		}
	}
}

// SetArgs tells the ROM that arguments are waiting. Call it before Reset.
func (m *Machine) SetArgs(args []string) {
	if len(args) > 0 {
		m.CPU.Dev[0x17] = console.Arg
	}
}

// SendArgs delivers the arguments to the console vector. Call it after Reset.
func (m *Machine) SendArgs(args []string) {
	for i, arg := range args {
		for _, c := range []byte(arg) {
			m.ConsoleInput(c, console.Arg)
		}
		typ := console.ArgNext
		if i == len(args)-1 {
			typ = console.End
		}
		m.ConsoleInput('\n', typ)
	}
}

// ConsoleInput delivers one byte of the given type to the console vector.
func (m *Machine) ConsoleInput(c, typ uint8) {
	if halted, _ := m.Halted(); !halted {
		console.Input(m.CPU, c, typ)
	}
}

// Halted reports whether the ROM has set System/state, and the exit code.
func (m *Machine) Halted() (bool, int) {
	s := m.CPU.Dev[0x0f]
	return s != 0, int(s & 0x7f)
}

// Controller reports the buttons held and, if non-zero, a typed key.
func (m *Machine) Controller(buttons, key uint8) {
	m.CPU.Dev[0x82], m.CPU.Dev[0x83] = buttons, key
	m.vector(0x80)
	m.CPU.Dev[0x83] = 0
}

// Mouse reports the pointer position, button bits and wheel movement.
func (m *Machine) Mouse(x, y int, state uint8, scrollX, scrollY int) {
	m.poke(0x92, x)
	m.poke(0x94, y)
	m.CPU.Dev[0x96] = state
	m.poke(0x9a, scrollX)
	m.poke(0x9c, scrollY)
	m.vector(0x90)
	m.poke(0x9a, 0)
	m.poke(0x9c, 0)
}

func (m *Machine) peek(p int) int { return int(m.CPU.Dev[p])<<8 | int(m.CPU.Dev[p+1]) }

func (m *Machine) poke(p, v int) { m.CPU.Dev[p], m.CPU.Dev[p+1] = uint8(v>>8), uint8(v) }

func (m *Machine) vector(p int) {
	m.CPU.Eval(uint16(m.CPU.Dev[p])<<8 | uint16(m.CPU.Dev[p+1]))
}

func dateByte(t time.Time, p uint8) uint8 {
	y, d := t.Year(), t.YearDay()-1
	dst := 0
	if t.IsDST() {
		dst = 1
	}
	return [...]uint8{uint8(y >> 8), uint8(y), uint8(t.Month() - 1), uint8(t.Day()),
		uint8(t.Hour()), uint8(t.Minute()), uint8(t.Second()), uint8(t.Weekday()),
		uint8(d >> 8), uint8(d), uint8(dst)}[p-0xc0]
}
