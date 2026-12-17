package app

import (
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// dropZone is the large dashed drop area shown on the first screen. Clicking it
// opens the file chooser, matching the mockup's full-window drop zone.
type dropZone struct {
	widget.BaseWidget
	title  string
	detail string
	onTap  func()
}

// newDropZone builds a drop area with the given centered title and detail text.
func newDropZone(title, detail string, onTap func()) *dropZone {
	d := &dropZone{title: title, detail: detail, onTap: onTap}
	d.ExtendBaseWidget(d)
	return d
}

// Tapped opens the file chooser when the drop zone is clicked.
func (d *dropZone) Tapped(*fyne.PointEvent) {
	if d.onTap != nil {
		d.onTap()
	}
}

// CreateRenderer returns the renderer that draws the dashed panel and labels.
func (d *dropZone) CreateRenderer() fyne.WidgetRenderer {
	title := canvas.NewText(d.title, colorForeground)
	title.TextSize = 22
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter

	detail := canvas.NewText(d.detail, colorMuted)
	detail.TextSize = 13
	detail.Alignment = fyne.TextAlignCenter

	bg := canvas.NewRaster(dropBackground)
	return &dropZoneRenderer{
		objects: []fyne.CanvasObject{bg, title, detail},
		title:   title,
		detail:  detail,
		bg:      bg,
	}
}

// dropZoneRenderer lays out the dashed panel and centers the two labels.
type dropZoneRenderer struct {
	objects []fyne.CanvasObject
	title   *canvas.Text
	detail  *canvas.Text
	bg      *canvas.Raster
}

// Destroy releases nothing; the renderer has no external resources.
func (r *dropZoneRenderer) Destroy() {}

// Objects returns the objects to draw, background first then the labels on top.
func (r *dropZoneRenderer) Objects() []fyne.CanvasObject { return r.objects }

// Refresh repaints the labels and background.
func (r *dropZoneRenderer) Refresh() {
	canvas.Refresh(r.title)
	canvas.Refresh(r.detail)
	canvas.Refresh(r.bg)
}

// Layout positions the labels centered inside the panel.
func (r *dropZoneRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))

	t := r.title.MinSize()
	d := r.detail.MinSize()
	const gap = float32(8)
	total := t.Height + gap + d.Height
	top := (size.Height - total) / 2
	if top < 0 {
		top = 0
	}

	r.title.Resize(fyne.NewSize(size.Width, t.Height))
	r.title.Move(fyne.NewPos(0, top))
	r.detail.Resize(fyne.NewSize(size.Width, d.Height))
	r.detail.Move(fyne.NewPos(0, top+t.Height+gap))
}

// MinSize returns the smallest size that fits the two labels with a margin.
func (r *dropZoneRenderer) MinSize() fyne.Size {
	t := r.title.MinSize()
	d := r.detail.MinSize()
	return fyne.NewSize(max(t.Width, d.Width)+16, t.Height+d.Height+24)
}

// dropBackground renders the drop zone background: a light rounded panel with a
// dashed border, sized to the widget.
func dropBackground(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if w < 12 || h < 12 {
		return img
	}

	const inset = 5
	x0, y0 := inset, inset
	x1, y1 := w-inset-1, h-inset-1

	fillRoundedRect(img, x0, y0, x1, y1, 14, color.RGBA{R: 0xee, G: 0xf0, B: 0xf4, A: 0xff})
	dashedRect(img, x0, y0, x1, y1, 14, 3, 12, 8, color.RGBA{R: 0x8a, G: 0x93, B: 0xa3, A: 0xff})
	return img
}

// fillRoundedRect fills a rounded rectangle with color c between the inclusive
// points (x0,y0) and (x1,y1).
func fillRoundedRect(img *image.RGBA, x0, y0, x1, y1, radius int, c color.RGBA) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if !insideRounded(x, y, x0, y0, x1, y1, radius) {
				continue
			}
			img.SetRGBA(x, y, c)
		}
	}
}

// dashedRect draws a dashed rounded border of the given thickness along the
// rounded rectangle boundary.
func dashedRect(img *image.RGBA, x0, y0, x1, y1, radius, thickness, dash, gap int, c color.RGBA) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if !insideRounded(x, y, x0, y0, x1, y1, radius) {
				continue
			}
			// The border is the band between the outer rounded rect and the inner one.
			if !insideRounded(x, y, x0+thickness, y0+thickness, x1-thickness, y1-thickness, radius-thickness) {
				if edgeDash(x, y, x0, y0, x1, y1, dash, gap) {
					img.SetRGBA(x, y, c)
				}
			}
		}
	}
}

// insideRounded reports whether (x,y) lies inside the rounded rectangle.
func insideRounded(x, y, x0, y0, x1, y1, radius int) bool {
	if x < x0 || x > x1 || y < y0 || y > y1 {
		return false
	}
	if radius <= 0 {
		return true
	}
	// Only the four corner circles can exclude a point inside the bounding box.
	cx, cy := x, y
	switch {
	case x < x0+radius && y < y0+radius:
		cx, cy = x0+radius, y0+radius
	case x > x1-radius && y < y0+radius:
		cx, cy = x1-radius, y0+radius
	case x < x0+radius && y > y1-radius:
		cx, cy = x0+radius, y1-radius
	case x > x1-radius && y > y1-radius:
		cx, cy = x1-radius, y1-radius
	default:
		return true
	}
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= radius*radius
}

// edgeDash reports whether a border pixel at (x,y) falls on a dash rather than a
// gap, measured around the rectangle perimeter.
func edgeDash(x, y, x0, y0, x1, y1, dash, gap int) bool {
	period := dash + gap
	var pos int
	switch {
	case y == y0: // top edge
		pos = x - x0
	case x == x1: // right edge
		pos = (x1 - x0) + (y - y0)
	case y == y1: // bottom edge
		pos = (x1 - x0) + (y1 - y0) + (x1 - x)
	default: // left edge
		pos = (x1 - x0) + (y1 - y0) + (x1 - x0) + (y1 - y)
	}
	return pos%period < dash
}
