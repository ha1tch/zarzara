// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

// Package host runs a Varvara machine on interchangeable drivers. It imports
// no graphics or audio library.
package host

import (
	"image"

	"github.com/ha1tch/uxngo/pkg/console"
	"github.com/ha1tch/zarzara/pkg/varvara"
)

// Input is one frame's snapshot, in picture coordinates.
type Input struct {
	MouseX, MouseY int
	Buttons        uint8 // mouse: left, middle, right
	Wheel          image.Point
	Pad            uint8  // controller buttons
	Chars          []rune // typed text and editing keys
	Repeat         bool   // a held controller button auto-repeated
	Quit           bool
}

// Driver shows frames and reports input.
type Driver interface {
	Poll(screen image.Point) Input
	Present(frame *image.RGBA) error // must cope with a change of size
	Close()
}

// Audio plays what it pulls from a machine. Pump is called once a frame from
// the loop's goroutine; drivers must not read the source from any other.
type Audio interface {
	Open(src Source) error
	Pump()
	Close()
}

// Source produces interleaved stereo at varvara.SampleRate.
type Source interface{ Render(out []float32) }

// Run drives m until the ROM halts or the driver asks to quit. audio may be nil.
// stdin carries console input and may be nil; closing it signals the end.
func Run(m *varvara.Machine, d Driver, audio Audio, stdin <-chan byte) error {
	defer d.Close()
	if audio != nil {
		if err := audio.Open(m.Audio); err != nil {
			return err
		}
		defer audio.Close()
	}
	var keys Deliverer
	for {
		if halted, _ := m.Halted(); halted {
			return nil
		}
		in := d.Poll(image.Pt(m.Screen.W, m.Screen.H))
		if in.Quit {
			return nil
		}
		keys.Deliver(m, in)

		stdin = feed(m, stdin)
		m.Frame()
		if audio != nil {
			audio.Pump()
			m.AudioVectors()
		}
		if err := d.Present(m.Screen.Image()); err != nil {
			return err
		}
	}
}

// feed passes on the input waiting on stdin, without blocking. It returns nil
// once the channel has closed.
func feed(m *varvara.Machine, stdin <-chan byte) <-chan byte {
	for range 4096 {
		select {
		case c, ok := <-stdin:
			if !ok {
				m.ConsoleInput('\n', console.End)
				return nil
			}
			m.ConsoleInput(c, console.Stdin)
		default:
			return stdin
		}
	}
	return stdin
}
