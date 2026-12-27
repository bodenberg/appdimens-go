package ebitendimens

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bodenberg/appdimens-go"
)

type game struct{ Screen }

func (g *game) Update() error      { return nil }
func (g *game) Draw(*ebiten.Image) {}

var (
	_ ebiten.Game      = (*game)(nil)
	_ ebiten.LayoutFer = (*game)(nil)
)

func TestItFollowsTheWindow(t *testing.T) {
	g := new(game)
	for _, step := range []struct {
		name                 string
		width, height, scale float64
		dp, px               float32
	}{
		{"reference", 300, 533, 1, 16, 16},
		{"larger", 600, 1066, 1, 32, 32},
		{"rotated", 1066, 600, 1, 32, 32},
		{"on another monitor", 1066, 600, 2, 32, 64},
	} {
		if w, h := g.layout(step.width, step.height, step.scale); w != step.width*step.scale || h != step.height*step.scale {
			t.Errorf("%s: the screen is %v × %v", step.name, w, h)
		}
		if dp, px := g.Sizes.Sdp(16), g.Sizes.SdpPx(16); dp != step.dp || px != step.px {
			t.Errorf("%s: 16 is %v and %v px, want %v and %v", step.name, dp, px, step.dp, step.px)
		}
	}
	g.FontScale, g.Device = 1.5, appdimens.TV
	g.layout(300, 533, 1)
	if got := g.Sizes.Window(); g.Sizes.Ssp(16) != 24 || got.Device != appdimens.TV {
		t.Errorf("%+v", got)
	}
}
