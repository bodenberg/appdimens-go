// Package giodimens makes AppDimens follow a window of Gio by itself: its size, its scale and the font size of the user.
//
//	type ui struct {
//		sizes giodimens.Window
//	}
//
//	func (u *ui) layout(gtx layout.Context) layout.Dimensions {
//		d := u.sizes.Frame(gtx)
//		return layout.UniformInset(unit.Dp(d.Asdp(16))).Layout(gtx, …)
//	}
//
// Gio applies the font size of the user to unit.Sp by itself, so give it the names ending in em: unit.Sp(d.Asem(14)).
package giodimens

import (
	"runtime"

	"gioui.org/layout"

	"github.com/bodenberg/appdimens-go"
)

// Window has the sizes of one window. The zero value is ready. Keep one per window.
type Window struct {
	d *appdimens.Dimens
}

// Frame reads the window and returns its sizes. Call it at the start of each frame, with the context of
// app.NewContext, before anything makes the constraints smaller. It is cheap when nothing changed.
func (w *Window) Frame(gtx layout.Context) *appdimens.Dimens {
	m := Metrics(gtx)
	if w.d == nil {
		w.d = appdimens.New(m)
	} else {
		w.d.Update(m)
	}
	return w.d
}

// Metrics returns what the context says about the window. Change it, for example its Device, and pass it to
// [appdimens.Dimens.Update] when Frame is not enough.
func Metrics(gtx layout.Context) appdimens.Metrics {
	m := appdimens.FromPixels(gtx.Constraints.Max.X, gtx.Constraints.Max.Y, gtx.Metric.PxPerDp)
	if gtx.Metric.PxPerDp > 0 {
		m.FontScale = gtx.Metric.PxPerSp / gtx.Metric.PxPerDp
	}
	switch runtime.GOOS {
	case "android", "ios", "js": // the size tells a phone from a tablet
	default:
		m.Device = appdimens.Desktop
	}
	return m
}
