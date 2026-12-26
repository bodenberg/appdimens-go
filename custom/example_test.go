package custom_test

import (
	"fmt"

	"github.com/bodenberg/appdimens-go"
	"github.com/bodenberg/appdimens-go/custom"
)

func Example() {
	brand := custom.Must(custom.New("brand",
		custom.Reference(360, 640),
		custom.Power(0.8),
		custom.Clamp(0.85, 1.6),
		custom.MaxFontScale(1.3),
		custom.Rule("desktop", custom.Match{Devices: []appdimens.Device{appdimens.Desktop}}, custom.Logarithmic(0.4)),
	))

	d := appdimens.New(appdimens.Metrics{Width: 1280, Height: 800, Device: appdimens.Desktop})
	fmt.Printf("%.2f\n", d.Cdp(16, brand))

	// For many values, resolve once per window. Each value is then one multiplication.
	sizes := brand.Resolve(d.Metrics())
	fmt.Printf("%.2f %.2f\n", sizes.Dp(16), sizes.Sp(24))
	fmt.Println(sizes)
	// Output:
	// 21.11
	// 21.11 31.67
	// [brand] desktop smallestWidth=800 / 360 -> logarithmic(k=0.4) = 1.3194032, at least 0.85, at most 1.6 => factor 1.3194032, rules: desktop
}

func ExampleFormula() {
	hud := custom.Must(custom.New("hud", custom.Formula("tv ? base * 1.5 : base * clamp(shortSide / 360, 0.8, 1.6)")))
	d := appdimens.New(appdimens.Metrics{Width: 411, Height: 914})
	fmt.Printf("%.2f\n", d.Cdp(16, hud))
	// Output: 18.27
}

func ExampleFactorFunc() {
	product := custom.Must(custom.New("product",
		custom.FactorFunc(func(_ float32, m appdimens.Metrics) float32 { return min(m.Width/360, 1.8) }),
	))
	d := appdimens.New(appdimens.Metrics{Width: 800, Height: 1280})
	fmt.Println(d.Cdp(10, product))
	// Output: 18
}

func ExampleSet() {
	var set custom.Set
	err := set.Load([]byte(`{
		"version": 1,
		"default": "brand",
		"strategies": [
			{ "id": "brand", "curve": { "type": "power", "exponent": 0.8 }, "clamp": { "max": 1.6 } },
			{ "id": "touch", "extends": "brand", "valueClamp": { "min": 44 } }
		]
	}`))
	if err != nil {
		fmt.Println(err)
		return
	}
	d := appdimens.New(appdimens.Metrics{Width: 800, Height: 1280})
	fmt.Println(d.Csp(20, set.Default()))
	if touch, ok := set.Get("touch"); ok {
		fmt.Println(d.Cdp(24, touch))
	}
	// Output:
	// 32
	// 44
}
