// Command tour prints everything the library does, in the terminal:
//
//	go run ./examples/tour
//
// For the same in a window, see examples/gallery.
package main

import (
	"fmt"
	"log"

	"github.com/bodenberg/appdimens-go"
	"github.com/bodenberg/appdimens-go/custom"
	"github.com/bodenberg/appdimens-go/examples/design"
)

func main() {
	var screens []*appdimens.Dimens
	fmt.Printf("%-26s", "16 becomes")
	for _, s := range design.Screens() {
		screens = append(screens, appdimens.New(s.Metrics))
		fmt.Printf("%10s", s.Name)
	}
	fmt.Println()

	title := func(text string) { fmt.Printf("\n%s\n", text) }
	row := func(name string, value func(*appdimens.Dimens) float32) {
		fmt.Printf("  %-24.24s", name)
		for _, d := range screens {
			fmt.Printf("%10.2f", value(d))
		}
		fmt.Println()
	}
	// with gives the same screen with something changed.
	with := func(d *appdimens.Dimens, change func(*appdimens.Metrics)) *appdimens.Dimens {
		m := d.Metrics()
		change(&m)
		return appdimens.New(m)
	}

	title("Strategies")
	for _, s := range appdimens.Strategies() {
		token := appdimens.Token{Strategy: s}
		row(fmt.Sprintf("%v (%v)", token, s), func(d *appdimens.Dimens) float32 { return d.Resolve(16, token) })
	}

	title("Axis, inverters and flags")
	for _, name := range []string{"hdp", "wdp", "hdpLw", "sdpPh", "sdpa", "asdpPhia"} {
		token := appdimens.MustToken(name)
		row(name, func(d *appdimens.Dimens) float32 { return d.Resolve(16, token) })
	}

	title("Rotated")
	rotated := func(m *appdimens.Metrics) { m.Width, m.Height = m.Height, m.Width }
	row("wdp", func(d *appdimens.Dimens) float32 { return with(d, rotated).Wdp(16) })
	row("Rotate(16, 8)", func(d *appdimens.Dimens) float32 { return appdimens.Rotate[float32](with(d, rotated), 16, 8) })

	title("Text with the font scale at 1.3")
	large := func(m *appdimens.Metrics) { m.FontScale = 1.3 }
	row("ssp (follows it)", func(d *appdimens.Dimens) float32 { return with(d, large).Ssp(16) })
	row("sem (ignores it)", func(d *appdimens.Dimens) float32 { return with(d, large).Sem(16) })

	title("Sharing the screen (the flag i keeps 16)")
	shared := func(m *appdimens.Metrics) { m.MultiWindow = true }
	row("sdp", func(d *appdimens.Dimens) float32 { return with(d, shared).Sdp(16) })
	keep := appdimens.MustToken("sdpi")
	row("sdpi", func(d *appdimens.Dimens) float32 { return with(d, shared).Resolve(16, keep) })

	title("Pixels, percentages and physical units")
	row("SdpPx", func(d *appdimens.Dimens) float32 { return d.SdpPx(16) })
	row("50% of the width", func(d *appdimens.Dimens) float32 { return d.SpaceW(50) })
	row("10 mm", func(d *appdimens.Dimens) float32 { return d.MM(10) })
	row("10 mm in pixels", func(d *appdimens.Dimens) float32 { return d.ToPx(10, appdimens.UnitMM) })
	row("radius of a 1 in circle", func(d *appdimens.Dimens) float32 { return d.Radius(1, appdimens.UnitInch) })

	title("Choosing a value")
	row("Mode(16, TV, 24)", func(d *appdimens.Dimens) float32 { return appdimens.Mode[float32](d, 16, appdimens.TV, 24) })
	type from = appdimens.From[float32]
	row("columns by width", func(d *appdimens.Dimens) float32 {
		return appdimens.Qualify(d, 1, appdimens.Width, from{Min: 600, Value: 2}, from{Min: 1200, Value: 4})
	})

	title("Resize: the largest text that fits in 60% of the width")
	row("12 to 48, step 0.5", func(d *appdimens.Dimens) float32 {
		measure := func(size float32) (width, height float32) { return size * 0.55 * 16, size * 1.2 }
		return appdimens.NewResizeRange(12, 48, 0.5).FitBox(d.SpaceW(60), d.Sdp(64), measure)
	})

	title("Custom strategies, from code and from a formula")
	for _, s := range []*custom.Strategy{
		custom.Must(custom.New("settings", custom.Reference(360, 640), custom.Power(0.8), custom.Clamp(0.85, 1.6))),
		custom.Must(custom.New("function", custom.FactorFunc(func(_ float32, m appdimens.Metrics) float32 {
			return min(max(m.Width/360, 0.85), 1.8)
		}))),
		custom.Must(custom.New("formula", custom.Formula("base * pow(sw / 360, 0.8)"))),
	} {
		row(s.ID(), func(d *appdimens.Dimens) float32 { return d.Cdp(16, s) })
	}

	title("Custom strategies, from JSON (examples/design/strategies.json) and presets")
	var set custom.Set
	if err := set.Load(design.JSON); err != nil {
		log.Fatal(err)
	}
	for _, s := range append(set.All(), custom.BuiltIn()...) {
		row(s.ID(), func(d *appdimens.Dimens) float32 { return d.Cdp(16, s) })
	}

	title("Why the default one gives that")
	for _, d := range screens {
		fmt.Println(" ", set.Default().Resolve(d.Metrics()))
	}
}
