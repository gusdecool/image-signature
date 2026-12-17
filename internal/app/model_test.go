package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gusdecool/image-signature/internal/sign"
)

// writeFile creates a file with the given name, making parent directories first.
func writeFile(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// fakeSign records its calls and returns a synthetic output path.
func fakeSign(src, outDir string, _ sign.Options, _ sign.Meta) (string, error) {
	return filepath.Join(outDir, filepath.Base(src)+".signed"), nil
}

func TestDefaultSettings(t *testing.T) {
	s := DefaultSettings()
	if s.Text != "(c) " {
		t.Errorf("Text = %q, want %q", s.Text, "(c) ")
	}
	if s.Opacity != 0.40 || s.SizePct != 8 || s.Rotation != -30 {
		t.Errorf("defaults wrong: opacity=%v size=%v rotation=%v", s.Opacity, s.SizePct, s.Rotation)
	}
	if !s.White {
		t.Error("White = false, want true")
	}
}

func TestSettingsConverters(t *testing.T) {
	s := Settings{Text: "© Me", Opacity: 0.5, SizePct: 9, Rotation: 12, White: false, Author: "A", Source: "S"}
	o := s.Options()
	if o.Text != "© Me" || o.Opacity != 0.5 || o.SizePct != 9 || o.Rotation != 12 || o.White {
		t.Errorf("Options() = %+v, wrong", o)
	}
	m := s.Meta()
	if m.Author != "A" || m.Source != "S" || m.Rights != "© Me" {
		t.Errorf("Meta() = %+v, wrong", m)
	}
}

func TestAddPathsSplitsSupportedAndUnsupported(t *testing.T) {
	dir := t.TempDir()
	jpg := writeFile(t, filepath.Join(dir, "a.jpg"), "")
	webp := writeFile(t, filepath.Join(dir, "b.webp"), "")

	m := NewModel(fakeSign)
	if err := m.AddPaths([]string{jpg, webp}); err != nil {
		t.Fatal(err)
	}

	imgs := m.Images()
	if len(imgs) != 2 {
		t.Fatalf("Len() = %d, want 2", len(imgs))
	}
	if imgs[0].Status != StatusReady || imgs[0].Path != jpg {
		t.Errorf("first = %+v, want ready %s", imgs[0], jpg)
	}
	if imgs[1].Status != StatusUnsupported || imgs[1].Path != webp {
		t.Errorf("second = %+v, want unsupported %s", imgs[1], webp)
	}
}

func TestAddPathsExpandsFolderOneLevel(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	x := writeFile(t, filepath.Join(dir, "x.jpg"), "")
	y := writeFile(t, filepath.Join(dir, "y.png"), "")
	z := writeFile(t, filepath.Join(dir, "z.webp"), "")
	writeFile(t, filepath.Join(sub, "nested.jpg"), "") // must not be included

	m := NewModel(fakeSign)
	if err := m.AddPaths([]string{dir}); err != nil {
		t.Fatal(err)
	}

	imgs := m.Images()
	if len(imgs) != 3 {
		t.Fatalf("Len() = %d, want 3 (one level only)", len(imgs))
	}
	// Supported files are sorted first, then unsupported.
	if imgs[0].Path != x || imgs[1].Path != y || imgs[2].Path != z {
		t.Errorf("unexpected order: %q %q %q", imgs[0].Path, imgs[1].Path, imgs[2].Path)
	}
	if imgs[2].Status != StatusUnsupported {
		t.Errorf("z.webp status = %v, want unsupported", imgs[2].Status)
	}
}

func TestAddPathsSetsDefaultOutputDir(t *testing.T) {
	dir := t.TempDir()
	jpg := writeFile(t, filepath.Join(dir, "a.jpg"), "")

	m := NewModel(fakeSign)
	if err := m.AddPaths([]string{jpg}); err != nil {
		t.Fatal(err)
	}

	if got := m.Settings().OutputDir; got != sign.DefaultOutDir(jpg) {
		t.Errorf("OutputDir = %q, want %q", got, sign.DefaultOutDir(jpg))
	}
}

func TestAddPathsKeepsExistingOutputDir(t *testing.T) {
	dir := t.TempDir()
	jpg := writeFile(t, filepath.Join(dir, "a.jpg"), "")

	m := NewModel(fakeSign)
	m.SetOutputDir("/custom/out")
	if err := m.AddPaths([]string{jpg}); err != nil {
		t.Fatal(err)
	}
	if got := m.Settings().OutputDir; got != "/custom/out" {
		t.Errorf("OutputDir = %q, want /custom/out", got)
	}
}

func TestSelectAndRemove(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, filepath.Join(dir, "a.jpg"), "")
	b := writeFile(t, filepath.Join(dir, "b.jpg"), "")
	c := writeFile(t, filepath.Join(dir, "c.jpg"), "")

	m := NewModel(fakeSign)
	if err := m.AddPaths([]string{a, b, c}); err != nil {
		t.Fatal(err)
	}
	if m.SelectedIndex() != 0 {
		t.Errorf("initial selection = %d, want 0", m.SelectedIndex())
	}

	m.Select(2)
	if m.Selected().Path != c {
		t.Errorf("Selected() = %q, want %q", m.Selected().Path, c)
	}

	m.Remove(2) // remove c, selection clamps to 1
	if m.SelectedIndex() != 1 {
		t.Errorf("after removing selected, selection = %d, want 1", m.SelectedIndex())
	}
	m.Remove(0) // remove a, selection (was 1) shifts to 0
	if m.SelectedIndex() != 0 {
		t.Errorf("after removing earlier item, selection = %d, want 0", m.SelectedIndex())
	}
	m.Remove(0) // list is now empty
	if m.SelectedIndex() != -1 {
		t.Errorf("empty selection = %d, want -1", m.SelectedIndex())
	}
	if m.Selected() != nil {
		t.Error("Selected() on empty model should be nil")
	}
}

func TestClear(t *testing.T) {
	dir := t.TempDir()
	jpg := writeFile(t, filepath.Join(dir, "a.jpg"), "")

	m := NewModel(fakeSign)
	if err := m.AddPaths([]string{jpg}); err != nil {
		t.Fatal(err)
	}
	m.Clear()
	if m.Len() != 0 {
		t.Errorf("Len() = %d after Clear, want 0", m.Len())
	}
	if m.SelectedIndex() != -1 {
		t.Errorf("selection = %d after Clear, want -1", m.SelectedIndex())
	}
}

func TestSignAllSignsEverySupportedImage(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, filepath.Join(dir, "a.jpg"), "")
	b := writeFile(t, filepath.Join(dir, "b.png"), "")
	c := writeFile(t, filepath.Join(dir, "c.jpg"), "")
	u := writeFile(t, filepath.Join(dir, "d.webp"), "")

	var calls []string
	signFn := func(src, outDir string, o sign.Options, meta sign.Meta) (string, error) {
		calls = append(calls, src)
		return filepath.Join(outDir, filepath.Base(src)), nil
	}

	m := NewModel(signFn)
	if err := m.AddPaths([]string{a, b, c, u}); err != nil {
		t.Fatal(err)
	}

	res := m.SignAll(context.Background())
	if res.Total != 3 || res.Signed != 3 || res.Failed != 0 {
		t.Errorf("res = %+v, want total 3 signed 3 failed 0", res)
	}
	if len(calls) != 3 {
		t.Errorf("sign called %d times, want 3", len(calls))
	}

	byPath := map[string]*Image{}
	for _, img := range m.Images() {
		byPath[img.Path] = img
	}
	if byPath[a].Status != StatusSigned || byPath[b].Status != StatusSigned || byPath[c].Status != StatusSigned {
		t.Error("supported images not signed")
	}
	if byPath[u].Status != StatusUnsupported {
		t.Errorf("unsupported status = %v, want unsupported", byPath[u].Status)
	}
}

func TestSignAllContinuesAfterError(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, filepath.Join(dir, "a.jpg"), "")
	b := writeFile(t, filepath.Join(dir, "b.jpg"), "")
	c := writeFile(t, filepath.Join(dir, "c.jpg"), "")

	signFn := func(src, outDir string, o sign.Options, meta sign.Meta) (string, error) {
		if filepath.Base(src) == "b.jpg" {
			return "", errors.New("boom")
		}
		return filepath.Join(outDir, filepath.Base(src)), nil
	}

	m := NewModel(signFn)
	if err := m.AddPaths([]string{a, b, c}); err != nil {
		t.Fatal(err)
	}

	res := m.SignAll(context.Background())
	if res.Total != 3 || res.Signed != 2 || res.Failed != 1 {
		t.Errorf("res = %+v, want total 3 signed 2 failed 1", res)
	}

	byPath := map[string]*Image{}
	for _, img := range m.Images() {
		byPath[img.Path] = img
	}
	if byPath[b].Status != StatusError || byPath[b].Err != "boom" {
		t.Errorf("b = %+v, want error with text", byPath[b])
	}
}

func TestSignAllCancelStopsAfterCurrent(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, filepath.Join(dir, "a.jpg"), "")
	b := writeFile(t, filepath.Join(dir, "b.jpg"), "")
	c := writeFile(t, filepath.Join(dir, "c.jpg"), "")

	ctx, cancel := context.WithCancel(context.Background())
	started := 0
	signFn := func(src, outDir string, o sign.Options, meta sign.Meta) (string, error) {
		started++
		if started == 2 {
			cancel() // cancel while the second file is being signed
		}
		return filepath.Join(outDir, filepath.Base(src)), nil
	}

	m := NewModel(signFn)
	if err := m.AddPaths([]string{a, b, c}); err != nil {
		t.Fatal(err)
	}

	res := m.SignAll(ctx)
	if started != 2 {
		t.Errorf("started %d files, want 2 (cancel stops after current)", started)
	}
	if res.Signed != 2 || res.Failed != 0 {
		t.Errorf("res = %+v, want signed 2 failed 0", res)
	}

	byPath := map[string]*Image{}
	for _, img := range m.Images() {
		byPath[img.Path] = img
	}
	if byPath[a].Status != StatusSigned || byPath[b].Status != StatusSigned {
		t.Error("a and b should be signed")
	}
	if byPath[c].Status != StatusReady {
		t.Errorf("c status = %v, want ready (not started)", byPath[c].Status)
	}
}
