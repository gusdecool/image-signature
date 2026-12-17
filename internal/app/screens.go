package app

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // register the JPEG decoder for preview rendering
	_ "image/png"  // register the PNG decoder for preview rendering
	"math"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	xdraw "golang.org/x/image/draw"

	"github.com/gusdecool/image-signature/internal/sign"
)

// previewDebounce is the quiet period after a control change before the preview re-renders.
const previewDebounce = 120 * time.Millisecond

// previewWidth is the target width of the downscaled preview copy.
const previewWidth = 900

// status colors matching the approved mockup.
var (
	colorForeground = color.NRGBA{R: 0x22, G: 0x22, B: 0x22, A: 0xff}
	colorMuted      = color.NRGBA{R: 0x66, G: 0x66, B: 0x66, A: 0xff}
	colorSigned     = color.NRGBA{R: 0x15, G: 0x80, B: 0x3d, A: 0xff}
	colorError      = color.NRGBA{R: 0xb9, G: 0x1c, B: 0x1c, A: 0xff}
	colorSigning    = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	colorWarning    = color.NRGBA{R: 0xb4, G: 0x53, B: 0x09, A: 0xff}
)

// noThumb is a single transparent pixel shown for unsupported files.
var noThumb = image.NewRGBA(image.Rect(0, 0, 1, 1))

// editorUI holds the widgets of the editor screen so the app can update them
// without rebuilding the whole screen.
type editorUI struct {
	root        fyne.CanvasObject
	list        *widget.List
	preview     *canvas.Image
	previewMsg  *canvas.Text
	textEntry   *widget.Entry
	textHint    *widget.Label
	opacity     *widget.Slider
	opacityVal  *widget.Label
	size        *widget.Slider
	sizeVal     *widget.Label
	rotation    *widget.Slider
	rotationVal *widget.Label
	outLabel    *widget.Label
	signBtn     *widget.Button
}

// signingUI holds the widgets of the signing screen so progress can be updated live.
type signingUI struct {
	root   fyne.CanvasObject
	title  *widget.Label
	bar    *widget.ProgressBar
	list   *widget.List
	cancel *widget.Button
}

// imageRow is one row in the editor's image list.
type imageRow struct {
	widget.BaseWidget
	content *fyne.Container
	thumb   *canvas.Image
	name    *widget.Label
	status  *canvas.Text
	remove  *widget.Button
}

// newImageRow builds an empty image row with a thumbnail, name, status and remove button.
func newImageRow() *imageRow {
	r := &imageRow{
		thumb:  canvas.NewImageFromImage(nil),
		name:   widget.NewLabel(""),
		status: canvas.NewText("", colorMuted),
		remove: widget.NewButton("×", nil),
	}
	r.thumb.FillMode = canvas.ImageFillContain
	r.thumb.SetMinSize(fyne.NewSize(40, 28))
	r.name.Truncation = fyne.TextTruncateEllipsis
	r.status.TextSize = 12
	r.remove.Importance = widget.LowImportance
	r.content = container.NewBorder(nil, nil, r.thumb, r.remove, container.NewVBox(r.name, r.status))
	r.ExtendBaseWidget(r)
	return r
}

// CreateRenderer displays the row's contents inside the list.
func (r *imageRow) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(r.content)
}

// set populates the row from the given image.
func (r *imageRow) set(img *Image) {
	r.name.SetText(img.Name())
	r.status.Text = img.Status.String()
	r.status.Color = statusColor(img.Status)
	r.status.Refresh()
	if img.Status == StatusUnsupported {
		r.thumb.File = ""
		r.thumb.Image = noThumb
	} else {
		r.thumb.Image = nil
		r.thumb.File = img.Path
	}
	r.thumb.Refresh()
}

// signRow is one row in the signing screen's per-file status list.
type signRow struct {
	widget.BaseWidget
	content *fyne.Container
	name    *widget.Label
	status  *canvas.Text
}

// newSignRow builds an empty signing status row.
func newSignRow() *signRow {
	r := &signRow{
		name:   widget.NewLabel(""),
		status: canvas.NewText("Signing…", colorMuted),
	}
	r.name.Truncation = fyne.TextTruncateEllipsis
	r.status.TextSize = 12
	r.content = container.NewBorder(nil, nil, nil, r.status, r.name)
	r.ExtendBaseWidget(r)
	return r
}

// CreateRenderer displays the signing status inside the list.
func (r *signRow) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(r.content)
}

// set populates the row from the given image, using "Waiting" for ready files.
func (r *signRow) set(img *Image) {
	r.name.SetText(img.Name())
	r.status.Text = signingLabel(img.Status)
	r.status.Color = statusColor(img.Status)
	r.status.Refresh()
}

// statusColor returns the display color for a status.
func statusColor(s Status) color.Color {
	switch s {
	case StatusSigned:
		return colorSigned
	case StatusError, StatusUnsupported:
		return colorError
	case StatusSigning:
		return colorSigning
	default:
		return colorMuted
	}
}

// signingLabel returns the status text shown on the signing screen.
func signingLabel(s Status) string {
	switch s {
	case StatusReady:
		return "Waiting"
	case StatusSigning:
		return "Signing…"
	case StatusSigned:
		return "Signed"
	case StatusError:
		return "Error"
	default:
		return s.String()
	}
}

// buildFirstScreen returns the full-window drop zone shown before any image is loaded.
func (ap *App) buildFirstScreen() fyne.CanvasObject {
	drop := newDropZone(
		"Drop your images here",
		"or click to choose files • JPEG and PNG, or a whole folder.",
		ap.chooseFiles,
	)
	return container.NewPadded(drop)
}

// buildEditor returns the editor screen and its live widget references.
func (ap *App) buildEditor() *editorUI {
	s := ap.model.Settings()
	ui := &editorUI{}

	// Left panel: drop box, image list and clear-all button.
	more := widget.NewButton("Drop more images here\nor click to add", ap.chooseFiles)
	more.Alignment = widget.ButtonAlignCenter

	ui.list = widget.NewList(
		func() int { return ap.model.Len() },
		func() fyne.CanvasObject { return newImageRow() },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			img := ap.model.ImageAt(id)
			if img == nil {
				return
			}
			row := obj.(*imageRow)
			row.set(img)
			row.remove.OnTapped = func() { ap.removeImage(id) }
		},
	)
	ui.list.OnSelected = func(id widget.ListItemID) { ap.selectImage(id) }

	clearBtn := widget.NewButton("Clear all", ap.clearAll)
	left := container.NewBorder(more, clearBtn, nil, nil, ui.list)

	// Right panel: preview area and the two field groups.
	ui.preview = canvas.NewImageFromImage(nil)
	ui.preview.FillMode = canvas.ImageFillContain
	ui.preview.ScaleMode = canvas.ImageScaleSmooth
	ui.preview.SetMinSize(fyne.NewSize(0, 260))
	ui.previewMsg = canvas.NewText("", colorMuted)
	ui.previewMsg.Alignment = fyne.TextAlignCenter
	ui.previewMsg.TextSize = 18
	previewBG := canvas.NewRectangle(color.NRGBA{R: 0x22, G: 0x22, B: 0x22, A: 0xff})
	previewBG.CornerRadius = 8
	previewBox := container.NewStack(
		previewBG,
		ui.preview,
		ui.previewMsg,
	)

	ui.textEntry = widget.NewEntry()
	ui.textEntry.SetText(s.Text)
	ui.textHint = widget.NewLabel("Enter the signature text.")
	ui.textHint.TextStyle = fyne.TextStyle{Italic: true}

	ui.opacity = widget.NewSlider(5, 100)
	ui.opacity.Step = 1
	ui.opacity.Value = s.Opacity * 100
	ui.opacityVal = widget.NewLabel("")

	ui.size = widget.NewSlider(2, 20)
	ui.size.Step = 1
	ui.size.Value = s.SizePct
	ui.sizeVal = widget.NewLabel("")

	ui.rotation = widget.NewSlider(-90, 90)
	ui.rotation.Step = 1
	ui.rotation.Value = s.Rotation
	ui.rotationVal = widget.NewLabel("")

	colorSel := widget.NewSelect([]string{"White", "Black"}, nil)
	if s.White {
		colorSel.Selected = "White"
	} else {
		colorSel.Selected = "Black"
	}

	authorEntry := widget.NewEntry()
	authorEntry.SetText(s.Author)
	sourceEntry := widget.NewEntry()
	sourceEntry.SetText(s.Source)

	signature := newFieldset("Signature", widget.NewForm(
		widget.NewFormItem("Text", container.NewVBox(ui.textEntry, ui.textHint)),
		widget.NewFormItem("Opacity", container.NewBorder(nil, nil, nil, ui.opacityVal, ui.opacity)),
		widget.NewFormItem("Size", container.NewBorder(nil, nil, nil, ui.sizeVal, ui.size)),
		widget.NewFormItem("Rotation", container.NewBorder(nil, nil, nil, ui.rotationVal, ui.rotation)),
		widget.NewFormItem("Color", colorSel),
	))

	metadata := newFieldset("Metadata (optional)", widget.NewForm(
		widget.NewFormItem("Author", authorEntry),
		widget.NewFormItem("Source URL", sourceEntry),
	))

	right := container.NewVScroll(container.NewVBox(previewBox, container.NewGridWithColumns(2, signature, metadata)))

	// Bottom bar: output folder, choose button and the primary sign button.
	ui.outLabel = widget.NewLabel(s.OutputDir)
	ui.outLabel.Truncation = fyne.TextTruncateEllipsis
	chooseOut := widget.NewButton("Choose…", ap.chooseOutputDir)
	ui.signBtn = widget.NewButton("Sign 999 images", ap.startSigning)
	ui.signBtn.Importance = widget.HighImportance
	outRow := container.NewBorder(nil, nil, nil, chooseOut,
		container.NewBorder(nil, nil, widget.NewLabel("Output:"), nil, ui.outLabel))
	footerBody := container.NewBorder(nil, nil, nil, ui.signBtn, outRow)
	footer := container.NewStack(
		canvas.NewRectangle(colorPanel),
		container.NewPadded(footerBody),
	)

	body := container.NewHSplit(left, right)
	body.SetOffset(300.0 / 900.0)

	ui.root = container.NewBorder(nil, footer, nil, nil, body)

	// Wire the control callbacks after the widgets are built.
	ui.textEntry.OnChanged = func(t string) {
		ap.model.SetText(t)
		ap.saveSettings()
		ap.updateSignatureValidation()
		ap.schedulePreview()
	}
	ui.opacity.OnChanged = func(v float64) {
		ap.model.SetOpacity(v / 100)
		ap.saveSettings()
		ap.updateEditorValueLabels(ui)
		ap.schedulePreview()
	}
	ui.size.OnChanged = func(v float64) {
		ap.model.SetSizePct(v)
		ap.saveSettings()
		ap.updateEditorValueLabels(ui)
		ap.schedulePreview()
	}
	ui.rotation.OnChanged = func(v float64) {
		ap.model.SetRotation(v)
		ap.saveSettings()
		ap.updateEditorValueLabels(ui)
		ap.schedulePreview()
	}
	colorSel.OnChanged = func(v string) {
		ap.model.SetWhite(v == "White")
		ap.saveSettings()
		ap.schedulePreview()
	}
	authorEntry.OnChanged = func(v string) {
		ap.model.SetAuthor(v)
		ap.saveSettings()
	}
	sourceEntry.OnChanged = func(v string) {
		ap.model.SetSource(v)
		ap.saveSettings()
	}

	ap.updateEditorValueLabels(ui)
	return ui
}

// updateEditorValueLabels refreshes the slider value labels.
func (ap *App) updateEditorValueLabels(ui *editorUI) {
	ui.opacityVal.SetText(fmt.Sprintf("%d%%", int(math.Round(ui.opacity.Value))))
	ui.sizeVal.SetText(fmt.Sprintf("%d%%", int(math.Round(ui.size.Value))))
	ui.rotationVal.SetText(fmt.Sprintf("%d°", int(math.Round(ui.rotation.Value))))
}

// updateOutputLabel refreshes the output folder label.
func (ap *App) updateOutputLabel() {
	if ap.editor == nil {
		return
	}
	ap.editor.outLabel.SetText(truncate(ap.model.Settings().OutputDir, 40))
}

// updateSignatureValidation shows the empty-text error and disables the sign button when appropriate.
func (ap *App) updateSignatureValidation() {
	if ap.editor == nil {
		return
	}
	if signatureBlank(ap.model.Settings().Text) {
		ap.editor.textEntry.SetValidationError(errors.New("Enter the signature text."))
		ap.editor.textHint.Show()
	} else {
		ap.editor.textEntry.SetValidationError(nil)
		ap.editor.textHint.Hide()
	}
	ap.updateSignButton()
}

// updateSignButton refreshes the sign button label and enabled state.
func (ap *App) updateSignButton() {
	if ap.editor == nil {
		return
	}
	n := len(ap.model.Signable())
	ap.editor.signBtn.SetText(fmt.Sprintf("Sign %d image%s", n, plural(n)))
	if n == 0 || signatureBlank(ap.model.Settings().Text) {
		ap.editor.signBtn.Disable()
	} else {
		ap.editor.signBtn.Enable()
	}
}

// schedulePreview debounces a preview re-render after a control change.
func (ap *App) schedulePreview() {
	if ap.previewTimer != nil {
		ap.previewTimer.Stop()
	}
	ap.previewTimer = time.AfterFunc(previewDebounce, func() {
		fyne.Do(ap.renderPreview)
	})
}

// renderPreview draws the selected image with its signature into the preview area.
func (ap *App) renderPreview() {
	if ap.editor == nil {
		return
	}
	rendered, msg := renderPreviewImage(ap.model.Selected(), ap.model.Settings())
	if rendered != nil {
		ap.editor.preview.Image = rendered
	} else {
		// A transparent placeholder keeps the dark background visible without a
		// nil-image refresh error.
		ap.editor.preview.Image = noThumb
	}
	ap.editor.preview.Refresh()
	if msg == "" {
		ap.editor.previewMsg.Text = ""
		ap.editor.previewMsg.Hide()
	} else {
		ap.editor.previewMsg.Text = msg
		ap.editor.previewMsg.Show()
	}
}

// renderPreviewImage decodes img, applies EXIF orientation, downscales it and draws the signature.
// The second return is a message shown instead of the image when there is nothing to preview.
func renderPreviewImage(img *Image, s Settings) (image.Image, string) {
	if img == nil {
		return nil, "No image selected"
	}
	if img.Status == StatusUnsupported {
		return nil, "No preview: this file type is not supported"
	}
	data, err := os.ReadFile(img.Path)
	if err != nil {
		fyne.LogError("read preview", err)
		return nil, "Cannot read image"
	}
	decoded, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		fyne.LogError("decode preview", err)
		return nil, "Cannot read image"
	}
	if format == "jpeg" {
		decoded = sign.ApplyOrientation(decoded, sign.ExifOrientation(data))
	}
	return sign.Render(downscaleToWidth(decoded, previewWidth), s.Options()), ""
}

// downscaleToWidth scales src so its width is at most width, preserving aspect ratio.
func downscaleToWidth(src image.Image, width int) image.Image {
	b := src.Bounds()
	if b.Dx() <= width {
		return src
	}
	h := int(math.Round(float64(b.Dy()) * float64(width) / float64(b.Dx())))
	if h < 1 {
		h = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)
	return dst
}

// buildSigning returns the signing screen and its live widget references.
func (ap *App) buildSigning() *signingUI {
	ui := &signingUI{}

	ui.title = widget.NewLabel("")
	ui.title.TextStyle = fyne.TextStyle{Bold: true}
	ui.title.Alignment = fyne.TextAlignCenter

	ui.bar = widget.NewProgressBar()

	ui.list = widget.NewList(
		func() int { return len(ap.model.Signable()) },
		func() fyne.CanvasObject { return newSignRow() },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			imgs := ap.model.Signable()
			if id < 0 || int(id) >= len(imgs) {
				return
			}
			obj.(*signRow).set(imgs[id])
		},
	)

	ui.cancel = widget.NewButton("Cancel", ap.cancelSigning)

	top := container.NewVBox(ui.title, ui.bar)
	bottom := container.NewHBox(layout.NewSpacer(), ui.cancel, layout.NewSpacer())
	ui.root = container.NewPadded(container.NewBorder(top, bottom, nil, nil, ui.list))
	return ui
}

// updateSigningScreen refreshes the signing title, progress bar and per-file list.
func (ap *App) updateSigningScreen() {
	if ap.signing == nil {
		return
	}
	imgs := ap.model.Signable()
	total := len(imgs)
	done := 0
	for _, img := range imgs {
		switch img.Status {
		case StatusSigned, StatusError:
			done++
		}
	}
	pos := done + 1
	if pos > total {
		pos = total
	}
	if total == 0 {
		ap.signing.title.SetText("Signing…")
		ap.signing.bar.SetValue(0)
	} else {
		ap.signing.title.SetText(fmt.Sprintf("Signing %d of %d…", pos, total))
		ap.signing.bar.SetValue(float64(done) / float64(total))
	}
	ap.signing.list.Refresh()
}

// buildDone returns the result screen summarizing a finished signing run.
func (ap *App) buildDone(res RunResult) fyne.CanvasObject {
	title := canvas.NewText("", colorForeground)
	title.TextSize = 22
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter
	if res.Failed == 0 {
		title.Text = fmt.Sprintf("All %d images signed", res.Signed)
	} else {
		title.Text = fmt.Sprintf("%d signed, %d failed", res.Signed, res.Failed)
		title.Color = colorWarning
	}

	rows := make([]fyne.CanvasObject, 0, len(ap.model.Signable()))
	for _, img := range ap.model.Signable() {
		var detail string
		var col color.Color
		switch img.Status {
		case StatusSigned:
			detail = filepath.Base(img.OutPath)
			col = colorSigned
		case StatusError:
			detail = img.Err
			col = colorError
		default:
			continue
		}
		rows = append(rows, resultRow(img.Name(), detail, col))
	}
	list := container.NewVScroll(container.NewVBox(rows...))
	list.SetMinSize(fyne.NewSize(520, 190))
	listBG := canvas.NewRectangle(colorWhite)
	listBG.CornerRadius = 8
	listCard := container.NewStack(listBG, container.NewPadded(list))

	openBtn := widget.NewButton("Open output folder", ap.openOutputFolder)
	openBtn.Importance = widget.HighImportance
	backBtn := widget.NewButton("Back to editor", ap.showEditor)
	newBtn := widget.NewButton("Sign more images", ap.clearAll)
	btns := container.NewHBox(openBtn, backBtn, newBtn)

	note := canvas.NewText(fmt.Sprintf("Saved in %s. Originals were not changed.",
		truncate(ap.model.Settings().OutputDir, 40)), colorMuted)
	note.TextSize = 12
	note.Alignment = fyne.TextAlignCenter

	return container.NewPadded(container.NewVBox(
		layout.NewSpacer(),
		container.NewCenter(title),
		container.NewCenter(listCard),
		container.NewCenter(btns),
		container.NewCenter(note),
		layout.NewSpacer(),
		container.NewCenter(ap.creditLine()),
	))
}

// resultRow builds one line of the result list: the image name and its output name or error.
func resultRow(name, detail string, col color.Color) fyne.CanvasObject {
	nameLabel := widget.NewLabel(name)
	nameLabel.Truncation = fyne.TextTruncateEllipsis
	det := canvas.NewText(truncate(detail, 80), col)
	det.TextSize = 12
	return container.NewBorder(nil, nil, nil, det, nameLabel)
}

// truncate shortens s to at most n runes, appending an ellipsis when cut.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// creditLine builds the "Created by gusdecool at <link>" credit shown on the result screens.
func (ap *App) creditLine() fyne.CanvasObject {
	u, err := url.Parse(creditURL)
	if err != nil {
		return widget.NewLabel("Created by gusdecool.")
	}
	return container.NewHBox(
		widget.NewLabel("Created by gusdecool at "),
		widget.NewHyperlink(creditURL, u),
	)
}
