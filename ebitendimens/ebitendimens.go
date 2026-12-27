// Package ebitendimens makes AppDimens follow the window of a game of Ebitengine by itself: its size, its rotation and
// the scale of the monitor. Embed [Screen] in the game:
//
//	type game struct {
//		ebitendimens.Screen
//	}
//
//	func (g *game) Update() error { return nil }
//
//	func (g *game) Draw(screen *ebiten.Image) {
//		margin := g.Sizes.FtsdpPx(16)
//	}
//
// The screen of the game then has the physical pixels of the window, so text and lines stay sharp. Draw with the names
// ending in Px.
package ebitendimens

import (
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bodenberg/appdimens-go"
)

// Screen gives a game its Layout. The zero value is ready.
type Screen struct {
	// Sizes of the window. Ebitengine calls the layout before the first Update of the game, so they are always filled.
	Sizes appdimens.Dimens
	// Device where the game runs. Without it: a desktop, or by size on phones and in the browser.
	Device appdimens.Device
	// FontScale is the text size chosen in the options of the game. Without it: 1.
	FontScale float32
}

var _ ebiten.LayoutFer = (*Screen)(nil)

// LayoutF is called by Ebitengine in each frame, with the window in logical pixels.
func (s *Screen) LayoutF(width, height float64) (float64, float64) {
	return s.layout(width, height, ebiten.Monitor().DeviceScaleFactor())
}

func (s *Screen) layout(width, height, scale float64) (float64, float64) {
	s.Sizes.Update(appdimens.Metrics{
		Width: float32(width), Height: float32(height), Density: float32(scale),
		FontScale: s.FontScale, Device: s.device(),
	})
	return width * scale, height * scale
}

// Layout completes ebiten.Game. Ebitengine calls LayoutF instead.
func (s *Screen) Layout(width, height int) (int, int) { return width, height }

func (s *Screen) device() appdimens.Device {
	if s.Device == appdimens.AutoDevice {
		switch runtime.GOOS {
		case "android", "ios", "js":
		default:
			return appdimens.Desktop
		}
	}
	return s.Device
}
