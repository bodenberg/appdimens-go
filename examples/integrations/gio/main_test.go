package main

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestAResizeChangesTheSizes(t *testing.T) {
	u := newUI()
	frame := func(width, height int) float32 {
		gtx := layout.Context{
			Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 2, PxPerSp: 3},
			Constraints: layout.Exact(image.Pt(width, height)),
		}
		if size := u.layout(gtx).Size; size != image.Pt(width, height) {
			t.Errorf("it drew %v in %d × %d", size, width, height)
		}
		return u.d.Asdp(16)
	}
	if got := frame(600, 1066); got != 16 {
		t.Errorf("got %v in the reference window", got)
	}
	if got := frame(900, 1600); got != 24 {
		t.Errorf("got %v in a larger window", got)
	}
	if got := u.d.Window(); got.FontScale != 1.5 || got.Density != 2 || got.Width != 450 {
		t.Errorf("%+v", got)
	}
}
