//go:build headless

package main

import (
	"errors"

	"github.com/ha1tch/zarzara/pkg/host"
	"github.com/ha1tch/zarzara/pkg/host/headless"
	"github.com/ha1tch/zarzara/pkg/varvara"
)

func run(m *varvara.Machine, stdin <-chan byte) error {
	video := &headless.Video{Frames: *frames, Path: *out}
	var audio host.Audio
	rec := &headless.WAV{Path: *wav}
	if *wav != "" {
		audio = rec
	}
	err := host.Run(m, video, audio, stdin)
	return errors.Join(err, video.Err, rec.Err)
}
