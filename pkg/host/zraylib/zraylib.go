// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

//go:build !headless

// Package zraylib is the raylib video, input and audio driver.
package zraylib

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/ha1tch/zarzara/pkg/host"
	"github.com/ha1tch/zarzara/pkg/varvara"
)

// Controller button bits, in Varvara's order.
var keys = [8][]int32{
	{rl.KeyLeftControl, rl.KeyRightControl}, {rl.KeyLeftAlt, rl.KeyRightAlt},
	{rl.KeyLeftShift, rl.KeyRightShift}, {rl.KeyHome},
	{rl.KeyUp}, {rl.KeyDown}, {rl.KeyLeft}, {rl.KeyRight},
}

// Video is the window. Zoom is the size it opens at.
type Video struct {
	Zoom int
	tex  rl.Texture2D
	size image.Point
}

// New opens a window for a picture of the given size.
func New(screen image.Point, zoom int) *Video {
	zoom = max(zoom, 1)
	// raylib logs to stdout, which belongs to the ROM's console.
	rl.SetTraceLogLevel(rl.LogNone)
	rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.InitWindow(int32(screen.X*zoom), int32(screen.Y*zoom), "Zarzara")
	rl.SetExitKey(0) // Esc belongs to the ROM
	rl.SetTargetFPS(60)
	return &Video{Zoom: zoom, size: screen}
}

// window is the size in drawing units. The window does not ask for HighDPI, so
// that is the render size as it stands. It must not be divided by the content
// scale, which macOS reports as 2 on a Retina display all the same.
func window() (int, int) { return rl.GetRenderWidth(), rl.GetRenderHeight() }

// zoomKeys handles Cmd (Win on a PC) with PageUp and PageDown, which resize the
// window by one whole zoom. Varvara uses none of the three.
func (v *Video) zoomKeys(screen image.Point) {
	if !rl.IsKeyDown(rl.KeyLeftSuper) && !rl.IsKeyDown(rl.KeyRightSuper) {
		return
	}
	step := 0
	if rl.IsKeyPressed(rl.KeyPageUp) {
		step = 1
	}
	if rl.IsKeyPressed(rl.KeyPageDown) {
		step = -1
	}
	if step == 0 {
		return
	}
	// Step from the zoom on the screen, which differs from Zoom after a drag.
	w, h := window()
	_, _, s := host.Fit(w, h, screen.X, screen.Y)
	m := rl.GetCurrentMonitor()
	v.Zoom = host.StepZoom(int(s), step, screen.X, screen.Y, rl.GetMonitorWidth(m), rl.GetMonitorHeight(m))
	rl.SetWindowSize(screen.X*v.Zoom, screen.Y*v.Zoom)
	fmt.Fprintf(os.Stderr, "zarzara: scale %dx\n", v.Zoom)
}

func (v *Video) Poll(screen image.Point) host.Input {
	in := host.Input{Quit: rl.WindowShouldClose()}
	v.zoomKeys(screen)
	w, h := window()
	x, y, s := host.Fit(w, h, screen.X, screen.Y)
	if s > 0 {
		in.MouseX = min(max(int((float32(rl.GetMouseX())-x)/s), 0), screen.X-1)
		in.MouseY = min(max(int((float32(rl.GetMouseY())-y)/s), 0), screen.Y-1)
	}
	for bit, mb := range []rl.MouseButton{rl.MouseButtonLeft, rl.MouseButtonMiddle, rl.MouseButtonRight} {
		if rl.IsMouseButtonDown(mb) {
			in.Buttons |= 1 << bit
		}
	}
	wheel := rl.GetMouseWheelMoveV()
	in.Wheel = image.Pt(int(wheel.X), int(-wheel.Y))
	for bit, ks := range keys {
		for _, k := range ks {
			if rl.IsKeyDown(k) {
				in.Pad |= 1 << bit
			}
			if rl.IsKeyPressedRepeat(k) {
				in.Repeat = true
			}
		}
	}
	for c := rl.GetCharPressed(); c > 0; c = rl.GetCharPressed() {
		in.Chars = append(in.Chars, c)
	}
	in.Chars = append(in.Chars, editingKeys()...)
	return in
}

// editingKeys returns the keys that produce no text but still have a code in
// Controller/key: the editing keys, and Ctrl with a printable key.
func editingKeys() []rune {
	var out []rune
	hit := func(k int32) bool { return rl.IsKeyPressed(k) || rl.IsKeyPressedRepeat(k) }
	for _, k := range []struct {
		key  int32
		code rune
	}{
		{rl.KeyEnter, '\r'}, {rl.KeyKpEnter, '\r'}, {rl.KeyBackspace, '\b'},
		{rl.KeyTab, '\t'}, {rl.KeyEscape, 0x1b}, {rl.KeyDelete, 0x7f},
	} {
		if hit(k.key) {
			out = append(out, k.code)
		}
	}
	if !rl.IsKeyDown(rl.KeyLeftControl) && !rl.IsKeyDown(rl.KeyRightControl) {
		return out
	}
	shift := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	// raylib numbers printable keys by their ASCII value, letters in capitals.
	for k := int32(rl.KeySpace); k <= rl.KeyGrave; k++ {
		if !hit(k) {
			continue
		}
		c := rune(k)
		if c >= 'A' && c <= 'Z' && !shift {
			c += 'a' - 'A'
		}
		out = append(out, c)
	}
	return out
}

func (v *Video) Present(img *image.RGBA) error {
	size := img.Rect.Size()
	if size != v.size { // the ROM changed its screen: resize the window to suit
		rl.SetWindowSize(size.X*v.Zoom, size.Y*v.Zoom)
		v.size = size
	}
	if int(v.tex.Width) != size.X || int(v.tex.Height) != size.Y {
		if v.tex.ID != 0 {
			rl.UnloadTexture(v.tex)
		}
		blank := rl.GenImageColor(size.X, size.Y, rl.Black)
		v.tex = rl.LoadTextureFromImage(blank)
		rl.UnloadImage(blank)
	}
	rl.UpdateTexture(v.tex, unsafe.Slice((*color.RGBA)(unsafe.Pointer(&img.Pix[0])), len(img.Pix)/4))
	w, h := window()
	x, y, s := host.Fit(w, h, size.X, size.Y)
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)
	rl.DrawTextureEx(v.tex, rl.NewVector2(x, y), 0, s, rl.White)
	rl.EndDrawing()
	return nil
}

func (v *Video) Close() { rl.CloseWindow() }

const frames = 1024 // per stream buffer, about 23 ms

// Audio is a raylib stereo stream, fed from the main loop.
type Audio struct {
	stream rl.AudioStream
	src    host.Source
	// buf has its own allocation: cgo refuses a pointer into a struct that
	// also holds Go pointers, as this one does in src.
	buf []float32
}

func (a *Audio) Open(src host.Source) error {
	a.src = src
	a.buf = make([]float32, frames*2)
	rl.InitAudioDevice()
	if !rl.IsAudioDeviceReady() {
		fmt.Fprintln(os.Stderr, "zarzara: no audio device, continuing without sound")
	}
	rl.SetAudioStreamBufferSizeDefault(frames)
	a.stream = rl.LoadAudioStream(varvara.SampleRate, 32, 2)
	rl.PlayAudioStream(a.stream)
	return nil
}

func (a *Audio) Pump() {
	// The stream has two sub-buffers. The limit stops a device that drains
	// them at once from holding up the frame loop.
	for n := 0; n < 2 && rl.IsAudioStreamProcessed(a.stream); n++ {
		a.src.Render(a.buf)
		rl.UpdateAudioStream(a.stream, a.buf)
	}
}

func (a *Audio) Close() {
	rl.UnloadAudioStream(a.stream)
	rl.CloseAudioDevice()
}
