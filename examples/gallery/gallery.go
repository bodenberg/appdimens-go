package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/bodenberg/appdimens-go"
	"github.com/bodenberg/appdimens-go/custom"
	"github.com/bodenberg/appdimens-go/examples/design"
	"github.com/bodenberg/appdimens-go/fynedimens"
)

const ownWindow = "This window"

type gallery struct {
	root     fyne.CanvasObject
	window   *fynedimens.Window
	tabs     *container.AppTabs
	controls *container.Scroll
	screen   *widget.Select

	// What the controls choose.
	simulated     *appdimens.Metrics // nil for the window of the application
	width, height *number
	value, font   *number
	multiWindow   *widget.Check

	set   custom.Set
	shown []func(*appdimens.Dimens) // what each tab updates
}

func newGallery() *gallery {
	g := &gallery{}
	g.window = newWindow(g.write)
	if err := g.set.Load(design.JSON); err != nil {
		panic(err) // the document is part of the program, and a test reads it
	}

	g.value = newNumber("Value", 1, 100, 1, 16, g.refresh)
	g.font = newNumber("Font scale", 0.8, 2, 0.05, 1, func() {
		g.window.FontScale = g.font.get()
		g.refresh()
	})
	g.width = newNumber("Width", 100, 2600, 1, 411, g.resizeScreen)
	g.height = newNumber("Height", 100, 2600, 1, 914, g.resizeScreen)
	g.multiWindow = widget.NewCheck("Shares the screen", func(bool) { g.refresh() })
	names := []string{ownWindow}
	for _, s := range design.Screens() {
		names = append(names, s.Name)
	}
	g.screen = widget.NewSelect(names, g.choose)
	rotate := widget.NewButton("Rotate", func() {
		if m := g.simulated; m != nil {
			m.Width, m.Height = m.Height, m.Width
			g.showScreen()
		}
	})

	g.tabs = container.NewAppTabs(
		g.tab("Layout", g.layoutTab), g.tab("Strategies", g.strategiesTab), g.tab("Custom", g.customTab),
		g.tab("Resize", g.resizeTab), g.tab("Units", g.unitsTab), g.tab("Text", g.textTab),
	)
	g.tabs.OnSelected = func(*container.TabItem) { g.refresh() }

	g.controls = container.NewVScroll(container.NewVBox(
		container.NewBorder(nil, nil, widget.NewLabel("Screen"), rotate, g.screen),
		g.width.row, g.height.row, g.value.row, g.font.row, g.multiWindow,
	))
	content := container.New(&twoParts{g.window.Dimens}, g.controls, g.tabs)
	g.root = g.window.Wrap(content)
	g.screen.SetSelected(ownWindow)
	return g
}

// twoParts places the controls above the tabs, or beside them when the window is wide enough.
type twoParts struct{ d *appdimens.Dimens }

func (*twoParts) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (l *twoParts) Layout(parts []fyne.CanvasObject, size fyne.Size) {
	d := l.d
	controls, tabs := parts[0], parts[1]
	gap := uiScale.Resolve(d.Metrics()).Dp(8)
	place := func(o fyne.CanvasObject, x, y, w, h float32) {
		o.Move(fyne.NewPos(x+gap, y+gap))
		o.Resize(fyne.NewSize(w-2*gap, h-2*gap))
	}
	beside := appdimens.Qualify(d, false, appdimens.Width, appdimens.From[bool]{Min: 720, Value: true})
	if beside {
		w := min(max(d.SpaceW(30), 280), 420)
		place(controls, 0, 0, w, size.Height)
		place(tabs, w, 0, size.Width-w, size.Height)
		return
	}
	h := appdimens.Rotate(d, d.SpaceH(36), d.SpaceH(45))
	place(controls, 0, 0, size.Width, h)
	place(tabs, 0, h, size.Width, size.Height-h)
}

func (g *gallery) choose(name string) {
	g.simulated = nil
	for _, s := range design.Screens() {
		if s.Name == name {
			g.simulated = &s.Metrics
		}
	}
	g.showScreen()
}

// showScreen puts the numbers of the screen in the controls.
func (g *gallery) showScreen() {
	if g.simulated == nil {
		g.width.row.Hide()
		g.height.row.Hide()
	} else {
		w, h := g.simulated.Width, g.simulated.Height
		g.width.row.Show()
		g.height.row.Show()
		g.width.set(w)
		g.height.set(h)
	}
	g.refresh()
}

func (g *gallery) resizeScreen() {
	if g.simulated != nil {
		g.simulated.Width, g.simulated.Height = g.width.get(), g.height.get()
		g.refresh()
	}
}

// studied gives the sizes of the screen chosen in the controls.
func (g *gallery) studied() *appdimens.Dimens {
	m := g.window.Metrics()
	if g.simulated != nil {
		m = *g.simulated
	}
	m.FontScale, m.MultiWindow = g.font.get(), g.multiWindow.Checked
	return appdimens.New(m)
}

// refresh writes the tab in view again, after a change in the controls.
func (g *gallery) refresh() {
	if g.root != nil { // while the controls are being made there is nothing to write yet
		g.window.Refresh()
	}
}

// write puts the numbers in the tab in view.
func (g *gallery) write() { g.shown[g.tabs.SelectedIndex()](g.studied()) }

// tab makes a tab with a title and a description of the screen above its content.
func (g *gallery) tab(name string, make func() (title string, content fyne.CanvasObject, show func(*appdimens.Dimens))) *container.TabItem {
	title, content, show := make()
	about := paragraph("")
	g.shown = append(g.shown, func(d *appdimens.Dimens) {
		about.SetText(describe(d))
		show(d)
	})
	heading := widget.NewRichText(&widget.TextSegment{Text: title, Style: widget.RichTextStyleHeading})
	heading.Wrapping = fyne.TextWrapWord
	return container.NewTabItem(name, container.NewVScroll(container.NewVBox(heading, about, content)))
}

func describe(d *appdimens.Dimens) string {
	m := d.Window()
	return fmt.Sprintf("%.0f × %.0f dp, smallest side %.0f, density %.3g, %v, %v, font scale %.2f",
		m.Width, m.Height, m.SmallestWidth, m.Density, m.Device, m.Orientation, m.FontScale)
}

func paragraph(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

func monospace(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
}

// number is a slider with its name and its value.
type number struct {
	row    *fyne.Container
	slider *widget.Slider
}

func newNumber(name string, lowest, highest, step, start float32, changed func()) *number {
	n := &number{slider: widget.NewSlider(float64(lowest), float64(highest))}
	text := widget.NewLabel("")
	show := func() { text.SetText(fmt.Sprintf("%s %.4g", name, n.get())) }
	n.slider.Step = float64(step)
	n.slider.Value = float64(start)
	n.slider.OnChanged = func(float64) {
		show()
		changed()
	}
	show()
	n.row = container.NewBorder(nil, nil, container.New(fixedWidth(130), text), nil, n.slider)
	return n
}

func (n *number) get() float32  { return float32(n.slider.Value) }
func (n *number) set(v float32) { n.slider.SetValue(float64(v)) }

// fixedWidth keeps its object at least this wide, in the scale of the gallery, so that sliders are aligned.
type fixedWidth float32

func (w fixedWidth) MinSize(objects []fyne.CanvasObject) fyne.Size {
	size := objects[0].MinSize()
	return fyne.NewSize(max(size.Width, float32(w)), size.Height)
}

func (w fixedWidth) Layout(objects []fyne.CanvasObject, size fyne.Size) { objects[0].Resize(size) }
