//go:build !headless

package main

import (
	"image"

	"github.com/ha1tch/zarzara/pkg/host"
	"github.com/ha1tch/zarzara/pkg/host/zraylib"
	"github.com/ha1tch/zarzara/pkg/varvara"
)

func run(m *varvara.Machine, stdin <-chan byte) error {
	video := zraylib.New(image.Pt(m.Screen.W, m.Screen.H), *scale)
	return host.Run(m, video, &zraylib.Audio{}, stdin)
}
