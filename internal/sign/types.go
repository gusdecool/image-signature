// Package sign draws a text signature on images and writes the result with metadata.
package sign

// Options is how the signature is drawn.
type Options struct {
	Text     string  // signature text; empty draws nothing
	Opacity  float64 // 0..1
	SizePct  float64 // font size as a percent of the image width
	Rotation float64 // degrees, positive is clockwise on screen
	White    bool    // white text when true, black otherwise
}

// Meta is the source information written into each output file as XMP.
type Meta struct {
	Author string // dc:creator
	Source string // dc:source (URL)
	Rights string // dc:rights (the signature text)
}

// Empty reports whether no metadata field is set.
func (m Meta) Empty() bool { return m.Author == "" && m.Source == "" && m.Rights == "" }
