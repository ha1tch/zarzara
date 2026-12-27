// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package host

import (
	"image"

	"github.com/ha1tch/zarzara/pkg/varvara"
)

// Deliverer turns frame snapshots of input into device events. A host with its
// own frame loop uses one for each machine; Run does so itself.
type Deliverer struct{ last Input }

// Deliver tells m what has changed since the last call.
func (d *Deliverer) Deliver(m *varvara.Machine, in Input) {
	for _, c := range in.Chars {
		if c > 0 && c < 128 {
			m.Controller(in.Pad, uint8(c))
		}
	}
	if in.Pad != d.last.Pad || in.Repeat {
		m.Controller(in.Pad, 0)
	}
	if in.MouseX != d.last.MouseX || in.MouseY != d.last.MouseY || in.Buttons != d.last.Buttons || in.Wheel != (image.Point{}) {
		m.Mouse(in.MouseX, in.MouseY, in.Buttons, in.Wheel.X, in.Wheel.Y)
	}
	d.last = in
}
