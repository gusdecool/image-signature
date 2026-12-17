package sign

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTestImage writes a gradient JPEG or PNG into dir and returns its path.
func writeTestImage(t *testing.T, dir, name string) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 400, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 400; x++ {
			img.Set(x, y, color.RGBA{uint8(x / 2), uint8(y / 2), 120, 255})
		}
	}
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if strings.HasSuffix(name, ".png") {
		err = png.Encode(f, img)
	} else {
		err = jpeg.Encode(f, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestSignFileJPEGAndPNG signs both formats and checks the output name, the metadata and that the original is kept.
func TestSignFileJPEGAndPNG(t *testing.T) {
	dir := t.TempDir()
	opts := Options{Text: "(c) Test", Opacity: 0.6, SizePct: 10, Rotation: -30, White: true}
	meta := Meta{Author: "Test Author", Source: "https://example.com/a?b=1&c=2", Rights: "(c) Test"}
	for _, name := range []string{"a.jpg", "b.png"} {
		src := writeTestImage(t, dir, name)
		before, _ := os.ReadFile(src)
		out, err := SignFile(src, filepath.Join(dir, "signed"), opts, meta)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.Contains(filepath.Base(out), "-signed") {
			t.Errorf("%s: unexpected output name %s", name, out)
		}
		data, _ := os.ReadFile(out)
		xmp, ok := ExtractXMP(data)
		if !ok || !strings.Contains(string(xmp), "Test Author") {
			t.Errorf("%s: XMP not found in output", name)
		}
		after, _ := os.ReadFile(src)
		if string(before) != string(after) {
			t.Errorf("%s: original changed", name)
		}
	}
}

// TestSignFileDoesNotOverwrite signs the same file twice and expects two distinct outputs.
func TestSignFileDoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	src := writeTestImage(t, dir, "a.png")
	o := Options{Text: "x", Opacity: 0.5, SizePct: 8, White: true}
	first, err1 := SignFile(src, dir, o, Meta{})
	second, err2 := SignFile(src, dir, o, Meta{})
	if err1 != nil || err2 != nil || first == second {
		t.Fatalf("got %q %q (%v, %v)", first, second, err1, err2)
	}
}

// TestSignFileBadInput expects an error for a file that is not an image.
func TestSignFileBadInput(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "x.jpg")
	if err := os.WriteFile(bad, []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SignFile(bad, dir, Options{Text: "x"}, Meta{}); err == nil {
		t.Fatal("expected an error")
	}
}
