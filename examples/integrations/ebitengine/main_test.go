package main

import "testing"

func TestAResizeChangesTheInterface(t *testing.T) {
	g, err := newGame()
	if err != nil {
		t.Fatal(err)
	}
	if w, h := g.layoutFor(533, 300, 2); w != 1066 || h != 600 {
		t.Errorf("the screen is %v × %v", w, h)
	}
	if got := g.d.FtsdpPx(16); got != 32 {
		t.Errorf("got %v in the reference window, turned", got)
	}
	g.layoutFor(1066, 600, 1)
	if got := g.d.FtsdpPx(16); got != 32 {
		t.Errorf("got %v in a window twice as large", got)
	}
	// Wide or tall, the narrow side decides, so nothing leaves the screen.
	g.layoutFor(3000, 300, 1)
	if got := g.d.FtsdpPx(16); got != 16 {
		t.Errorf("got %v in a very wide window", got)
	}
}
