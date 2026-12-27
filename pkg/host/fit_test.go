package host

import "testing"

func TestFit(t *testing.T) {
	for _, c := range []struct {
		ww, wh  int
		x, y, s float32
	}{{1024, 640, 0, 0, 2}, {1100, 700, 38, 30, 2}, {256, 320, 0, 80, 0.5}} {
		x, y, s := Fit(c.ww, c.wh, 512, 320)
		if x != c.x || y != c.y || s != c.s {
			t.Errorf("%dx%d: got %v %v %v", c.ww, c.wh, x, y, s)
		}
	}
}

func TestStepZoom(t *testing.T) {
	for _, c := range []struct{ zoom, step, monW, want int }{
		{2, 1, 1600, 3}, {3, 1, 1600, 3}, {2, -1, 1600, 1}, {1, -1, 1600, 1},
		{1, 1, 300, 1}, {8, 1, 0, 8},
	} {
		if got := StepZoom(c.zoom, c.step, 512, 320, c.monW, 1200); got != c.want {
			t.Errorf("%+v: got %d", c, got)
		}
	}
}
