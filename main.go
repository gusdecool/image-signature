// Command image-signature stamps a text signature on many images at once.
package main

import (
	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"

	appui "github.com/gusdecool/image-signature/internal/app"
)

// main opens the application window and runs the UI.
func main() {
	a := fyneapp.NewWithID("com.github.gusdecool.image-signature")
	w := a.NewWindow("image-signature")
	w.Resize(fyne.NewSize(900, 600))
	appui.Run(a, w)
}
