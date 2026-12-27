// Package design has the sizes that the examples share: a JSON document that every AppDimens library reads, and a few
// screens to try them on.
package design

import (
	_ "embed"

	"github.com/bodenberg/appdimens-go"
)

// JSON is a document of custom strategies.
//
//go:embed strategies.json
var JSON []byte

// Screen is a device to simulate.
type Screen struct {
	Name    string
	Metrics appdimens.Metrics
}

// Screens returns one screen of each kind.
func Screens() []Screen {
	return []Screen{
		{"Phone", appdimens.Metrics{Width: 411, Height: 914, Density: 2.625, PPI: 420, Device: appdimens.Phone}},
		{"Foldable", appdimens.Metrics{Width: 700, Height: 840, Density: 2.5, PPI: 380, Device: appdimens.Tablet}},
		{"Tablet", appdimens.Metrics{Width: 800, Height: 1280, Density: 2, PPI: 320, Device: appdimens.Tablet}},
		{"Desktop", appdimens.Metrics{Width: 1920, Height: 1080, Density: 1, PPI: 92, Device: appdimens.Desktop}},
		{"TV", appdimens.Metrics{Width: 960, Height: 540, Density: 4, PPI: 80, Device: appdimens.TV}},
		{"Watch", appdimens.Metrics{Width: 192, Height: 192, Density: 2, PPI: 320, Device: appdimens.Watch}},
	}
}
