package main

import "testing"

func TestTheInterfaceFollowsTheWindow(t *testing.T) {
	g, err := newGame()
	if err != nil {
		t.Fatal(err)
	}
	size := func(width, height float64) float32 {
		w, _ := g.LayoutF(width, height)
		return g.Sizes.FtsdpPx(16) * float32(width/w) // without the scale of this monitor
	}
	if got := size(533, 300); got != 16 {
		t.Errorf("got %v in the reference window, turned", got)
	}
	if got := size(1066, 600); got != 32 {
		t.Errorf("got %v in a window twice as large", got)
	}
	// Wide or tall, the narrow side decides, so nothing leaves the screen.
	if got := size(3000, 300); got != 16 {
		t.Errorf("got %v in a very wide window", got)
	}
}
