package sign

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

// gradientImage returns a width-by-height grayscale image that darkens left to
// right, so any drawn text is easy to detect against it.
func gradientImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := uint8(255 * x / w)
			img.SetRGBA(x, y, color.RGBA{R: v, G: v, B: v, A: 255})
		}
	}
	return img
}

// sameImage reports whether two RGBA images have identical bounds and pixels.
func sameImage(a, b *image.RGBA) bool {
	return a.Bounds() == b.Bounds() && bytes.Equal(a.Pix, b.Pix)
}

// regionChanged reports whether any pixel inside r differs between a and b.
func regionChanged(a, b *image.RGBA, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return true
			}
		}
	}
	return false
}

// TestRenderDrawsCenterAndSparesCorners checks the text lands near the center
// of a small image and never reaches its corners.
func TestRenderDrawsCenterAndSparesCorners(t *testing.T) {
	const w, h = 200, 100
	src := gradientImage(w, h)
	got := Render(src, Options{Text: "© Test", Opacity: 0.9, SizePct: 8, Rotation: -30, White: true})

	if !regionChanged(got, src, image.Rect(70, 35, 130, 65)) {
		t.Fatal("no pixel changed near the center, expected signature text")
	}
	for _, p := range []image.Point{{0, 0}, {w - 1, 0}, {0, h - 1}, {w - 1, h - 1}} {
		if got.At(p.X, p.Y) != src.At(p.X, p.Y) {
			t.Fatalf("corner %v changed by the signature", p)
		}
	}
}

// TestRenderOpacityZeroChangesNothing checks that a fully transparent signature
// leaves the image untouched.
func TestRenderOpacityZeroChangesNothing(t *testing.T) {
	src := gradientImage(120, 80)
	got := Render(src, Options{Text: "hidden", Opacity: 0, SizePct: 8, Rotation: -30, White: true})
	if !sameImage(src, got) {
		t.Fatal("Opacity 0 altered the image")
	}
}

// TestRenderEmptyTextReturnsCopy checks that no text means an unchanged copy.
func TestRenderEmptyTextReturnsCopy(t *testing.T) {
	src := gradientImage(80, 60)
	got := Render(src, Options{})
	if !sameImage(src, got) {
		t.Fatal("empty text should return the unchanged copy")
	}
}

// TestRenderRotationChangesPixels checks that rotating the signature changes
// the result.
func TestRenderRotationChangesPixels(t *testing.T) {
	src := gradientImage(160, 100)
	flat := Render(src, Options{Text: "rotate", Opacity: 1, SizePct: 10, Rotation: 0, White: true})
	tilted := Render(src, Options{Text: "rotate", Opacity: 1, SizePct: 10, Rotation: -30, White: true})
	if sameImage(flat, tilted) {
		t.Fatal("rotation 0 and -30 produced identical pixels")
	}
}

// TestRenderCopyrightSignRenders checks that the © glyph draws real pixels.
func TestRenderCopyrightSignRenders(t *testing.T) {
	src := gradientImage(100, 100)
	got := Render(src, Options{Text: "©", Opacity: 1, SizePct: 20, Rotation: 0, White: true})

	if !regionChanged(got, src, image.Rect(30, 30, 70, 70)) {
		t.Fatal("copyright sign rendered no pixels")
	}
}
