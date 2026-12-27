package main

import (
	"flag"
	"image/png"
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/bodenberg/appdimens-go"
	"github.com/bodenberg/appdimens-go/examples/design"
)

var picture = flag.String("picture", "", "folder where TestPictures writes one picture per tab")

func open(t *testing.T, width, height float32) (*gallery, fyne.Window) {
	test.NewTempApp(t).Settings().SetTheme(theme.DefaultTheme())
	g := newGallery()
	w := test.NewTempWindow(t, g.root)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(width, height))
	return g, w
}

// texts gives back every text on the window.
func texts(g *gallery) string {
	var out strings.Builder
	for _, o := range test.LaidOutObjects(g.root) {
		switch o := o.(type) {
		case *canvas.Text:
			out.WriteString(o.Text + "\n")
		case *widget.Label:
			out.WriteString(o.Text + "\n")
		}
	}
	return out.String()
}

func want(t *testing.T, g *gallery, parts ...string) {
	t.Helper()
	shown := texts(g)
	for _, part := range parts {
		if !strings.Contains(shown, part) {
			t.Errorf("%q is not in:\n%s", part, shown)
		}
	}
}

func TestEveryTabInEveryScreenAndWindow(t *testing.T) {
	g, w := open(t, 360, 740)
	for _, window := range [][2]float32{{360, 740}, {740, 360}, {1920, 1080}} {
		w.Resize(fyne.NewSize(window[0], window[1]))
		if got := g.window.d.Window(); got.Width != window[0] || got.Height != window[1] {
			t.Fatalf("the window is %v and the sizes are for %+v", window, got)
		}
		for _, screen := range append(design.Screens(), design.Screen{Name: ownWindow}) {
			g.screen.SetSelected(screen.Name)
			for i := range g.tabs.Items {
				g.tabs.SelectIndex(i)
				want(t, g, describe(g.studied()))
			}
		}
	}
}

func TestItShowsTheRightNumbers(t *testing.T) {
	g, w := open(t, 1600, 1200)
	g.tabs.SelectIndex(1)
	g.screen.SetSelected("Phone")
	want(t, g, "21.92", "57.54", "asdp", "411 × 914 dp")
	g.multiWindow.SetChecked(true)
	g.value.set(20)
	want(t, g, "27.40")

	// The window of the application, after a resize.
	g.value.set(16)
	g.screen.SetSelected(ownWindow)
	w.Resize(fyne.NewSize(600, 1500))
	want(t, g, "32.00")
	w.Resize(fyne.NewSize(900, 1500))
	want(t, g, "48.00", "portrait")
	w.Resize(fyne.NewSize(1500, 900))
	want(t, g, "48.00", "landscape")
}

func TestTheThemeFollowsTheWindowAndTheFontScale(t *testing.T) {
	g, w := open(t, 360, 740)
	small := g.window.theme.Size("text")
	w.Resize(fyne.NewSize(1920, 1080))
	large := g.window.theme.Size("text")
	if !(large > small && large < small*1.5) {
		t.Errorf("the text went from %v to %v", small, large)
	}
	g.font.set(1.5)
	if got := g.window.theme.Size("text"); got != large*1.5 {
		t.Errorf("the text is %v with the font scale at 1.5, and it was %v", got, large)
	}
	if got := g.window.theme.Size("padding"); got > 6 {
		t.Errorf("the font scale changed the padding to %v", got)
	}
}

func TestMistakesAreShownAndTheLastGoodDocumentStays(t *testing.T) {
	g, _ := open(t, 1600, 1600)
	g.tabs.SelectIndex(2)
	g.screen.SetSelected("TV")
	want(t, g, "rules: television")
	for _, o := range test.LaidOutObjects(g.root) {
		if e, ok := o.(*widget.Entry); ok {
			if e.MultiLine {
				e.SetText(e.Text + "}")
			} else {
				e.SetText("base * swidth")
			}
		}
	}
	want(t, g, "invalid JSON", `unknown name "swidth"`, "rules: television")
}

// Nothing may cover another thing in the controls and in the tabs, in a wide window or in a narrow one.
func TestNothingOverlaps(t *testing.T) {
	var check func(o fyne.CanvasObject)
	check = func(o fyne.CanvasObject) {
		switch o := o.(type) {
		case *container.Scroll:
			check(o.Content)
		case *fyne.Container:
			var before fyne.CanvasObject
			for _, child := range o.Objects {
				if !child.Visible() {
					continue
				}
				if before != nil && child.Position().Y < before.Position().Y+before.Size().Height {
					t.Errorf("%T at %v covers %T, which ends at %v", child, child.Position(), before, before.Position().Y+before.Size().Height)
				}
				before = child
			}
		}
	}
	for _, size := range []fyne.Size{{Width: 1100, Height: 760}, {Width: 411, Height: 860}} {
		g, _ := open(t, size.Width, size.Height)
		for _, screen := range []string{"Tablet", "TV", ownWindow} {
			g.screen.SetSelected(screen)
			check(g.controls)
			for i, tab := range g.tabs.Items {
				g.tabs.SelectIndex(i)
				check(tab.Content)
			}
		}
	}
}

func TestRotate(t *testing.T) {
	g, _ := open(t, 1200, 900)
	g.screen.SetSelected("Phone")
	for _, o := range test.LaidOutObjects(g.root) {
		if b, ok := o.(*widget.Button); ok && b.Text == "Rotate" {
			test.Tap(b)
		}
	}
	if m := g.studied().Window(); m.Width != 914 || m.Height != 411 || m.Orientation != appdimens.Landscape || m.SmallestWidth != 411 {
		t.Errorf("%+v", m)
	}
}

// TestPictures draws the pictures of the documentation: go test -run Pictures -picture /tmp
func TestPictures(t *testing.T) {
	if *picture == "" {
		t.Skip("no -picture")
	}
	for name, size := range map[string]fyne.Size{"wide": {Width: 1100, Height: 760}, "phone": {Width: 411, Height: 860}} {
		g, w := open(t, size.Width, size.Height)
		g.screen.SetSelected("Tablet")
		for i, tab := range g.tabs.Items {
			g.tabs.SelectIndex(i)
			f, err := os.Create(*picture + "/" + name + "-" + tab.Text + ".png")
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, w.Canvas().Capture()); err != nil {
				t.Error(err)
			}
			f.Close()
		}
	}
}
