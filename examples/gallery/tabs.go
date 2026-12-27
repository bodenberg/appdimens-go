package main

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/bodenberg/appdimens-go"
	"github.com/bodenberg/appdimens-go/custom"
	"github.com/bodenberg/appdimens-go/examples/design"
)

type (
	content = fyne.CanvasObject
	update  = func(*appdimens.Dimens)
)

var (
	accent = color.NRGBA{29, 78, 216, 255}
	green  = color.NRGBA{21, 128, 61, 255}
	white  = color.White
	paper  = color.Gray{236}
	ink    = color.Gray{30}
	muted  = color.Gray{95}
)

// layoutTab draws the same card with fixed sizes and with the library, in a small copy of the screen.
func (g *gallery) layoutTab() (string, content, update) {
	const space = 380
	previews := container.NewHBox()
	show := func(d *appdimens.Dimens) {
		m := d.Window()
		zoom := min(space/m.Width, space/m.Height)
		same := func(v float32) float32 { return v }
		text := func(v float32) float32 { return v * m.FontScale }
		size := fyne.NewSize(m.Width*zoom, m.Height*zoom)
		previews.Objects = []fyne.CanvasObject{
			container.NewVBox(widget.NewLabel("Fixed numbers"), card(size, zoom, same, text)),
			container.NewVBox(widget.NewLabel("AppDimens"), card(size, zoom, d.Asdp, d.Assp)),
		}
	}
	about := paragraph("The same numbers, as they are and through Asdp and Assp. Choose another screen, rotate it, or change the font scale.")
	return "One card, two ways", container.NewVBox(about, container.NewHScroll(previews)), show
}

// card is a screen with a bar on top, a picture, a title, two lines and a button. zoom only makes the copy small.
func card(size fyne.Size, zoom float32, dp, sp func(float32) float32) fyne.CanvasObject {
	all := container.NewWithoutLayout()
	box := func(x, y, w, h, radius float32, fill color.Color) {
		r := canvas.NewRectangle(fill)
		r.CornerRadius = min(radius, w/2, h/2)
		r.Move(fyne.NewPos(x, y))
		r.Resize(fyne.NewSize(max(w, 0), max(h, 0)))
		all.Add(r)
	}
	// words writes from x, with its middle at y.
	words := func(x, y float32, text string, textSize float32, fill color.Color) {
		t := canvas.NewText(text, fill)
		t.TextSize = max(sp(textSize)*zoom, 1)
		t.Move(fyne.NewPos(x, y-t.MinSize().Height/2))
		all.Add(t)
	}
	px := func(v float32) float32 { return dp(v) * zoom }

	gap, bar := px(16), px(56)
	box(0, 0, size.Width, size.Height, 0, paper)
	box(0, 0, size.Width, bar, 0, accent)
	words(gap, bar/2, "Inbox", 20, white)
	top := bar + gap
	box(gap, top, size.Width-2*gap, px(152), px(12), white)
	box(2*gap, top+gap, px(48), px(48), px(24), green)
	beside := 3*gap + px(48)
	words(beside, top+gap+px(12), "Write 16 once", 18, ink)
	words(beside, top+gap+px(36), "The right size everywhere", 14, muted)
	box(2*gap, top+2*gap+px(56), px(96), px(48), px(24), accent)
	words(2*gap+px(28), top+2*gap+px(80), "Open", 16, white)

	return container.New(&clip{size}, container.NewScroll(all))
}

// clip gives a fixed size. The scroll inside cuts what leaves the screen, as a real one would.
type clip struct{ size fyne.Size }

func (c *clip) MinSize([]fyne.CanvasObject) fyne.Size { return c.size }
func (c *clip) Layout(objects []fyne.CanvasObject, _ fyne.Size) {
	for _, o := range objects {
		o.Resize(c.size)
	}
}

// table places its objects in rows of this many columns, each as wide as its widest object.
type table int

const columnGap = 12

func (columns table) measure(objects []fyne.CanvasObject) (widths, heights []float32) {
	widths = make([]float32, columns)
	heights = make([]float32, (len(objects)+int(columns)-1)/int(columns))
	for i, o := range objects {
		size, column, row := o.MinSize(), i%int(columns), i/int(columns)
		widths[column] = max(widths[column], size.Width)
		heights[row] = max(heights[row], size.Height)
	}
	return widths, heights
}

func (columns table) MinSize(objects []fyne.CanvasObject) fyne.Size {
	widths, heights := columns.measure(objects)
	var size fyne.Size
	for _, w := range widths {
		size.Width += w + columnGap
	}
	for _, h := range heights {
		size.Height += h
	}
	return size
}

func (columns table) Layout(objects []fyne.CanvasObject, _ fyne.Size) {
	widths, heights := columns.measure(objects)
	var x, y float32
	for i, o := range objects {
		column, row := i%int(columns), i/int(columns)
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(widths[column], heights[row]))
		x += widths[column] + columnGap
		if column == int(columns)-1 {
			x, y = 0, y+heights[row]
		}
	}
}

func newTable(header ...string) *fyne.Container {
	grid := container.New(table(len(header)))
	for _, name := range header {
		grid.Add(widget.NewLabelWithStyle(name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	}
	return grid
}

func (g *gallery) strategiesTab() (string, content, update) {
	var token appdimens.Token
	kind := widget.NewSelect([]string{"layout", "text", "text without scale"}, nil)
	axis := widget.NewSelect([]string{"smallest side", "height", "width"}, nil)
	inverter := widget.NewSelect(nil, nil)
	ratio, ignore := widget.NewCheck("a: aspect ratio", nil), widget.NewCheck("i: ignore a shared screen", nil)

	inverters := map[appdimens.Qualifier]map[string]appdimens.Inverter{
		appdimens.SmallWidth: {"Ph": appdimens.SwToPh, "Lh": appdimens.SwToLh, "Pw": appdimens.SwToPw, "Lw": appdimens.SwToLw},
		appdimens.Height:     {"Lw": appdimens.PhToLw, "Pw": appdimens.LhToPw},
		appdimens.Width:      {"Lh": appdimens.PwToLh, "Ph": appdimens.LwToPh},
	}
	const none = "no inverter"
	chooseAxis := func(string) {
		token.Qualifier = appdimens.Qualifier(axis.SelectedIndex())
		options := []string{none}
		for _, name := range []string{"Ph", "Lh", "Pw", "Lw"} {
			if _, ok := inverters[token.Qualifier][name]; ok {
				options = append(options, name)
			}
		}
		inverter.SetOptions(options)
		inverter.SetSelected(none)
		g.refresh()
	}
	inverter.SetOptions([]string{none, "Ph", "Lh", "Pw", "Lw"})
	inverter.SetSelected(none)
	kind.SetSelectedIndex(0)
	axis.SetSelectedIndex(0)
	kind.OnChanged = func(string) { token.Kind = appdimens.Kind(kind.SelectedIndex()); g.refresh() }
	axis.OnChanged = chooseAxis
	inverter.OnChanged = func(name string) { token.Inverter = inverters[token.Qualifier][name]; g.refresh() }
	ratio.OnChanged = func(on bool) { token.AspectRatio = on; g.refresh() }
	ignore.OnChanged = func(on bool) { token.IgnoreMultiWindow = on; g.refresh() }

	grid := newTable("Name", "Strategy", "Factor", "dp", "px", "")
	type row struct {
		name, factor, dp, px *widget.Label
		bar                  *canvas.Rectangle
	}
	rows := make([]row, len(appdimens.Strategies()))
	for i, s := range appdimens.Strategies() {
		r := row{monospace(""), monospace(""), monospace(""), monospace(""), canvas.NewRectangle(accent)}
		rows[i] = r
		bar := container.NewVBox(layout.NewSpacer(), container.NewHBox(r.bar), layout.NewSpacer())
		for _, o := range []fyne.CanvasObject{r.name, monospace(s.String()), r.factor, r.dp, r.px, bar} {
			grid.Add(o)
		}
	}
	percent := paragraph("")

	show := func(d *appdimens.Dimens) {
		base := g.value.get()
		var sizes [12]float32
		largest := float32(1)
		for i, s := range appdimens.Strategies() {
			t := token
			t.Strategy = s
			sizes[i] = d.Resolve(base, t)
			largest = max(largest, sizes[i])
			rows[i].name.SetText(t.String())
			rows[i].factor.SetText(fmt.Sprintf("%.4f", d.Factor(t)))
			rows[i].dp.SetText(fmt.Sprintf("%.2f", sizes[i]))
			t.Px = true
			rows[i].px.SetText(fmt.Sprintf("%.2f", d.Resolve(base, t)))
		}
		for i := range rows {
			rows[i].bar.SetMinSize(fyne.NewSize(max(sizes[i], 0)/largest*140+1, 10))
		}
		percent.SetText(fmt.Sprintf("10%% of the window: %.2f wide, %.2f high, %.2f of the smallest side",
			d.SpaceW(10), d.SpaceH(10), d.SpaceSw(10)))
	}
	return "The 12 strategies", container.NewVBox(
		container.NewHScroll(container.NewHBox(kind, axis, inverter)), ratio, ignore, container.NewHScroll(grid), percent,
	), show
}

func (g *gallery) customTab() (string, content, update) {
	bold := func(text string) *widget.Label {
		l := paragraph(text)
		l.TextStyle.Bold = true
		return l
	}
	result := func(l *widget.Label, r *custom.Resolved) {
		base := g.value.get()
		l.SetText(fmt.Sprintf("%.4g -> %.2f dp, %.2f as text", base, r.Dp(base), r.Sp(base)))
	}

	lowest := newNumber("Lowest", 0.5, 1, 0.05, 0.85, g.refresh)
	highest := newNumber("Highest", 1, 3, 0.05, 1.8, g.refresh)
	fromCode := monospace("")

	formula := widget.NewEntry()
	formula.SetText("base * pow(sw / 360, 0.8)")
	formula.OnChanged = func(string) { g.refresh() }
	fromFormula := paragraph("")

	document := widget.NewMultiLineEntry()
	document.TextStyle.Monospace = true
	document.SetText(string(design.JSON))
	document.SetMinRowsVisible(8)
	problem := paragraph("")
	document.OnChanged = func(text string) {
		// A document with an error changes nothing, so the last good one goes on working while you type.
		var set custom.Set
		if err := set.Load([]byte(text)); err != nil {
			problem.SetText(err.Error())
			return
		}
		problem.SetText("")
		g.set = set
		g.refresh()
	}

	results := container.NewVBox()
	show := func(d *appdimens.Dimens) {
		from, to := lowest.get(), highest.get()
		code, err := custom.New("code", custom.FactorFunc(func(_ float32, m appdimens.Metrics) float32 {
			return min(max(m.Width/360, from), to)
		}))
		if err == nil {
			result(fromCode, code.Resolve(d.Metrics()))
		}
		if s, err := custom.New("formula", custom.Formula(formula.Text)); err != nil {
			fromFormula.SetText(err.Error())
		} else {
			result(fromFormula, s.Resolve(d.Metrics()))
		}
		results.RemoveAll()
		for _, s := range append(g.set.All(), custom.BuiltIn()...) {
			r := s.Resolve(d.Metrics())
			line := monospace("")
			result(line, r)
			why := paragraph(r.String())
			why.Importance = widget.LowImportance
			results.Add(container.NewVBox(bold(s.ID()), line, why))
		}
	}
	return "Your own strategy", container.NewVBox(
		bold("A factor from code"), paragraph("FactorFunc: the width / 360, between two limits"), lowest.row, highest.row, fromCode,
		widget.NewSeparator(), bold("A formula in text"), formula, fromFormula,
		widget.NewSeparator(), bold("A JSON document, the same for every AppDimens library"), document, problem,
		widget.NewSeparator(), results,
	), show
}

func (g *gallery) resizeTab() (string, content, update) {
	title := widget.NewEntry()
	title.SetText("The largest text that fits")
	title.OnChanged = func(string) { g.refresh() }
	width, height := newNumber("Box width", 40, 900, 1, 320, g.refresh), newNumber("Box height", 10, 300, 1, 80, g.refresh)
	from, to := newNumber("Smallest", 4, 100, 1, 12, g.refresh), newNumber("Largest", 4, 200, 1, 72, g.refresh)
	step := newNumber("Step", 0.1, 10, 0.1, 0.5, g.refresh)
	about := paragraph("")
	background, text := canvas.NewRectangle(accent), canvas.NewText("", white)
	drawing := container.NewStack(background, container.NewCenter(text))

	show := func(d *appdimens.Dimens) {
		// The limits also follow the screen, and the font scale of the user.
		sizes := appdimens.NewResizeRange(d.Assp(from.get()), d.Assp(to.get()), step.get())
		measures := 0
		size := sizes.FitBox(width.get(), height.get(), func(size float32) (float32, float32) {
			measures++
			measured := fyne.MeasureText(title.Text, size, fyne.TextStyle{})
			return measured.Width, measured.Height
		})
		about.SetText(fmt.Sprintf("%.2f, from %d candidates with %d measures", size, sizes.Len(), measures))
		background.SetMinSize(fyne.NewSize(width.get(), height.get()))
		text.Text, text.TextSize = title.Text, size
	}
	return "The largest text that fits", container.NewVBox(
		title, width.row, height.row, from.row, to.row, step.row, about, container.NewHScroll(container.NewHBox(drawing)),
	), show
}

func (g *gallery) unitsTab() (string, content, update) {
	about := paragraph("")
	grid := newTable("", "dp", "px", "sp", "radius", "radius of a loop")
	units := []appdimens.Unit{appdimens.UnitMM, appdimens.UnitCM, appdimens.UnitInch, appdimens.UnitDp, appdimens.UnitPx}
	cells := make([][]*widget.Label, len(units))
	for i := range units {
		for range 6 {
			l := monospace("")
			cells[i] = append(cells[i], l)
			grid.Add(l)
		}
	}
	ruler := container.New(&clip{})

	show := func(d *appdimens.Dimens) {
		about.SetText(fmt.Sprintf("%.4g pixels per inch. A true size needs the real number of the panel.", d.Window().PPI))
		base := g.value.get()
		for i, unit := range units {
			cells[i][0].SetText(fmt.Sprintf("%.4g %v", base, unit))
			for j, convert := range []func(float32, appdimens.Unit) float32{d.ToDp, d.ToPx, d.ToSp, d.Radius, d.RadiusFromCircumference} {
				cells[i][j+1].SetText(fmt.Sprintf("%.2f", convert(base, unit)))
			}
		}

		lines := container.NewWithoutLayout()
		for mm := range 51 {
			length := float32(14)
			if mm%10 == 0 {
				length = 30
			}
			line := canvas.NewLine(theme.Color(theme.ColorNameForeground))
			x := d.MM(float32(mm)) + 1
			line.Position1, line.Position2 = fyne.NewPos(x, 0), fyne.NewPos(x, length)
			lines.Add(line)
		}
		ruler.Layout = &clip{fyne.NewSize(d.CM(5)+2, 34)}
		ruler.Objects = []fyne.CanvasObject{lines}
	}
	return "Physical units", container.NewVBox(
		about, container.NewHScroll(grid), widget.NewLabel("A ruler of 5 cm:"), container.NewHScroll(container.NewHBox(ruler)),
	), show
}

func (g *gallery) textTab() (string, content, update) {
	box := container.NewVBox(
		paragraph("Move the font scale. Text that people read must follow it, and this window does too."),
	)
	var names [3]*widget.Label
	var samples [3]*canvas.Text
	for i := range samples {
		names[i] = paragraph("")
		samples[i] = canvas.NewText("The quick brown fox jumps over the lazy dog", nil)
		box.Add(names[i])
		box.Add(container.NewHScroll(samples[i]))
	}
	show := func(d *appdimens.Dimens) {
		base := g.value.get()
		write := func(i int, name string, size float32, note string) {
			names[i].SetText(fmt.Sprintf("%s: %.2f, %s", name, size, note))
			samples[i].TextSize = size
			samples[i].Color = theme.Color(theme.ColorNameForeground)
		}
		write(0, "Assp", d.Assp(base), "follows it")
		write(1, "Asem", d.Asem(base), "ignores it: only for text that is part of a drawing")
		if s, ok := g.set.Get("readableText"); ok {
			write(2, "Csp, readableText", d.Csp(base, s), "a preset that follows it up to 1.3")
		} else {
			write(2, "Csp, readableText", base, "not in the JSON document any more")
		}
	}
	return "Text and the font scale", box, show
}
