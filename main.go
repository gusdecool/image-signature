// Command image-signature stamps a text signature on many images at once.
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

// main opens the application window.
func main() {
	a := app.NewWithID("com.github.gusdecool.image-signature")
	w := a.NewWindow("image-signature")
	w.Resize(fyne.NewSize(900, 600))
	w.SetContent(widget.NewLabel("image-signature"))
	w.ShowAndRun()
}
