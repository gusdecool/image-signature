package sign

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// encodeJPEG encodes a small solid test image as a JPEG.
func encodeJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

// encodePNG encodes a small solid test image as a PNG.
func encodePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

// buildExifSegment builds an APP1 Exif payload (starting with "Exif\x00\x00") holding the
// given orientation in a one-entry IFD, in the requested TIFF byte order.
func buildExifSegment(orientation int, order binary.ByteOrder) []byte {
	var tiff bytes.Buffer
	if order == binary.BigEndian {
		tiff.WriteString("MM")
	} else {
		tiff.WriteString("II")
	}
	binary.Write(&tiff, order, uint16(42))          // TIFF magic
	binary.Write(&tiff, order, uint32(8))           // offset to the first IFD
	binary.Write(&tiff, order, uint16(1))           // one directory entry
	binary.Write(&tiff, order, uint16(0x0112))      // Orientation tag
	binary.Write(&tiff, order, uint16(3))           // SHORT type
	binary.Write(&tiff, order, uint32(1))           // one value
	binary.Write(&tiff, order, uint16(orientation)) // value, first half of the 4-byte field
	binary.Write(&tiff, order, uint16(0))           // pad the rest of the 4-byte field
	binary.Write(&tiff, order, uint32(0))           // no next IFD
	return append([]byte("Exif\x00\x00"), tiff.Bytes()...)
}

// buildAPP1 wraps a payload as a complete JPEG APP1 marker segment.
func buildAPP1(payload []byte) []byte {
	seg := make([]byte, 4+len(payload))
	seg[0] = 0xFF
	seg[1] = 0xE1
	binary.BigEndian.PutUint16(seg[2:4], uint16(len(payload)+2))
	copy(seg[4:], payload)
	return seg
}

// jpegWithSegment inserts a single APP1 segment right after the SOI marker of a test JPEG.
func jpegWithSegment(t *testing.T, payload []byte) []byte {
	t.Helper()
	jpegData := encodeJPEG(t)
	seg := buildAPP1(payload)
	out := make([]byte, 0, len(jpegData)+len(seg))
	out = append(out, jpegData[:2]...)
	out = append(out, seg...)
	out = append(out, jpegData[2:]...)
	return out
}

func TestBuildXMPSkipsEmptyFields(t *testing.T) {
	pkt := BuildXMP(Meta{})
	s := string(pkt)
	if !strings.Contains(s, "<rdf:RDF") {
		t.Fatalf("missing rdf:RDF in %q", s)
	}
	for _, tag := range []string{"dc:creator", "dc:source", "dc:rights"} {
		if strings.Contains(s, "<"+tag+">") {
			t.Fatalf("empty metadata still emitted %s: %q", tag, s)
		}
	}
}

func TestBuildXMPSetsFields(t *testing.T) {
	m := Meta{Author: "Ada", Source: "https://example.com/a.png", Rights: "© Ada"}
	s := string(BuildXMP(m))
	for _, want := range []string{
		"<dc:creator>Ada</dc:creator>",
		"<dc:source>https://example.com/a.png</dc:source>",
		"<dc:rights>© Ada</dc:rights>",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in %q", want, s)
		}
	}
}

func TestBuildXMPSEscapesXML(t *testing.T) {
	m := Meta{Author: `A&B <C> "D" 'E'`}
	s := string(BuildXMP(m))
	for _, want := range []string{"A&amp;B", "&lt;C&gt;", "&#34;D&#34;", "&#39;E&#39;"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing escaped %q in %q", want, s)
		}
	}
	if strings.Contains(s, "<C>") {
		t.Fatalf("raw XML leaked through escaping: %q", s)
	}
}

func TestInjectJPEGRoundTrip(t *testing.T) {
	src := encodeJPEG(t)
	m := Meta{Author: "Ada", Source: "https://example.com", Rights: "signed"}
	out, err := InjectJPEG(src, nil, BuildXMP(m))
	if err != nil {
		t.Fatalf("InjectJPEG: %v", err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out)); err != nil {
		t.Fatalf("injected JPEG does not decode: %v", err)
	}
	got, ok := ExtractXMP(out)
	if !ok {
		t.Fatal("ExtractXMP found no packet")
	}
	if !bytes.Equal(got, BuildXMP(m)) {
		t.Fatalf("ExtractXMP returned a different packet:\n got %s\nwant %s", got, BuildXMP(m))
	}
}

func TestInjectJPEGKeepsExif(t *testing.T) {
	src := encodeJPEG(t)
	exif := buildExifSegment(6, binary.LittleEndian)
	out, err := InjectJPEG(src, exif, BuildXMP(Meta{Author: "Ada"}))
	if err != nil {
		t.Fatalf("InjectJPEG: %v", err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out)); err != nil {
		t.Fatalf("injected JPEG does not decode: %v", err)
	}
	if got := ExifOrientation(out); got != 6 {
		t.Fatalf("ExifOrientation = %d, want 6", got)
	}
	if _, ok := ExtractXMP(out); !ok {
		t.Fatal("ExtractXMP found no packet")
	}
}

func TestInjectJPEGRejectsNonJPEG(t *testing.T) {
	if _, err := InjectJPEG([]byte("not a jpeg"), nil, nil); err == nil {
		t.Fatal("InjectJPEG accepted non-JPEG input")
	}
}

func TestInjectJPEGRejectsOversizedSegment(t *testing.T) {
	src := encodeJPEG(t)
	if _, err := InjectJPEG(src, make([]byte, 65534), nil); err == nil {
		t.Fatal("InjectJPEG accepted an oversized EXIF segment")
	}
}

func TestInjectPNGRoundTrip(t *testing.T) {
	src := encodePNG(t)
	m := Meta{Author: "Ada", Rights: "signed"}
	out, err := InjectPNG(src, BuildXMP(m))
	if err != nil {
		t.Fatalf("InjectPNG: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(out)); err != nil {
		t.Fatalf("injected PNG does not decode: %v", err)
	}
	got, ok := ExtractXMP(out)
	if !ok {
		t.Fatal("ExtractXMP found no packet")
	}
	if !bytes.Equal(got, BuildXMP(m)) {
		t.Fatalf("ExtractXMP returned a different packet:\n got %s\nwant %s", got, BuildXMP(m))
	}
}

func TestInjectPNGRejectsNonPNG(t *testing.T) {
	if _, err := InjectPNG([]byte("not a png"), nil); err == nil {
		t.Fatal("InjectPNG accepted non-PNG input")
	}
}

func TestExtractXMPAbsent(t *testing.T) {
	if _, ok := ExtractXMP(encodeJPEG(t)); ok {
		t.Fatal("ExtractXMP found a packet in a bare JPEG")
	}
	if _, ok := ExtractXMP(encodePNG(t)); ok {
		t.Fatal("ExtractXMP found a packet in a bare PNG")
	}
}
