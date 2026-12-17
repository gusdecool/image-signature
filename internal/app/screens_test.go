package app

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/gusdecool/image-signature/internal/sign"
)

// newTestApp builds the app wired to an in-memory test driver.
func newTestApp(t *testing.T, signFn SignFn) *App {
	t.Helper()
	a := test.NewApp()
	w := test.NewWindow(nil)
	w.Resize(fyne.NewSize(900, 600))
	return newApp(a, w, signFn)
}

// writeImage writes a small valid PNG so the editor can load it as a thumbnail.
func writeImage(t *testing.T, path string) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// waitScreen polls until the app shows the wanted screen or the timeout elapses.
func waitScreen(t *testing.T, ap *App, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for ap.Screen() != want {
		if time.Now().After(deadline) {
			t.Fatalf("screen = %q, want %q", ap.Screen(), want)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestFirstScreenOnStart(t *testing.T) {
	ap := newTestApp(t, fakeSign)
	if ap.Screen() != "first" {
		t.Fatalf("screen = %q, want first", ap.Screen())
	}
	if ap.model.Len() != 0 {
		t.Fatalf("model Len = %d, want 0", ap.model.Len())
	}
}

func TestAddImagesSwitchesToEditor(t *testing.T) {
	ap := newTestApp(t, fakeSign)
	dir := t.TempDir()
	pngFile := writeImage(t, filepath.Join(dir, "a.png"))

	ap.addPaths([]string{pngFile})
	if ap.Screen() != "editor" {
		t.Fatalf("screen = %q, want editor", ap.Screen())
	}
	if ap.model.Len() != 1 {
		t.Fatalf("model Len = %d, want 1", ap.model.Len())
	}
}

func TestUnsupportedOnlyShowsEditor(t *testing.T) {
	ap := newTestApp(t, fakeSign)
	dir := t.TempDir()
	webp := writeFile(t, filepath.Join(dir, "a.webp"), "")

	ap.addPaths([]string{webp})
	if ap.Screen() != "editor" {
		t.Fatalf("screen = %q, want editor (unsupported is still listed)", ap.Screen())
	}
	if ap.model.Len() != 1 {
		t.Fatalf("model Len = %d, want 1", ap.model.Len())
	}
	if ap.model.ImageAt(0).Status != StatusUnsupported {
		t.Errorf("status = %v, want unsupported", ap.model.ImageAt(0).Status)
	}
}

func TestClearAllReturnsToFirst(t *testing.T) {
	ap := newTestApp(t, fakeSign)
	dir := t.TempDir()
	pngFile := writeImage(t, filepath.Join(dir, "a.png"))

	ap.addPaths([]string{pngFile})
	if ap.Screen() != "editor" {
		t.Fatalf("screen = %q, want editor", ap.Screen())
	}
	ap.clearAll()
	if ap.Screen() != "first" {
		t.Fatalf("screen = %q, want first", ap.Screen())
	}
	if ap.model.Len() != 0 {
		t.Fatalf("model Len = %d, want 0", ap.model.Len())
	}
}

func TestSigningFlowToDone(t *testing.T) {
	ap := newTestApp(t, fakeSign)
	dir := t.TempDir()
	a := writeImage(t, filepath.Join(dir, "a.png"))
	b := writeImage(t, filepath.Join(dir, "b.png"))

	ap.addPaths([]string{a, b})
	ap.startSigning()
	waitScreen(t, ap, "done")

	for _, img := range ap.model.Images() {
		if img.Status != StatusSigned {
			t.Errorf("%s status = %v, want signed", img.Name(), img.Status)
		}
	}
}

func TestSigningFlowWithErrorShowsDone(t *testing.T) {
	signFn := func(src, outDir string, o sign.Options, m sign.Meta) (string, error) {
		if filepath.Base(src) == "b.png" {
			return "", errors.New("boom")
		}
		return filepath.Join(outDir, filepath.Base(src)), nil
	}
	ap := newTestApp(t, signFn)
	dir := t.TempDir()
	a := writeImage(t, filepath.Join(dir, "a.png"))
	b := writeImage(t, filepath.Join(dir, "b.png"))

	ap.addPaths([]string{a, b})
	ap.startSigning()
	waitScreen(t, ap, "done")

	byPath := map[string]*Image{}
	for _, img := range ap.model.Images() {
		byPath[img.Path] = img
	}
	if byPath[a].Status != StatusSigned {
		t.Errorf("a status = %v, want signed", byPath[a].Status)
	}
	if byPath[b].Status != StatusError || byPath[b].Err != "boom" {
		t.Errorf("b = %+v, want error", byPath[b])
	}
}

func TestBackToEditorAfterDone(t *testing.T) {
	ap := newTestApp(t, fakeSign)
	dir := t.TempDir()
	pngFile := writeImage(t, filepath.Join(dir, "a.png"))

	ap.addPaths([]string{pngFile})
	ap.startSigning()
	waitScreen(t, ap, "done")

	ap.showEditor()
	if ap.Screen() != "editor" {
		t.Fatalf("screen = %q, want editor", ap.Screen())
	}
}

func TestEmptyTextDisablesSign(t *testing.T) {
	ap := newTestApp(t, fakeSign)
	dir := t.TempDir()
	pngFile := writeImage(t, filepath.Join(dir, "a.png"))

	ap.addPaths([]string{pngFile})
	ap.model.SetText("")
	ap.updateSignatureValidation()

	if !ap.editor.signBtn.Disabled() {
		t.Error("sign button should be disabled for empty text")
	}
	if !ap.editor.textHint.Visible() {
		t.Error("hint should be visible for empty text")
	}

	ap.model.SetText("© Me")
	ap.updateSignatureValidation()
	if ap.editor.signBtn.Disabled() {
		t.Error("sign button should be enabled for non-empty text")
	}
	if ap.editor.textHint.Visible() {
		t.Error("hint should be hidden for non-empty text")
	}
}

func TestPreferencesRestore(t *testing.T) {
	ap := newTestApp(t, fakeSign)
	ap.model.SetText("© Persisted")
	ap.model.SetOpacity(0.7)
	ap.model.SetSizePct(12)
	ap.model.SetRotation(45)
	ap.model.SetWhite(false)
	ap.model.SetAuthor("Author")
	ap.model.SetSource("https://example.com")
	ap.model.SetOutputDir("/tmp/out")
	ap.saveSettings()

	// A second app over the same preferences must restore them.
	ap2 := newApp(ap.a, test.NewWindow(nil), fakeSign)
	s := ap2.model.Settings()
	if s.Text != "© Persisted" || s.Opacity != 0.7 || s.SizePct != 12 || s.Rotation != 45 {
		t.Errorf("restored settings = %+v, wrong", s)
	}
	if s.White {
		t.Error("White = true, want false")
	}
	if s.Author != "Author" || s.Source != "https://example.com" || s.OutputDir != "/tmp/out" {
		t.Errorf("restored metadata = %+v, wrong", s)
	}
}

// TestRowsRender checks list rows expose their contents to Fyne's renderer.
func TestRowsRender(t *testing.T) {
	row := newImageRow()
	if len(row.CreateRenderer().Objects()) == 0 {
		t.Fatal("image row has no rendered content")
	}
	signing := newSignRow()
	if len(signing.CreateRenderer().Objects()) == 0 || signing.status.MinSize().Width == 0 {
		t.Fatal("signing row must reserve space for its status")
	}
}
