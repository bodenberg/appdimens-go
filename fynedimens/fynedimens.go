// Package fynedimens makes AppDimens follow a window of Fyne by itself: its size, its rotation and its scale.
//
//	sizes := fynedimens.New()
//	sizes.Changed = func() { title.TextSize = sizes.Assp(24) }
//	window.SetContent(sizes.Wrap(content))
//
// Everything inside also gets a theme. With [Window.Scale] its sizes follow the window too, and with them every widget.
package fynedimens

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

	"github.com/bodenberg/appdimens-go"
)

// Window has the sizes of one window. Make it with [New], and keep one per window.
type Window struct {
	*appdimens.Dimens
	// Changed runs when the window is different, before it is drawn, and once when it opens. Write the new sizes in it.
	// The widgets are refreshed after it.
	Changed func()
	// FontScale is the text size that the user chose. Fyne does not tell the one of the system. Default: 1.
	// Call [Window.Refresh] after a change.
	FontScale float32
	// Scale gives the size of a value of the theme, such as the text or the padding. text tells which ones are of text.
	// Without it, only FontScale changes the theme. Thin lines stay thin.
	Scale func(size float32, text bool) float32

	// Min is the smallest size of the window. Default: the one that the content has when it is wrapped. It does not grow
	// with the sizes, because the window would grow with it, and then the sizes again.
	Min fyne.Size

	override *container.ThemeOverride
}

// New returns the sizes of a window that is not open yet: until then they are for 360 × 640.
func New() *Window {
	return &Window{Dimens: appdimens.New(appdimens.Metrics{Width: 360, Height: 640}), FontScale: 1}
}

// Wrap returns the object to give to SetContent. It has the size of the window and content fills it.
func (w *Window) Wrap(content fyne.CanvasObject) fyne.CanvasObject {
	w.override = container.NewThemeOverride(content, sized{w})
	if w.Min.IsZero() {
		w.Min = w.override.MinSize()
	}
	return container.New(follower{w}, w.override)
}

// Refresh computes and draws everything again, after a change of FontScale, of Scale or of what Changed writes.
func (w *Window) Refresh() {
	if w.override != nil {
		w.Update(w.read(w.override.Size()))
		w.changed()
	}
}

// Size returns a size of the theme in this window.
func (w *Window) Size(name fyne.ThemeSizeName) float32 { return sized{w}.Size(name) }

func (w *Window) read(size fyne.Size) appdimens.Metrics {
	if size.Width <= 0 || size.Height <= 0 { // not open yet
		m := w.Metrics()
		m.FontScale = w.FontScale
		return m
	}
	m := appdimens.Metrics{Width: size.Width, Height: size.Height, FontScale: w.FontScale, Device: appdimens.Desktop}
	if c := fyne.CurrentApp().Driver().CanvasForObject(w.override); c != nil {
		m.Density = c.Scale()
	}
	if fyne.CurrentDevice().IsMobile() {
		m.Device = appdimens.AutoDevice // the size tells a phone from a tablet
	}
	return m
}

func (w *Window) changed() {
	if w.Changed != nil {
		w.Changed()
	}
	w.override.Refresh() // gives the new theme to every widget and places everything again
}

// follower is the layout around the content. Fyne has no resize event, but it places the outermost object again when the
// window opens, when it changes its size and when it rotates.
type follower struct{ w *Window }

func (f follower) MinSize([]fyne.CanvasObject) fyne.Size { return f.w.Min }

func (f follower) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if f.w.Update(f.w.read(size)) {
		f.w.changed()
	}
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(size)
}

// sized is the theme of the app with other sizes.
type sized struct{ w *Window }

func base() fyne.Theme { return fyne.CurrentApp().Settings().Theme() }

func (sized) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color { return base().Color(n, v) }
func (sized) Font(style fyne.TextStyle) fyne.Resource                      { return base().Font(style) }
func (sized) Icon(name fyne.ThemeIconName) fyne.Resource                   { return base().Icon(name) }

func (t sized) Size(name fyne.ThemeSizeName) float32 {
	size, text := base().Size(name), false
	switch name {
	case theme.SizeNameSeparatorThickness, theme.SizeNameInputBorder:
		return size
	case theme.SizeNameText, theme.SizeNameCaptionText, theme.SizeNameHeadingText, theme.SizeNameSubHeadingText:
		text = true
	}
	if t.w.Scale != nil {
		return t.w.Scale(size, text)
	}
	if text {
		size *= t.w.Window().FontScale
	}
	return size
}
