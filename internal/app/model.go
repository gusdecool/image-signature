// Package app wires the Fyne user interface of the image-signature tool to the
// signing engine in internal/sign.
package app

import (
	"context"
	"path/filepath"
	"sync"

	"github.com/gusdecool/image-signature/internal/sign"
)

// Status is the processing state of one image in the intake list.
type Status int

const (
	// StatusReady means the image is loaded and waiting to be signed.
	StatusReady Status = iota
	// StatusSigning means the image is being signed right now.
	StatusSigning
	// StatusSigned means the image was signed without error.
	StatusSigned
	// StatusError means signing the image failed.
	StatusError
	// StatusUnsupported means the file is not a JPEG or PNG and cannot be signed.
	StatusUnsupported
)

// String returns the human-readable status label shown in the UI.
func (s Status) String() string {
	switch s {
	case StatusReady:
		return "Ready"
	case StatusSigning:
		return "Signing…"
	case StatusSigned:
		return "Signed"
	case StatusError:
		return "Error"
	case StatusUnsupported:
		return "Not supported"
	default:
		return "Unknown"
	}
}

// Image is one file in the intake list.
type Image struct {
	Path    string // absolute path of the source file
	Status  Status
	Err     string // error text when Status is StatusError
	OutPath string // written output path once signing succeeds
}

// Name returns the base file name of the image path.
func (i *Image) Name() string { return filepath.Base(i.Path) }

// Settings holds the user's signature, metadata and output choices.
type Settings struct {
	Text      string  // signature text; empty means nothing is drawn
	Opacity   float64 // 0..1
	SizePct   float64 // font size as a percent of the image width
	Rotation  float64 // degrees, positive is clockwise on screen
	White     bool    // white text when true, black otherwise
	Author    string  // optional dc:creator metadata
	Source    string  // optional dc:source metadata URL
	OutputDir string  // folder that receives the signed copies
}

// DefaultSettings returns the first-run settings: "(c) " text, 40% opacity, 8%
// size, -30 degrees rotation, white text and no metadata.
func DefaultSettings() Settings {
	return Settings{Text: "(c) ", Opacity: 0.40, SizePct: 8, Rotation: -30, White: true}
}

// Options converts the settings to the signing engine's draw options.
func (s Settings) Options() sign.Options {
	return sign.Options{
		Text:     s.Text,
		Opacity:  s.Opacity,
		SizePct:  s.SizePct,
		Rotation: s.Rotation,
		White:    s.White,
	}
}

// Meta converts the settings to the signing engine's metadata, with the
// signature text recorded as the rights field.
func (s Settings) Meta() sign.Meta {
	return sign.Meta{Author: s.Author, Source: s.Source, Rights: s.Text}
}

// SignFn signs one image and returns its output path. It matches sign.SignFile
// so tests can substitute a fake that never touches the disk.
type SignFn func(srcPath, outDir string, o sign.Options, m sign.Meta) (string, error)

// Model holds the image list and settings. It is pure Go with no widgets, so
// it is unit tested without a Fyne driver. All methods are safe for concurrent
// use from the UI thread and the signing goroutine.
type Model struct {
	mu        sync.Mutex
	images    []*Image
	selected  int
	settings  Settings
	signFn    SignFn
	onChanged func()
}

// NewModel returns an empty model that signs files with signFn.
func NewModel(signFn SignFn) *Model {
	return &Model{signFn: signFn, settings: DefaultSettings()}
}

// SetOnChanged registers a callback fired after a structural change. It may be
// called from any goroutine; the callback runs outside any lock.
func (m *Model) SetOnChanged(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onChanged = fn
}

// Len returns the number of images in the list.
func (m *Model) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.images)
}

// Images returns a snapshot of the image list.
func (m *Model) Images() []*Image {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*Image, len(m.images))
	copy(out, m.images)
	return out
}

// ImageAt returns the image at index i, or nil when out of range.
func (m *Model) ImageAt(i int) *Image {
	m.mu.Lock()
	defer m.mu.Unlock()
	if i < 0 || i >= len(m.images) {
		return nil
	}
	return m.images[i]
}

// Selected returns the selected image, or nil when the list is empty.
func (m *Model) Selected() *Image {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.selected < 0 || m.selected >= len(m.images) {
		return nil
	}
	return m.images[m.selected]
}

// SelectedIndex returns the index of the selected image, or -1 when empty.
func (m *Model) SelectedIndex() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.selected < 0 || m.selected >= len(m.images) {
		return -1
	}
	return m.selected
}

// Select sets the selected image by index, clamped to the valid range.
func (m *Model) Select(i int) {
	m.mu.Lock()
	if i < 0 || i >= len(m.images) || i == m.selected {
		m.mu.Unlock()
		return
	}
	m.selected = i
	cb := m.onChanged
	m.mu.Unlock()
	notify(cb)
}

// Settings returns a copy of the current settings.
func (m *Model) Settings() Settings {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.settings
}

// SetSettings replaces the whole settings block without notifying.
func (m *Model) SetSettings(s Settings) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settings = s
}

// SetText updates the signature text.
func (m *Model) SetText(v string) { m.updateSettings(func(s *Settings) { s.Text = v }) }

// SetOpacity updates the signature opacity in the 0..1 range.
func (m *Model) SetOpacity(v float64) { m.updateSettings(func(s *Settings) { s.Opacity = v }) }

// SetSizePct updates the signature size as a percent of the image width.
func (m *Model) SetSizePct(v float64) { m.updateSettings(func(s *Settings) { s.SizePct = v }) }

// SetRotation updates the signature rotation in degrees.
func (m *Model) SetRotation(v float64) { m.updateSettings(func(s *Settings) { s.Rotation = v }) }

// SetWhite updates whether the signature is white or black.
func (m *Model) SetWhite(v bool) { m.updateSettings(func(s *Settings) { s.White = v }) }

// SetAuthor updates the optional author metadata.
func (m *Model) SetAuthor(v string) { m.updateSettings(func(s *Settings) { s.Author = v }) }

// SetSource updates the optional source URL metadata.
func (m *Model) SetSource(v string) { m.updateSettings(func(s *Settings) { s.Source = v }) }

// SetOutputDir updates the output folder.
func (m *Model) SetOutputDir(v string) { m.updateSettings(func(s *Settings) { s.OutputDir = v }) }

// updateSettings applies mut to the settings under the model lock.
func (m *Model) updateSettings(mut func(*Settings)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	mut(&m.settings)
}

// AddPaths appends supported and unsupported paths to the list, expanding
// folders one level via sign.ListImages. The first supported image sets the
// output folder when it is still empty. It returns the ListImages error, if any.
func (m *Model) AddPaths(paths []string) error {
	supported, unsupported, err := sign.ListImages(paths)
	if err != nil {
		return err
	}

	m.mu.Lock()
	for _, p := range supported {
		m.images = append(m.images, &Image{Path: p, Status: StatusReady})
	}
	for _, p := range unsupported {
		m.images = append(m.images, &Image{Path: p, Status: StatusUnsupported})
	}
	if m.selected < 0 && len(m.images) > 0 {
		m.selected = 0
	}
	if m.settings.OutputDir == "" && len(supported) > 0 {
		m.settings.OutputDir = sign.DefaultOutDir(supported[0])
	}
	cb := m.onChanged
	m.mu.Unlock()

	notify(cb)
	return nil
}

// Remove deletes the image at index i and adjusts the selection.
func (m *Model) Remove(i int) {
	m.mu.Lock()
	if i < 0 || i >= len(m.images) {
		m.mu.Unlock()
		return
	}
	m.images = append(m.images[:i], m.images[i+1:]...)
	switch {
	case len(m.images) == 0:
		m.selected = -1
	case m.selected >= len(m.images):
		m.selected = len(m.images) - 1
	case m.selected > i:
		m.selected--
	}
	cb := m.onChanged
	m.mu.Unlock()
	notify(cb)
}

// Clear empties the list and the selection.
func (m *Model) Clear() {
	m.mu.Lock()
	m.images = nil
	m.selected = -1
	cb := m.onChanged
	m.mu.Unlock()
	notify(cb)
}

// Signable returns a snapshot of the images that are not unsupported, in order.
func (m *Model) Signable() []*Image {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*Image, 0, len(m.images))
	for _, img := range m.images {
		if img.Status != StatusUnsupported {
			out = append(out, img)
		}
	}
	return out
}

// RunResult summarizes a completed signing run.
type RunResult struct {
	Total  int // images attempted, excluding unsupported
	Signed int
	Failed int
}

// SignAll signs every non-unsupported image one at a time, recording each
// status as it goes. Cancelling ctx stops after the current file. The onChanged
// callback fires after each status change so the UI can repaint.
func (m *Model) SignAll(ctx context.Context) RunResult {
	m.mu.Lock()
	todo := make([]*Image, 0, len(m.images))
	for _, img := range m.images {
		if img.Status == StatusUnsupported {
			continue
		}
		img.Status = StatusReady
		img.Err = ""
		img.OutPath = ""
		todo = append(todo, img)
	}
	s := m.settings
	o := s.Options()
	meta := s.Meta()
	fn := m.signFn
	cb := m.onChanged
	m.mu.Unlock()

	res := RunResult{Total: len(todo)}
	for _, img := range todo {
		if ctx.Err() != nil {
			break
		}

		m.mu.Lock()
		img.Status = StatusSigning
		m.mu.Unlock()
		notify(cb)

		out, err := fn(img.Path, s.OutputDir, o, meta)

		m.mu.Lock()
		if err != nil {
			img.Status = StatusError
			img.Err = err.Error()
			res.Failed++
		} else {
			img.Status = StatusSigned
			img.OutPath = out
			res.Signed++
		}
		m.mu.Unlock()
		notify(cb)
	}
	return res
}

// notify runs cb when non-nil, outside any lock.
func notify(cb func()) {
	if cb != nil {
		cb()
	}
}
