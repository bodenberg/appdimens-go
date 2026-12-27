package fynedimens

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestItFollowsTheWindow(t *testing.T) {
	test.NewTempApp(t)
	title, label := canvas.NewText("Title", nil), widget.NewLabel("Label")
	sizes, runs := New(), 0
	sizes.Changed = func() { runs++; title.TextSize = sizes.Ssp(16) }
	window := test.NewTempWindow(t, sizes.Wrap(container.NewVBox(title, label)))
	window.SetPadded(false)

	for _, step := range []struct{ width, height, text float32 }{{600, 1066, 32}, {1066, 600, 32}, {300, 533, 16}} {
		before := runs
		window.Resize(fyne.NewSize(step.width, step.height))
		if m := sizes.Window(); m.Width != step.width || m.Height != step.height {
			t.Errorf("the window is %v × %v and the sizes are for %+v", step.width, step.height, m)
		}
		if title.TextSize != step.text || runs != before+1 {
			t.Errorf("%v × %v: the title is %v, and Changed ran %d times", step.width, step.height, title.TextSize, runs-before)
		}
		window.Resize(fyne.NewSize(step.width, step.height))
		if runs != before+1 {
			t.Error("Changed ran without a change")
		}
	}
}

func TestTheThemeFollows(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(theme.DefaultTheme())
	label := widget.NewLabel("Label")
	sizes := New()
	window := test.NewTempWindow(t, sizes.Wrap(container.NewVBox(label)))
	window.SetPadded(false)
	window.Resize(fyne.NewSize(300, 533))
	plain, height := theme.DefaultTheme().Size(theme.SizeNameText), label.MinSize().Height
	if got := sizes.Size(theme.SizeNameText); got != plain {
		t.Errorf("without Scale the text is %v, want %v", got, plain)
	}

	sizes.FontScale = 2
	sizes.Refresh()
	if got := label.MinSize().Height; got <= height {
		t.Errorf("the label has the height %v with text twice as large, and it had %v", got, height)
	}

	sizes.Scale = func(size float32, text bool) float32 {
		if text {
			return sizes.Ssp(size)
		}
		return sizes.Sdp(size)
	}
	window.Resize(fyne.NewSize(600, 1066))
	if got := sizes.Size(theme.SizeNameText); got != plain*4 {
		t.Errorf("the text is %v, want %v", got, plain*4)
	}
	if got := sizes.Size(theme.SizeNamePadding); got != theme.DefaultTheme().Size(theme.SizeNamePadding)*2 {
		t.Errorf("the padding is %v", got)
	}
	if got := sizes.Size(theme.SizeNameSeparatorThickness); got != theme.DefaultTheme().Size(theme.SizeNameSeparatorThickness) {
		t.Errorf("a line is %v", got)
	}
}

// A window that grows because its content grew would never stop.
func TestTheContentDoesNotPushTheWindow(t *testing.T) {
	test.NewTempApp(t)
	title := canvas.NewText("A title that is wider than the window", nil)
	title.TextSize = 30
	sizes := New()
	sizes.Changed = func() { title.TextSize = sizes.Ssp(30) }
	content := sizes.Wrap(title)
	small := content.MinSize()
	content.Resize(fyne.NewSize(1200, 1600))
	if title.TextSize != 120 || content.MinSize() != small {
		t.Errorf("the text is %v, and the smallest window went from %v to %v", title.TextSize, small, content.MinSize())
	}
}
