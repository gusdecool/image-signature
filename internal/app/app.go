package app

import (
	"context"
	"fmt"
	"log"
	"math"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"fyne.io/fyne/v2/storage"
	"github.com/gusdecool/image-signature/internal/update"
	"github.com/gusdecool/image-signature/internal/version"

	"github.com/gusdecool/image-signature/internal/sign"
)

// Preferences keys for settings persisted between runs.
const (
	prefText      = "signature.text"
	prefOpacity   = "signature.opacity"  // int percent 5..100
	prefSize      = "signature.size"     // int percent 2..20
	prefRotation  = "signature.rotation" // int degrees -90..90
	prefWhite     = "signature.white"
	prefAuthor    = "metadata.author"
	prefSource    = "metadata.source"
	prefOutputDir = "output.dir"
)

// creditURL is the repository link shown on the result screens.
const creditURL = "https://github.com/gusdecool/image-signature"

// App wires the model to the Fyne window and manages screen navigation.
type App struct {
	a     fyne.App
	w     fyne.Window
	model *Model
	prefs fyne.Preferences

	screenMu sync.RWMutex // guards screen
	screen   string       // "first", "editor", "signing" or "done"

	editor  *editorUI
	signing *signingUI

	cancel         context.CancelFunc
	previewTimer   *time.Timer
	updater        updateClient
	currentVersion string
	updateRelease  *update.Release
	updateLabel    *widget.Label
	updateAction   *widget.Button
	updateLater    *widget.Button
	updateBanner   *fyne.Container
	updateTimer    *time.Timer
}

// Run builds the application UI around w and runs it until the window closes.
// It is the single entry point called from main.
func Run(a fyne.App, w fyne.Window) {
	newApp(a, w, sign.SignFile)
	w.ShowAndRun()
}

// newApp wires the app around w, using signFn for signing runs, and shows the
// first screen. Tests pass a fake signFn so runs never touch the disk.
func newApp(a fyne.App, w fyne.Window, signFn SignFn) *App {
	a.Settings().SetTheme(newAppTheme())
	ap := &App{a: a, w: w, model: NewModel(signFn), prefs: a.Preferences()}
	ap.currentVersion = version.Version
	if version.IsDev() {
		ap.currentVersion = "dev"
	}
	updater, err := update.NewGitHub()
	if err != nil {
		log.Printf("initialize updater: %v", err)
	} else {
		ap.updater = updater
	}
	ap.initUpdateUI()
	ap.model.SetOnChanged(ap.onModelChanged)
	ap.loadSettings()
	w.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		ap.addPaths(uriPaths(uris))
	})
	ap.showFirst()
	if !version.IsDev() {
		go ap.checkUpdates(false)
	}
	return ap
}

// Screen returns the name of the currently shown screen, for tests.
func (ap *App) Screen() string {
	ap.screenMu.RLock()
	defer ap.screenMu.RUnlock()
	return ap.screen
}

// setScreen records the current screen name.
func (ap *App) setScreen(s string) {
	ap.screenMu.Lock()
	ap.screen = s
	ap.screenMu.Unlock()
}

// Model returns the underlying model, for tests.
func (ap *App) Model() *Model { return ap.model }

// uriPaths converts dropped URIs to file paths.
func uriPaths(uris []fyne.URI) []string {
	paths := make([]string, 0, len(uris))
	for _, u := range uris {
		paths = append(paths, u.Path())
	}
	return paths
}

// addPaths adds the given paths to the model and updates the visible screen.
func (ap *App) addPaths(paths []string) {
	if len(paths) == 0 {
		return
	}
	if err := ap.model.AddPaths(paths); err != nil {
		dialog.ShowError(err, ap.w)
		return
	}
	ap.saveSettings()
	if ap.Screen() == "first" && ap.model.Len() > 0 {
		ap.showEditor()
		return
	}
	if ap.Screen() == "editor" {
		ap.editor.list.Refresh()
		ap.syncListSelection()
		ap.updateOutputLabel()
		ap.updateSignButton()
		ap.schedulePreview()
	}
}

// removeImage deletes the image at index i and returns to the first screen when
// the list becomes empty.
func (ap *App) removeImage(i int) {
	ap.model.Remove(i)
	if ap.model.Len() == 0 {
		ap.showFirst()
		return
	}
	ap.editor.list.Refresh()
	ap.syncListSelection()
	ap.updateSignButton()
	ap.schedulePreview()
}

// selectImage changes the selected image and refreshes the preview.
func (ap *App) selectImage(i int) {
	ap.model.Select(i)
	ap.schedulePreview()
}

// clearAll empties the list and returns to the first screen.
func (ap *App) clearAll() {
	ap.model.Clear()
	ap.showFirst()
}

// showFirst switches to the full-window drop zone.
func (ap *App) showFirst() {
	ap.setScreen("first")
	ap.editor = nil
	ap.setContent(ap.buildFirstScreen())
}

// showEditor switches to the editor screen.
func (ap *App) showEditor() {
	ap.setScreen("editor")
	ap.editor = ap.buildEditor()
	ap.setContent(ap.editor.root)
	ap.syncListSelection()
	ap.updateOutputLabel()
	ap.updateSignatureValidation()
	ap.schedulePreview()
}

// syncListSelection highlights the model's selected row in the editor list.
func (ap *App) syncListSelection() {
	if ap.editor == nil {
		return
	}
	idx := ap.model.SelectedIndex()
	if idx < 0 {
		ap.editor.list.UnselectAll()
	} else {
		ap.editor.list.Select(idx)
	}
}

// startSigning shows the signing screen and signs the images on a goroutine.
func (ap *App) startSigning() {
	ap.setScreen("signing")
	ap.signing = ap.buildSigning()
	ap.setContent(ap.signing.root)
	ap.updateSigningScreen()

	ctx, cancel := context.WithCancel(context.Background())
	ap.cancel = cancel
	go func() {
		res := ap.model.SignAll(ctx)
		cancelled := ctx.Err() != nil
		fyne.Do(func() {
			ap.cancel = nil
			ap.signingFinished(res, cancelled)
		})
	}()
}

// signingFinished moves from the signing screen to the done screen or back to
// the editor when the run was cancelled.
func (ap *App) signingFinished(res RunResult, cancelled bool) {
	ap.signing = nil
	if cancelled {
		ap.showEditor()
		return
	}
	ap.showDone(res)
}

// showDone switches to the result screen.
func (ap *App) showDone(res RunResult) {
	ap.setScreen("done")
	ap.setContent(ap.buildDone(res))
}

// cancelSigning stops the run after the current file.
func (ap *App) cancelSigning() {
	if ap.cancel != nil {
		ap.cancel()
	}
	if ap.signing != nil && ap.signing.cancel != nil {
		ap.signing.cancel.Disable()
	}
}

// onModelChanged repaints the signing screen after a status change. It runs on
// the signing goroutine, so it marshals onto the UI thread with fyne.Do.
func (ap *App) onModelChanged() {
	fyne.Do(func() {
		if ap.Screen() == "signing" && ap.signing != nil {
			ap.updateSigningScreen()
		}
	})
}

// chooseFiles opens the native file dialog for a single image.
func (ap *App) chooseFiles() {
	d := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			fyne.LogError("open file dialog", err)
			return
		}
		if reader == nil {
			return
		}
		ap.addPaths([]string{reader.URI().Path()})
		if cerr := reader.Close(); cerr != nil {
			fyne.LogError("close file", cerr)
		}
	}, ap.w)
	d.SetFilter(storage.NewExtensionFileFilter([]string{".jpg", ".jpeg", ".png"}))
	d.Show()
}

// chooseOutputDir opens the native folder dialog to pick the output folder.
func (ap *App) chooseOutputDir() {
	d := dialog.NewFolderOpen(func(lu fyne.ListableURI, err error) {
		if err != nil {
			fyne.LogError("choose output folder", err)
			return
		}
		if lu == nil {
			return
		}
		ap.model.SetOutputDir(lu.Path())
		ap.saveSettings()
		ap.updateOutputLabel()
	}, ap.w)
	d.Show()
}

// openOutputFolder opens the output folder in the platform file manager.
func (ap *App) openOutputFolder() {
	if err := openFolder(ap.model.Settings().OutputDir); err != nil {
		dialog.ShowError(err, ap.w)
	}
}

// openFolder opens path in the platform file manager.
func openFolder(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "linux":
		cmd = exec.Command("xdg-open", path)
	case "windows":
		cmd = exec.Command("explorer", path)
	default:
		return fmt.Errorf("no file manager command for %s", runtime.GOOS)
	}
	return cmd.Start()
}

// loadSettings restores remembered settings from preferences.
func (ap *App) loadSettings() {
	s := DefaultSettings()
	s.Text = ap.prefs.StringWithFallback(prefText, s.Text)
	s.Opacity = float64(ap.prefs.IntWithFallback(prefOpacity, 40)) / 100
	s.SizePct = float64(ap.prefs.IntWithFallback(prefSize, 8))
	s.Rotation = float64(ap.prefs.IntWithFallback(prefRotation, -30))
	s.White = ap.prefs.BoolWithFallback(prefWhite, true)
	s.Author = ap.prefs.StringWithFallback(prefAuthor, "")
	s.Source = ap.prefs.StringWithFallback(prefSource, "")
	s.OutputDir = ap.prefs.StringWithFallback(prefOutputDir, "")
	ap.model.SetSettings(s)
}

// saveSettings writes the current settings to preferences.
func (ap *App) saveSettings() {
	s := ap.model.Settings()
	ap.prefs.SetString(prefText, s.Text)
	ap.prefs.SetInt(prefOpacity, int(math.Round(s.Opacity*100)))
	ap.prefs.SetInt(prefSize, int(math.Round(s.SizePct)))
	ap.prefs.SetInt(prefRotation, int(math.Round(s.Rotation)))
	ap.prefs.SetBool(prefWhite, s.White)
	ap.prefs.SetString(prefAuthor, s.Author)
	ap.prefs.SetString(prefSource, s.Source)
	ap.prefs.SetString(prefOutputDir, s.OutputDir)
}

// plural returns "s" unless n is exactly one.
func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// signatureBlank reports whether the signature text is empty after trimming.
func signatureBlank(text string) bool {
	return strings.TrimSpace(text) == ""
}

// updateControls builds the manual check button and current version label.
func (ap *App) updateControls() fyne.CanvasObject {
	check := widget.NewButton("Check for updates", func() { go ap.checkUpdates(true) })
	check.Importance = widget.LowImportance
	label := canvas.NewText(ap.currentVersion, colorMuted)
	label.TextSize = 12
	return container.NewHBox(check, label)
}

// setContent places the update strip and, outside the editor, the update controls around the screen.
func (ap *App) setContent(body fyne.CanvasObject) {
	var footer fyne.CanvasObject
	if ap.Screen() != "editor" {
		footer = ap.updateControls()
	}
	ap.w.SetContent(container.NewBorder(ap.updateBanner, footer, nil, nil, body))
}
