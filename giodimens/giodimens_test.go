package giodimens

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/unit"
)

func TestItFollowsTheWindow(t *testing.T) {
	var w Window
	frame := func(width, height int, perDp, perSp float32) float32 {
		return w.Frame(layout.Context{
			Metric: unit.Metric{PxPerDp: perDp, PxPerSp: perSp}, Constraints: layout.Exact(image.Pt(width, height)),
		}).Sdp(16)
	}
	first := frame(600, 1066, 2, 2)
	d := w.d
	for _, step := range []struct {
		name          string
		width, height int
		perDp, perSp  float32
		sdp, wdp, ssp float32
	}{
		{"larger", 900, 1600, 2, 2, 24, 24, 24},
		{"rotated", 1600, 900, 2, 2, 24, 16 * 800 / 300.0, 24},
		{"on another monitor", 1600, 900, 1, 1, 48, 16 * 1600 / 300.0, 48},
		{"with larger text", 600, 1066, 2, 3, 16, 16, 24},
	} {
		if got := frame(step.width, step.height, step.perDp, step.perSp); got != step.sdp {
			t.Errorf("%s: Sdp(16) is %v, want %v", step.name, got, step.sdp)
		}
		if got := d.Wdp(16); got != step.wdp {
			t.Errorf("%s: Wdp(16) is %v, want %v", step.name, got, step.wdp)
		}
		if got := d.Ssp(16); got != step.ssp {
			t.Errorf("%s: Ssp(16) is %v, want %v", step.name, got, step.ssp)
		}
	}
	if first != 16 || w.d != d {
		t.Errorf("first %v; the same Dimens must stay", first)
	}
}

// A context without a scale happens in tests of the app. It must not give infinities.
func TestAnEmptyContext(t *testing.T) {
	var w Window
	if got := w.Frame(layout.Context{Constraints: layout.Exact(image.Pt(300, 533))}).Ssp(16); got != 16 {
		t.Errorf("got %v", got)
	}
}
