package sign

import (
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

func TestExifOrientationLittleEndian(t *testing.T) {
	for _, o := range []int{1, 2, 3, 4, 5, 6, 7, 8} {
		j := jpegWithSegment(t, buildExifSegment(o, binary.LittleEndian))
		if got := ExifOrientation(j); got != o {
			t.Errorf("little-endian orientation = %d, want %d", got, o)
		}
	}
}

func TestExifOrientationBigEndian(t *testing.T) {
	for _, o := range []int{1, 2, 3, 4, 5, 6, 7, 8} {
		j := jpegWithSegment(t, buildExifSegment(o, binary.BigEndian))
		if got := ExifOrientation(j); got != o {
			t.Errorf("big-endian orientation = %d, want %d", got, o)
		}
	}
}

func TestExifOrientationMissing(t *testing.T) {
	if got := ExifOrientation(encodeJPEG(t)); got != 1 {
		t.Fatalf("orientation without EXIF = %d, want 1", got)
	}
}

func TestExtractExifSegmentPatchesOrientation(t *testing.T) {
	j := jpegWithSegment(t, buildExifSegment(6, binary.LittleEndian))
	seg := ExtractExifSegment(j)
	if seg == nil {
		t.Fatal("ExtractExifSegment returned nil")
	}
	// Re-wrap the patched payload in a fresh JPEG and confirm orientation reads back as 1.
	rebuilt := jpegWithSegment(t, seg)
	if got := ExifOrientation(rebuilt); got != 1 {
		t.Fatalf("patched orientation = %d, want 1", got)
	}
}

func TestExtractExifSegmentMissing(t *testing.T) {
	if seg := ExtractExifSegment(encodeJPEG(t)); seg != nil {
		t.Fatalf("ExtractExifSegment = %x, want nil", seg)
	}
}

func TestApplyOrientation(t *testing.T) {
	// A 3x2 image whose pixels encode their coordinates in the red and green channels.
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			src.Set(x, y, color.RGBA{R: uint8(x*50 + 5), G: uint8(y*50 + 5), B: 3, A: 255})
		}
	}

	// For each orientation, the output size and the source pixel behind each output pixel.
	type mapping struct {
		w, h int
		at   func(x, y int) (int, int)
	}
	mappings := map[int]mapping{
		1: {3, 2, func(x, y int) (int, int) { return x, y }},
		2: {3, 2, func(x, y int) (int, int) { return 2 - x, y }},
		3: {3, 2, func(x, y int) (int, int) { return 2 - x, 1 - y }},
		4: {3, 2, func(x, y int) (int, int) { return x, 1 - y }},
		5: {2, 3, func(x, y int) (int, int) { return y, x }},
		6: {2, 3, func(x, y int) (int, int) { return y, 1 - x }},
		7: {2, 3, func(x, y int) (int, int) { return 2 - y, 1 - x }},
		8: {2, 3, func(x, y int) (int, int) { return 2 - y, x }},
	}

	for o := 1; o <= 8; o++ {
		m := mappings[o]
		out := ApplyOrientation(src, o)
		if b := out.Bounds(); b.Dx() != m.w || b.Dy() != m.h {
			t.Fatalf("orientation %d size = %dx%d, want %dx%d", o, b.Dx(), b.Dy(), m.w, m.h)
		}
		for y := 0; y < m.h; y++ {
			for x := 0; x < m.w; x++ {
				sx, sy := m.at(x, y)
				want := color.RGBA{R: uint8(sx*50 + 5), G: uint8(sy*50 + 5), B: 3, A: 255}
				got := color.RGBAModel.Convert(out.At(x, y)).(color.RGBA)
				if got != want {
					t.Fatalf("orientation %d pixel (%d,%d) = %v, want %v", o, x, y, got, want)
				}
			}
		}
	}
}
