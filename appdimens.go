// Package appdimens turns one design number into the right size for each window.
//
// It works with Fyne, Gio, Ebitengine or any other toolkit: you tell it the size of the window, and it gives numbers
// back. It has no dependencies and no global state.
//
//	d := appdimens.New(appdimens.Metrics{Width: 411, Height: 914, Density: 2.625})
//	d.Sdp(16)   // 21.92: spacing that follows the smallest side
//	d.Ssp(14)   // text, follows the font scale of the user
//	d.Asdp(16)  // "auto": linear on phones, gentle on large screens
//	d.SdpPx(16) // 57.54 physical pixels
//
// # Names
//
// The names are the ones of the whole AppDimens family, with a capital letter: a strategy, an axis and a kind.
//
//	strategy  none scaled, A auto, P percent, Pw power, F fluid, I interpolated, Log logarithmic,
//	          Dg diagonal, Pr perimeter, Ft fit, Fl fill, D density
//	axis      s smallest side, h height, w width
//	kind      dp layout, sp text that follows the font scale, em text that ignores it
//
// A final Px gives physical pixels. The flags a (aspect ratio) and i (ignore multi-window) and the inverters Ph, Lh, Pw
// and Lw exist as a [Token]:
//
//	var hero = appdimens.MustToken("hdpaLw") // height, but width in landscape, corrected by the aspect ratio
//	d.Resolve(200, hero)
//
// The package [github.com/bodenberg/appdimens-go/custom] adds strategies of your own, from code, formulas or JSON.
package appdimens

//go:generate go run ./internal/names
