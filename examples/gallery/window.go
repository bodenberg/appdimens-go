package main

import (
	"fyne.io/fyne/v2"

	"github.com/bodenberg/appdimens-go/custom"
	"github.com/bodenberg/appdimens-go/fynedimens"
)

// uiScale is how the gallery itself grows: slowly, because a desktop window shows more and not only larger things.
var uiScale = custom.Must(custom.New("gallery", custom.Reference(360, 640), custom.Power(0.25), custom.Clamp(1, 1.4)))

// newWindow follows the window of the gallery, with a theme that uses uiScale. changed must write the new sizes.
func newWindow(changed func()) *fynedimens.Window {
	w := fynedimens.New()
	w.Changed = changed
	w.Min = fyne.NewSize(300, 300) // as small as a phone: the content has its own scroll
	w.Scale = func(size float32, text bool) float32 {
		if text {
			return w.Csp(size, uiScale)
		}
		return w.Cdp(size, uiScale)
	}
	return w
}
