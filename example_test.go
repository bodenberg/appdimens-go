package appdimens_test

import (
	"fmt"

	"github.com/bodenberg/appdimens-go"
)

func Example() {
	d := appdimens.New(appdimens.Metrics{Width: 411, Height: 914, Density: 2.625, FontScale: 1.2})

	fmt.Printf("%.2f\n", d.Sdp(16))   // spacing that follows the smallest side
	fmt.Printf("%.2f\n", d.Ssp(14))   // text, follows the font scale of the user
	fmt.Printf("%.2f\n", d.Asdp(16))  // "auto": linear on phones, gentle on large screens
	fmt.Printf("%.2f\n", d.SdpPx(16)) // physical pixels
	// Output:
	// 21.92
	// 23.02
	// 21.92
	// 57.54
}

func ExampleDimens_Update() {
	d := appdimens.New(appdimens.Metrics{Width: 360, Height: 800})
	fmt.Println(d.Sdp(10), d.Wdp(10))

	// On a resize or rotation. True means that the layout must run again.
	m := d.Metrics()
	m.Width, m.Height = 800, 360
	fmt.Println(d.Update(m))
	fmt.Printf("%v %.2f\n", d.Sdp(10), d.Wdp(10)) // the smallest side is the same, and the width is not
	// Output:
	// 12 12
	// true
	// 12 26.67
}

func ExampleMustToken() {
	// The height in portrait, the width in landscape, corrected by the aspect ratio.
	hero := appdimens.MustToken("hdpaLw")

	d := appdimens.New(appdimens.Metrics{Width: 914, Height: 411})
	fmt.Printf("%.1f\n", d.Resolve(100, hero))
	// Output: 341.1
}

func ExampleDimens_Dimen() {
	d := appdimens.New(appdimens.Metrics{Width: 600, Height: 1024})
	for _, text := range []string{"16sdp", "50 vw", "16 bananas"} {
		size, err := d.Dimen(text)
		fmt.Println(size, err == nil)
	}
	// Output:
	// 32 true
	// 300 true
	// 0 false
}

func ExampleResizeRange_FitBox() {
	d := appdimens.New(appdimens.Metrics{Width: 411, Height: 914})
	sizes := appdimens.NewResizeRange(d.Ssp(12), d.Ssp(40), 0.5)

	// Any function that measures the text does. This one is a stand-in for the one of your toolkit.
	measure := func(size float32) (width, height float32) { return size * 0.55 * 12, size * 1.2 }
	fmt.Printf("%.2f\n", sizes.FitBox(200, 60, measure))
	// Output: 29.94
}

func ExampleRotate() {
	d := appdimens.New(appdimens.Metrics{Width: 1280, Height: 800})
	fmt.Println(appdimens.Rotate(d, "tall", "wide"))
	fmt.Println(appdimens.Mode(d, "touch", appdimens.TV, "remote"))
	type from = appdimens.From[int]
	fmt.Println(appdimens.Qualify(d, 1, appdimens.Width, from{Min: 600, Value: 2}, from{Min: 1200, Value: 4}), "columns")
	// Output:
	// wide
	// touch
	// 4 columns
}
