// Command ebitengine shows AppDimens in a game: the interface is drawn in physical pixels, so that it stays sharp.
package main

import (
	"bytes"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/bodenberg/appdimens-go"
)

type game struct {
	d    *appdimens.Dimens
	font *text.GoTextFaceSource
	life float32
}

func newGame() (*game, error) {
	font, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	return &game{d: appdimens.New(appdimens.Metrics{}), font: font, life: 0.7}, err
}

func (g *game) Update() error { return nil }

// layoutFor receives the window in logical pixels and returns the size of the screen of the game in physical ones.
func (g *game) layoutFor(width, height, scale float64) (float64, float64) {
	g.d.Update(appdimens.Metrics{
		Width: float32(width), Height: float32(height), Density: float32(scale), Device: appdimens.Desktop,
	})
	return width * scale, height * scale
}

// LayoutF is what Ebitengine calls when the window changes.
func (g *game) LayoutF(width, height float64) (float64, float64) {
	return g.layoutFor(width, height, ebiten.Monitor().DeviceScaleFactor())
}

// Layout is here for the interface of Ebitengine, which calls LayoutF instead.
func (g *game) Layout(width, height int) (int, int) { return width, height }

func (g *game) Draw(screen *ebiten.Image) {
	// "Fit" is a good choice for games: nothing leaves the screen. The names ending in Px give physical pixels.
	d := g.d
	margin, width, height := d.FtsdpPx(16), d.FtsdpPx(160), d.FtsdpPx(14)

	g.write(screen, "AppDimens with Ebitengine", margin, margin, d.FtsspPx(18))
	top := margin + d.FtsspPx(18)*1.5
	vector.FillRect(screen, margin, top, width, height, color.Gray{70}, false)
	vector.FillRect(screen, margin, top, width*g.life, height, color.RGBA{21, 128, 61, 255}, false)

	// A button for the thumb, in the corner.
	radius := d.FtsdpPx(32)
	size := screen.Bounds().Size()
	vector.FillCircle(screen, float32(size.X)-margin-radius, float32(size.Y)-margin-radius, radius, color.RGBA{29, 78, 216, 255}, true)
}

func (g *game) write(screen *ebiten.Image, words string, x, y, size float32) {
	options := &text.DrawOptions{}
	options.GeoM.Translate(float64(x), float64(y))
	text.Draw(screen, words, &text.GoTextFace{Source: g.font, Size: float64(size)}, options)
}

func main() {
	g, err := newGame()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowTitle("AppDimens with Ebitengine")
	ebiten.SetWindowSize(960, 540)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
