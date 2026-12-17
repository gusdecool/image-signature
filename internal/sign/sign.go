package sign

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
)

// jpegQuality is the quality of signed JPEG output.
const jpegQuality = 92

// SignFile signs one image and writes the copy into outDir, returning the output path. The original is never
// changed, and an existing output file is never overwritten.
func SignFile(srcPath, outDir string, o Options, m Meta) (string, error) {
	// Read and decode the original.
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", srcPath, err)
	}
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("decode %s: %w", srcPath, err)
	}

	// Make JPEG pixels upright, so the signature is horizontal for the viewer, and keep EXIF with orientation reset.
	var exifSegment []byte
	if format == "jpeg" {
		img = ApplyOrientation(img, ExifOrientation(data))
		exifSegment = ExtractExifSegment(data)
	}

	// Draw the signature and encode in the original format.
	var buf bytes.Buffer
	signed := Render(img, o)
	switch format {
	case "jpeg":
		err = jpeg.Encode(&buf, signed, &jpeg.Options{Quality: jpegQuality})
	case "png":
		err = png.Encode(&buf, signed)
	default:
		err = errors.New("unsupported format " + format)
	}
	if err != nil {
		return "", fmt.Errorf("encode %s: %w", srcPath, err)
	}

	// Add metadata.
	out := buf.Bytes()
	var xmp []byte
	if !m.Empty() {
		xmp = BuildXMP(m)
	}
	if format == "jpeg" {
		out, err = InjectJPEG(out, exifSegment, xmp)
	} else if xmp != nil {
		out, err = InjectPNG(out, xmp)
	}
	if err != nil {
		return "", fmt.Errorf("metadata %s: %w", srcPath, err)
	}

	// Write to a new, never-overwritten file.
	f, err := CreateOutput(outDir, srcPath)
	if err != nil {
		return "", err
	}
	if _, err = f.Write(out); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", fmt.Errorf("write %s: %w", f.Name(), err)
	}
	if err = f.Close(); err != nil {
		return "", fmt.Errorf("close %s: %w", f.Name(), err)
	}
	return f.Name(), nil
}
