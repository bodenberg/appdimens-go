// Command gallery shows everything AppDimens does, for its own window or for a screen that you choose:
//
//	cd examples/gallery && go run .
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	a := app.NewWithID("io.github.bodenberg.appdimens.gallery")
	w := a.NewWindow("AppDimens gallery")
	w.SetPadded(false)
	w.SetContent(newGallery().root)
	w.Resize(fyne.NewSize(1100, 760))
	w.ShowAndRun()
}
