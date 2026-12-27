// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package host

// Fit places a picW x picH picture in a winW x winH window: the largest whole
// zoom that fits, centred, or scaled down if even 1x is too large. It follows
// ZenZX's picturefit.go.
func Fit(winW, winH, picW, picH int) (x, y, scale float32) {
	if picW <= 0 || picH <= 0 {
		return 0, 0, 1
	}
	scale = float32(min(winW/picW, winH/picH))
	if scale < 1 {
		scale = min(float32(winW)/float32(picW), float32(winH)/float32(picH))
	}
	x = float32(int((float32(winW) - float32(picW)*scale) / 2))
	y = float32(int((float32(winH) - float32(picH)*scale) / 2))
	return x, y, scale
}

// maxZoom is the largest zoom the zoom keys will choose.
const maxZoom = 8

// StepZoom is the zoom one step (+1 or -1) from the one in use, kept between 1
// and the largest at which the picture fits a monitor. An unknown monitor size
// (zero) sets no limit of its own.
func StepZoom(zoom, step, picW, picH, monW, monH int) int {
	limit := maxZoom
	if picW > 0 && picH > 0 && monW > 0 && monH > 0 {
		limit = min(limit, monW/picW, monH/picH)
	}
	return max(min(zoom+step, limit), 1)
}
