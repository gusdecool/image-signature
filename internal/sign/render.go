package sign

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"
)

// boldOnce guards the one-time parse of the embedded Go Bold font.
var boldOnce sync.Once

// bold is the parsed Go Bold font, shared by every Render call.
var bold *opentype.Font

// boldFont parses the embedded Go Bold font once and returns it. A parse
// failure panics because the font is compiled into the binary, so a failure
// means the build itself is broken.
func boldFont() *opentype.Font {
	boldOnce.Do(func() {
		f, err := opentype.Parse(gobold.TTF)
		if err != nil {
			panic("sign: parse embedded Go Bold font: " + err.Error())
		}
		bold = f
	})
	return bold
}

// Render copies src into an RGBA image and draws o.Text centered, rotated by
// o.Rotation degrees (positive is clockwise on screen). Empty text returns the
// plain copy.
func Render(src image.Image, o Options) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)

	if o.Text == "" || o.Opacity <= 0 {
		return dst
	}

	face, err := newFace(fontSizePx(o.SizePct, b.Dx()))
	if err != nil {
		panic("sign: create face: " + err.Error())
	}
	layer := textLayer(face, o)
	if layer.Bounds().Empty() {
		return dst
	}
	composite(dst, layer, o.Rotation)
	return dst
}

// fontSizePx converts the size percent (of the image width) to a font size in
// pixels.
func fontSizePx(sizePct float64, width int) float64 {
	return sizePct / 100 * float64(width)
}

// newFace returns a font.Face for the embedded Go Bold font at the given size
// in pixels.
func newFace(sizePx float64) (font.Face, error) {
	return opentype.NewFace(boldFont(), &opentype.FaceOptions{
		Size:    sizePx,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

// textLayer renders the signature text into a tightly fitting transparent RGBA
// layer, using white or black with the requested opacity.
func textLayer(face font.Face, o Options) *image.RGBA {
	alpha := uint8(math.Round(clampUnit(o.Opacity) * 255))
	col := color.NRGBA{R: 0, G: 0, B: 0, A: alpha}
	if o.White {
		col = color.NRGBA{R: 255, G: 255, B: 255, A: alpha}
	}

	bounds, _ := font.BoundString(face, o.Text)
	w := bounds.Max.X.Ceil() - bounds.Min.X.Floor()
	h := bounds.Max.Y.Ceil() - bounds.Min.Y.Floor()
	if w <= 0 || h <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 0, 0))
	}

	layer := image.NewRGBA(image.Rect(0, 0, w, h))
	d := &font.Drawer{
		Dst:  layer,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.Point26_6{X: -bounds.Min.X, Y: -bounds.Min.Y},
	}
	d.DrawString(o.Text)
	return layer
}

// composite draws layer onto dst centered and rotated by rotation degrees
// (positive is clockwise on screen) about the layer center.
func composite(dst *image.RGBA, layer *image.RGBA, rotation float64) {
	rad := rotation * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)

	cx := float64(dst.Bounds().Dx()) / 2
	cy := float64(dst.Bounds().Dy()) / 2
	lx := float64(layer.Bounds().Dx()) / 2
	ly := float64(layer.Bounds().Dy()) / 2

	// m maps layer (source) points to image (destination) points: translate to
	// the image center, then rotate clockwise-on-screen about the layer center.
	m := f64.Aff3{
		cos, -sin, cx - cos*lx + sin*ly,
		sin, cos, cy - sin*lx - cos*ly,
	}
	xdraw.ApproxBiLinear.Transform(dst, m, layer, layer.Bounds(), xdraw.Over, nil)
}

// clampUnit clamps v to the inclusive range [0, 1].
func clampUnit(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
