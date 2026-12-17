package sign

import (
	"bytes"
	"encoding/binary"
	"image"
)

// exifOrientationTag is the TIFF tag id that holds the EXIF orientation value.
const exifOrientationTag = 0x0112

// exifPrefix is the APP1 payload prefix that marks an EXIF segment in a JPEG.
var exifPrefix = []byte("Exif\x00\x00")

// ExifOrientation returns the orientation value 1..8 from the first APP1 Exif segment,
// reading little- or big-endian TIFF, or 1 when the JPEG has no such segment.
func ExifOrientation(jpegData []byte) int {
	payload := findExifPayload(jpegData)
	if payload == nil {
		return 1
	}
	value, _, ok := orientationEntry(payload[len(exifPrefix):])
	if !ok {
		return 1
	}
	return value
}

// ExtractExifSegment returns the first APP1 Exif payload with its orientation patched to 1,
// or nil when the JPEG has no Exif segment. The returned slice is always a fresh copy.
func ExtractExifSegment(jpegData []byte) []byte {
	payload := findExifPayload(jpegData)
	if payload == nil {
		return nil
	}
	out := make([]byte, len(payload))
	copy(out, payload)
	tiff := out[len(exifPrefix):]
	if _, offset, ok := orientationEntry(tiff); ok {
		order := tiffByteOrder(tiff)
		order.PutUint16(tiff[offset:offset+2], 1)
	}
	return out
}

// ApplyOrientation returns a copy of img transformed so it displays upright for the EXIF
// orientation value, or img unchanged for orientation 1 and any value outside 1..8.
func ApplyOrientation(img image.Image, orientation int) image.Image {
	if orientation <= 1 || orientation > 8 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	nw, nh := w, h
	if orientation >= 5 {
		nw, nh = h, w
	}
	out := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		for x := 0; x < nw; x++ {
			sx, sy := applyOrientationSource(x, y, w, h, orientation)
			out.Set(x, y, img.At(b.Min.X+sx, b.Min.Y+sy))
		}
	}
	return out
}

// findExifPayload returns the first APP1 Exif payload (starting with "Exif\x00\x00") in a JPEG.
func findExifPayload(jpegData []byte) []byte {
	if len(jpegData) < 2 || jpegData[0] != 0xFF || jpegData[1] != 0xD8 {
		return nil
	}
	i := 2
	for i+4 <= len(jpegData) {
		if jpegData[i] != 0xFF {
			return nil
		}
		marker := jpegData[i+1]
		if marker == 0xD8 || marker == 0xD9 || marker == 0xDA || (marker >= 0xD0 && marker <= 0xD7) {
			if marker == 0xDA {
				return nil
			}
			i += 2
			continue
		}
		if i+4 > len(jpegData) {
			return nil
		}
		length := int(binary.BigEndian.Uint16(jpegData[i+2 : i+4]))
		if length < 2 || i+2+length > len(jpegData) {
			return nil
		}
		payload := jpegData[i+4 : i+2+length]
		if marker == 0xE1 && bytes.HasPrefix(payload, exifPrefix) {
			return payload
		}
		i += 2 + length
	}
	return nil
}

// orientationEntry parses the orientation SHORT from a TIFF byte stream and reports its value
// and the byte offset of that value within tiff, or ok=false when the tag is absent.
func orientationEntry(tiff []byte) (int, int, bool) {
	order := tiffByteOrder(tiff)
	if order == nil || len(tiff) < 8 {
		return 0, -1, false
	}
	if order.Uint16(tiff[2:4]) != 42 {
		return 0, -1, false
	}
	ifdOffset := int(order.Uint32(tiff[4:8]))
	if ifdOffset+2 > len(tiff) {
		return 0, -1, false
	}
	n := int(order.Uint16(tiff[ifdOffset : ifdOffset+2]))
	for i := 0; i < n; i++ {
		start := ifdOffset + 2 + i*12
		if start+12 > len(tiff) {
			return 0, -1, false
		}
		entry := tiff[start : start+12]
		if order.Uint16(entry[0:2]) != exifOrientationTag {
			continue
		}
		if order.Uint16(entry[2:4]) != 3 { // SHORT type stores the value inline
			continue
		}
		return int(order.Uint16(entry[8:10])), start + 8, true
	}
	return 0, -1, false
}

// tiffByteOrder returns the byte order declared by a TIFF header, or nil when unrecognized.
func tiffByteOrder(tiff []byte) binary.ByteOrder {
	if len(tiff) < 2 {
		return nil
	}
	switch {
	case tiff[0] == 'I' && tiff[1] == 'I':
		return binary.LittleEndian
	case tiff[0] == 'M' && tiff[1] == 'M':
		return binary.BigEndian
	}
	return nil
}

// applyOrientationSource maps an output pixel back to its source pixel for the orientation value.
func applyOrientationSource(x, y, w, h, orientation int) (int, int) {
	switch orientation {
	case 2:
		return w - 1 - x, y
	case 3:
		return w - 1 - x, h - 1 - y
	case 4:
		return x, h - 1 - y
	case 5:
		return y, x
	case 6:
		return y, h - 1 - x
	case 7:
		return w - 1 - y, h - 1 - x
	case 8:
		return w - 1 - y, x
	}
	return x, y
}
