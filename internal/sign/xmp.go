package sign

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"hash/crc32"
)

const (
	// xpacketBegin opens the XMP packet and declares the UTF-8 byte order mark.
	xpacketBegin = "<?xpacket begin=\"\uFEFF\" id=\"W5M0MpCehiHzreSzNTczkc9d\"?>"
	// xpacketEnd closes the XMP packet.
	xpacketEnd = "<?xpacket end=\"w\"?>"
	// xmpNamespace is the APP1 payload prefix that marks an XMP packet in a JPEG.
	xmpNamespace = "http://ns.adobe.com/xap/1.0/\x00"
	// xmpChunkKeyword is the iTXt keyword that carries an XMP packet in a PNG.
	xmpChunkKeyword = "XML:com.adobe.xmp"
)

// maxSegmentPayload is the largest APP1 payload that fits the 16-bit segment length field.
const maxSegmentPayload = 65533

// pngSignature is the 8-byte magic that opens every PNG file.
var pngSignature = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

// BuildXMP builds a self-contained XMP packet holding the non-empty metadata fields.
// Author maps to dc:creator, Source to dc:source and Rights to dc:rights; text is XML-escaped.
func BuildXMP(m Meta) []byte {
	var b bytes.Buffer
	b.WriteString(xpacketBegin)
	b.WriteString("\n<x:xmpmeta xmlns:x=\"adobe:ns:meta/\">\n")
	b.WriteString("<rdf:RDF xmlns:rdf=\"http://www.w3.org/1999/02/22-rdf-syntax-ns#\">\n")
	b.WriteString("<rdf:Description rdf:about=\"\" xmlns:dc=\"http://purl.org/dc/elements/1.1/\">\n")
	if m.Author != "" {
		b.WriteString("<dc:creator>")
		b.WriteString(escapeXML(m.Author))
		b.WriteString("</dc:creator>\n")
	}
	if m.Source != "" {
		b.WriteString("<dc:source>")
		b.WriteString(escapeXML(m.Source))
		b.WriteString("</dc:source>\n")
	}
	if m.Rights != "" {
		b.WriteString("<dc:rights>")
		b.WriteString(escapeXML(m.Rights))
		b.WriteString("</dc:rights>\n")
	}
	b.WriteString("</rdf:Description>\n</rdf:RDF>\n</x:xmpmeta>\n")
	b.WriteString(xpacketEnd)
	return b.Bytes()
}

// InjectJPEG inserts an APP1 Exif segment and an APP1 XMP segment right after the SOI marker.
// The Exif segment is added only when exifSegment is non-empty and the XMP segment only when xmp is non-empty.
func InjectJPEG(jpegData, exifSegment, xmp []byte) ([]byte, error) {
	if len(jpegData) < 2 || jpegData[0] != 0xFF || jpegData[1] != 0xD8 {
		return nil, errors.New("sign: not a JPEG")
	}
	var segments []byte
	if len(exifSegment) > 0 {
		if len(exifSegment) > maxSegmentPayload {
			return nil, errors.New("sign: EXIF segment too large")
		}
		segments = append(segments, app1Segment(exifSegment)...)
	}
	if len(xmp) > 0 {
		payload := make([]byte, 0, len(xmpNamespace)+len(xmp))
		payload = append(payload, xmpNamespace...)
		payload = append(payload, xmp...)
		if len(payload) > maxSegmentPayload {
			return nil, errors.New("sign: XMP segment too large")
		}
		segments = append(segments, app1Segment(payload)...)
	}
	if len(segments) == 0 {
		return append([]byte(nil), jpegData...), nil
	}
	out := make([]byte, 0, len(jpegData)+len(segments))
	out = append(out, jpegData[:2]...)
	out = append(out, segments...)
	out = append(out, jpegData[2:]...)
	return out, nil
}

// InjectPNG inserts an iTXt chunk carrying the XMP packet right after the IHDR chunk.
// It returns a copy of the input when xmp is empty, and reports an error for non-PNG data.
func InjectPNG(pngData, xmp []byte) ([]byte, error) {
	if len(pngData) < 8 || !bytes.Equal(pngData[:8], pngSignature) {
		return nil, errors.New("sign: not a PNG")
	}
	if len(pngData) < 8+8 {
		return nil, errors.New("sign: PNG too short for IHDR")
	}
	length := int(binary.BigEndian.Uint32(pngData[8:12]))
	chunkType := string(pngData[12:16])
	if chunkType != "IHDR" {
		return nil, errors.New("sign: first PNG chunk is not IHDR")
	}
	ihdrEnd := 8 + 12 + length
	if ihdrEnd > len(pngData) {
		return nil, errors.New("sign: PNG IHDR truncated")
	}
	if len(xmp) == 0 {
		return append([]byte(nil), pngData...), nil
	}
	itxt := buildITXt(xmp)
	out := make([]byte, 0, ihdrEnd+len(itxt)+len(pngData)-ihdrEnd)
	out = append(out, pngData[:ihdrEnd]...)
	out = append(out, itxt...)
	out = append(out, pngData[ihdrEnd:]...)
	return out, nil
}

// ExtractXMP reads the XMP packet back out of a JPEG or PNG byte stream.
// The second return value reports whether a packet was found.
func ExtractXMP(data []byte) ([]byte, bool) {
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xD8 {
		return extractXMPJPEG(data)
	}
	if len(data) >= 8 && bytes.Equal(data[:8], pngSignature) {
		return extractXMPPNG(data)
	}
	return nil, false
}

// app1Segment wraps payload as a complete JPEG APP1 marker, length field included.
func app1Segment(payload []byte) []byte {
	seg := make([]byte, 4+len(payload))
	seg[0] = 0xFF
	seg[1] = 0xE1
	binary.BigEndian.PutUint16(seg[2:4], uint16(len(payload)+2))
	copy(seg[4:], payload)
	return seg
}

// buildITXt builds a complete uncompressed iTXt PNG chunk holding the XMP packet.
func buildITXt(xmp []byte) []byte {
	data := make([]byte, 0, len(xmpChunkKeyword)+5+len(xmp))
	data = append(data, xmpChunkKeyword...)
	data = append(data, 0) // keyword terminator
	data = append(data, 0) // compression flag: uncompressed
	data = append(data, 0) // compression method
	data = append(data, 0) // language tag (empty)
	data = append(data, 0) // translated keyword (empty)
	data = append(data, xmp...)

	chunk := make([]byte, 12+len(data))
	binary.BigEndian.PutUint32(chunk[0:4], uint32(len(data)))
	copy(chunk[4:8], "iTXt")
	copy(chunk[8:], data)
	binary.BigEndian.PutUint32(chunk[8+len(data):], crc32.ChecksumIEEE(chunk[4:8+len(data)]))
	return chunk
}

// extractXMPJPEG scans a JPEG's APP1 segments for the XMP namespace and returns the packet after it.
func extractXMPJPEG(data []byte) ([]byte, bool) {
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xFF {
			return nil, false
		}
		marker := data[i+1]
		// Standalone markers and SOS carry no payload we can scan after them.
		if marker == 0xD8 || marker == 0xD9 || marker == 0xDA || (marker >= 0xD0 && marker <= 0xD7) {
			if marker == 0xDA {
				return nil, false
			}
			i += 2
			continue
		}
		if i+4 > len(data) {
			return nil, false
		}
		length := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if length < 2 || i+2+length > len(data) {
			return nil, false
		}
		payload := data[i+4 : i+2+length]
		if marker == 0xE1 && bytes.HasPrefix(payload, []byte(xmpNamespace)) {
			return append([]byte(nil), payload[len(xmpNamespace):]...), true
		}
		i += 2 + length
	}
	return nil, false
}

// extractXMPPNG scans a PNG's chunks for an iTXt chunk whose keyword is the XMP keyword.
func extractXMPPNG(data []byte) ([]byte, bool) {
	i := 8
	for i+12 <= len(data) {
		length := int(binary.BigEndian.Uint32(data[i : i+4]))
		chunkType := string(data[i+4 : i+8])
		if i+12+length > len(data) {
			return nil, false
		}
		if chunkType == "iTXt" {
			if keyword, text, ok := parseITXt(data[i+8 : i+8+length]); ok && keyword == xmpChunkKeyword {
				return append([]byte(nil), text...), true
			}
		}
		i += 12 + length
	}
	return nil, false
}

// parseITXt decodes an uncompressed iTXt chunk into its keyword and text payload.
func parseITXt(data []byte) (string, []byte, bool) {
	idx := bytes.IndexByte(data, 0)
	if idx < 0 {
		return "", nil, false
	}
	keyword := string(data[:idx])
	rest := data[idx+1:]
	if len(rest) < 3 {
		return "", nil, false
	}
	if rest[0] != 0 || rest[1] != 0 {
		return "", nil, false // only uncompressed iTXt is supported
	}
	rest = rest[2:]
	idx = bytes.IndexByte(rest, 0)
	if idx < 0 {
		return "", nil, false
	}
	rest = rest[idx+1:]
	idx = bytes.IndexByte(rest, 0)
	if idx < 0 {
		return "", nil, false
	}
	return keyword, rest[idx+1:], true
}

// escapeXML escapes a string for safe inclusion as XML text content.
func escapeXML(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s))
	return b.String()
}
