package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"github.com/gusdecool/image-signature/internal/update"
)

// TestScreenshotShots renders every screen to a PNG file when the
// IMAGE_SIGNATURE_SHOTS env var points at a directory, so the UI can be
// reviewed without a display. It skips when the variable is unset.
func TestScreenshotShots(t *testing.T) {
	out := os.Getenv("IMAGE_SIGNATURE_SHOTS")
	if out == "" {
		t.Skip("set IMAGE_SIGNATURE_SHOTS to a directory to write screenshot PNGs")
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}

	ap := newTestApp(t, fakeSign)

	// 1. First screen: the full-window drop zone.
	capture(t, ap.w, filepath.Join(out, "1-first.png"))

	// 2. Editor with three generated gradient images.
	samples := writeSamples(t, t.TempDir())
	ap.addPaths(samples)
	ap.renderPreview()
	capture(t, ap.w, filepath.Join(out, "2-editor.png"))

	// 3. Editor with empty signature text.
	ap.model.SetText("")
	ap.updateSignatureValidation()
	ap.renderPreview()
	capture(t, ap.w, filepath.Join(out, "3-editor-empty.png"))

	// 4. Signing, one file already done.
	imgs := ap.model.Images()
	imgs[0].Status = StatusSigned
	imgs[1].Status = StatusSigning
	ap.signing = ap.buildSigning()
	ap.setScreen("signing")
	ap.w.SetContent(ap.signing.root)
	ap.updateSigningScreen()
	capture(t, ap.w, filepath.Join(out, "4-signing.png"))

	// 5. Done, all three signed.
	outDir := ap.model.Settings().OutputDir
	for _, img := range ap.model.Images() {
		img.Status = StatusSigned
		img.Err = ""
		img.OutPath = filepath.Join(outDir, signedBase(img.Name())+"-signed.png")
	}
	ap.showDone(RunResult{Total: 3, Signed: 3, Failed: 0})
	capture(t, ap.w, filepath.Join(out, "5-done.png"))

	// 6. Done with one error.
	imgs = ap.model.Images()
	imgs[1].Status = StatusError
	imgs[1].Err = "decode: not a valid image"
	imgs[1].OutPath = ""
	ap.showDone(RunResult{Total: 3, Signed: 2, Failed: 1})
	capture(t, ap.w, filepath.Join(out, "6-done-errors.png"))

	ap.currentVersion = "v0.1.0"
	ap.model.SetText("© Jane Doe")
	for _, img := range ap.model.Images() {
		img.Status = StatusReady
		img.Err = ""
	}
	ap.showEditor()
	ap.renderPreview()
	rel := &update.Release{Version: "v0.2.0", URL: "https://example.org/release"}
	ap.showUpdateAvailable(rel)
	capture(t, ap.w, filepath.Join(out, "7-update-available.png"))
	ap.showUpdateReady(rel)
	capture(t, ap.w, filepath.Join(out, "8-update-ready.png"))
}

// capture renders the window and writes it as a PNG file.
func capture(t *testing.T, w fyne.Window, path string) {
	t.Helper()
	img := w.Canvas().Capture()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			t.Fatal(cerr)
		}
	}()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// writeSamples writes three gradient PNGs with distinct hues and returns their paths.
func writeSamples(t *testing.T, dir string) []string {
	t.Helper()
	hues := []float64{200, 30, 140}
	paths := make([]string, 0, len(hues))
	for i, hue := range hues {
		p := filepath.Join(dir, fmt.Sprintf("sample-%d.png", i+1))
		if err := writeGradientPNG(p, hue); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	return paths
}

// writeGradientPNG encodes a generated gradient scene as a PNG file.
func writeGradientPNG(path string, hue float64) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, gradientImage(400, 300, hue)); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// gradientImage draws a fake photo: a vertical gradient, a light circle and a
// dark ground band, so screenshots have visible content without a real photo.
func gradientImage(w, h int, hue float64) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	top := hslToRGB(hue, 0.7, 0.7)
	bottom := hslToRGB(hue+30, 0.6, 0.35)
	for y := 0; y < h; y++ {
		row := lerpColor(top, bottom, float64(y)/float64(h))
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, row)
		}
	}

	circle := hslToRGB(hue+60, 0.8, 0.85)
	cx, cy, r := int(float64(w)*0.75), int(float64(h)*0.3), int(float64(h)*0.12)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r*r {
				img.SetRGBA(x, y, circle)
			}
		}
	}

	ground := hslToRGB(hue+20, 0.4, 0.25)
	for y := int(float64(h) * 0.55); y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, ground)
		}
	}
	return img
}

// hslToRGB converts hue in degrees and saturation/lightness in [0,1] to an opaque color.
func hslToRGB(h, s, l float64) color.RGBA {
	h = math.Mod(h, 360) / 360
	if h < 0 {
		h++
	}
	var r, g, b float64
	if s == 0 {
		r, g, b = l, l, l
	} else {
		q := l * (1 + s)
		if l >= 0.5 {
			q = l + s - l*s
		}
		p := 2*l - q
		r = hueToRGB(p, q, h+1.0/3.0)
		g = hueToRGB(p, q, h)
		b = hueToRGB(p, q, h-1.0/3.0)
	}
	return color.RGBA{
		R: uint8(math.Round(r * 255)),
		G: uint8(math.Round(g * 255)),
		B: uint8(math.Round(b * 255)),
		A: 255,
	}
}

// hueToRGB is the single-channel helper for hslToRGB.
func hueToRGB(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6.0:
		return p + (q-p)*6*t
	case t < 1.0/2.0:
		return q
	case t < 2.0/3.0:
		return p + (q-p)*(2.0/3.0-t)*6
	default:
		return p
	}
}

// lerpColor interpolates between two colors by t in [0,1].
func lerpColor(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: 255,
	}
}

// signedBase returns the file name without its extension.
func signedBase(name string) string {
	return strings.TrimSuffix(name, filepath.Ext(name))
}
