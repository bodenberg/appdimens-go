// Command gio shows AppDimens with Gio: the sizes follow the window by themselves.
package main

import (
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/bodenberg/appdimens-go/giodimens"
)

type ui struct {
	sizes  giodimens.Window
	theme  *material.Theme
	button widget.Clickable
	clicks int
}

func newUI() *ui {
	return &ui{theme: material.NewTheme()}
}

func (u *ui) layout(gtx layout.Context) layout.Dimensions {
	d := u.sizes.Frame(gtx) // the sizes of this window, whatever it is now
	if u.button.Clicked(gtx) {
		u.clicks++
	}

	// Gio multiplies unit.Sp by the font scale of the user, so it takes the names that end in em. With the ones that end
	// in sp the scale would count twice.
	text := func(size float32) unit.Sp { return unit.Sp(d.Asem(size)) }
	gap := unit.Dp(d.Asdp(16))

	return layout.UniformInset(gap).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(material.Label(u.theme, text(24), "AppDimens with Gio").Layout),
			layout.Rigid(layout.Spacer{Height: gap}.Layout),
			layout.Rigid(material.Label(u.theme, text(14), "Change the size of the window.").Layout),
			layout.Rigid(layout.Spacer{Height: gap}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				b := material.Button(u.theme, &u.button, "Count")
				if u.clicks > 0 {
					b.Text = "Counted"
				}
				b.TextSize = text(16)
				b.CornerRadius = unit.Dp(d.Asdp(12))
				b.Inset = layout.UniformInset(unit.Dp(d.Asdp(12)))
				return b.Layout(gtx)
			}),
		)
	})
}

func run(w *app.Window) error {
	u, ops := newUI(), new(op.Ops)
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(ops, e)
			u.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("AppDimens with Gio"), app.Size(411, 640))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}
