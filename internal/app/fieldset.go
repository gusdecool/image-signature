package app

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// fieldset renders a titled, bordered group of controls like an HTML fieldset,
// with a small bold heading sitting on the top border.
type fieldset struct {
	widget.BaseWidget
	title string
	body  fyne.CanvasObject
}

// newFieldset builds a fieldset with the given title and body content.
func newFieldset(title string, body fyne.CanvasObject) *fieldset {
	f := &fieldset{title: title, body: body}
	f.ExtendBaseWidget(f)
	return f
}

// CreateRenderer returns the renderer that draws the border, heading and body.
func (f *fieldset) CreateRenderer() fyne.WidgetRenderer {
	border := canvas.NewRectangle(color.Transparent)
	border.StrokeColor = colorBorder
	border.StrokeWidth = 1
	border.CornerRadius = 8

	heading := canvas.NewText(f.title, colorForeground)
	heading.TextSize = 14
	heading.TextStyle = fyne.TextStyle{Bold: true}

	headingBG := canvas.NewRectangle(colorWindowBG)

	return &fieldsetRenderer{
		objects:   []fyne.CanvasObject{border, headingBG, heading, f.body},
		border:    border,
		headingBG: headingBG,
		heading:   heading,
		fieldset:  f,
	}
}

// fieldsetRenderer lays out the border, the legend-like heading and the body.
type fieldsetRenderer struct {
	objects   []fyne.CanvasObject
	border    *canvas.Rectangle
	headingBG *canvas.Rectangle
	heading   *canvas.Text
	fieldset  *fieldset
}

// Destroy releases nothing; the renderer has no external resources.
func (r *fieldsetRenderer) Destroy() {}

// Objects returns the objects to draw in z-order: border, heading mask, heading, body.
func (r *fieldsetRenderer) Objects() []fyne.CanvasObject { return r.objects }

// Refresh reapplies the current theme colors to the border and heading.
func (r *fieldsetRenderer) Refresh() {
	r.border.StrokeColor = colorBorder
	r.border.Refresh()
	r.headingBG.FillColor = colorWindowBG
	r.headingBG.Refresh()
	r.heading.Color = colorForeground
	r.heading.Refresh()
}

// Layout places the body inside the border with the heading overlapping the top edge.
func (r *fieldsetRenderer) Layout(size fyne.Size) {
	r.border.Resize(size)
	r.border.Move(fyne.NewPos(0, 0))

	pad := r.fieldset.Theme().Size(theme.SizeNameInnerPadding)
	hs := r.heading.MinSize()

	r.heading.Resize(hs)
	r.heading.Move(fyne.NewPos(pad+6, 0))
	r.headingBG.Resize(fyne.NewSize(hs.Width+8, hs.Height))
	r.headingBG.Move(fyne.NewPos(pad+2, 0))

	r.fieldset.body.Move(fyne.NewPos(pad, hs.Height+pad))
	r.fieldset.body.Resize(fyne.NewSize(size.Width-pad*2, size.Height-hs.Height-pad*2))
}

// MinSize returns the size needed for the heading plus the body with padding.
func (r *fieldsetRenderer) MinSize() fyne.Size {
	hs := r.heading.MinSize()
	body := r.fieldset.body.MinSize()
	pad := r.fieldset.Theme().Size(theme.SizeNameInnerPadding)
	return fyne.NewSize(body.Width+pad*2, hs.Height+body.Height+pad*2)
}
