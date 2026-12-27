package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

	"github.com/bodenberg/appdimens-go"
	"github.com/bodenberg/appdimens-go/custom"
)

// This file is all that an application with Fyne needs: sizes that follow the window, and a theme that uses them.

// uiScale is how the gallery itself grows: slowly, because a desktop window shows more and not only larger things.
var uiScale = custom.Must(custom.New("gallery", custom.Reference(360, 640), custom.Power(0.25), custom.Clamp(1, 1.4)))

// sizedTheme is the theme of Fyne with its sizes through AppDimens. Every widget inside follows it.
type sizedTheme struct {
	fyne.Theme
	sizes *custom.Resolved
}

func (t *sizedTheme) Size(name fyne.ThemeSizeName) float32 {
	size := t.Theme.Size(name)
	switch name {
	case theme.SizeNameSeparatorThickness, theme.SizeNameInputBorder:
		return size // a thin line stays thin
	case theme.SizeNameText, theme.SizeNameCaptionText, theme.SizeNameHeadingText, theme.SizeNameSubHeadingText:
		return t.sizes.Sp(size)
	}
	return t.sizes.Dp(size)
}

// responsive is a layout that tells when the window changes, before it places its only object.
type responsive struct {
	d        *appdimens.Dimens
	theme    *sizedTheme
	override *container.ThemeOverride
	// fontScale is what the user chose. Fyne does not tell the one of the system.
	fontScale float32
	// changed must write the new sizes and then refresh the override, which gives them to every widget.
	changed func()
}

func newResponsive(changed func()) *responsive {
	r := &responsive{d: appdimens.New(appdimens.Metrics{Width: 360, Height: 640}), fontScale: 1, changed: changed}
	r.theme = &sizedTheme{Theme: theme.DefaultTheme(), sizes: uiScale.Resolve(r.d.Metrics())}
	return r
}

// wrap gives the content of the window, whose theme follows it.
func (r *responsive) wrap(content fyne.CanvasObject) fyne.CanvasObject {
	r.override = container.NewThemeOverride(content, r.theme)
	return container.New(r, r.override)
}

// MinSize lets the window be as small as a phone. The content has its own scroll.
func (r *responsive) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(300, 300) }

// Layout runs when the window opens, when it changes its size and when it rotates.
func (r *responsive) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	r.update(size)
	for _, o := range objects {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(size)
	}
}

func (r *responsive) update(size fyne.Size) {
	m := appdimens.Metrics{Width: size.Width, Height: size.Height, FontScale: r.fontScale, Device: appdimens.Desktop}
	if c := fyne.CurrentApp().Driver().CanvasForObject(r.override); c != nil {
		m.Density = c.Scale()
	}
	if fyne.CurrentDevice().IsMobile() {
		m.Device = appdimens.AutoDevice
	}
	if r.d.Update(m) {
		r.theme.sizes = uiScale.Resolve(m)
		r.changed()
	}
}
