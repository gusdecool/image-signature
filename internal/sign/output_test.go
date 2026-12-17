package sign

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// writeFile creates a file with content, failing the test on error, and returns its path.
func writeFile(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

// TestIsSupported checks the extension rule is case-insensitive for jpg, jpeg and png only.
func TestIsSupported(t *testing.T) {
	supported := []string{"a.jpg", "a.JPG", "a.jpeg", "a.JPEG", "a.png", "A.PnG", "/x/y/photo.png"}
	for _, p := range supported {
		if !IsSupported(p) {
			t.Errorf("IsSupported(%q) = false, want true", p)
		}
	}
	unsupported := []string{"a.webp", "a.gif", "a.jpg.txt", "jpg", "", "a.heic"}
	for _, p := range unsupported {
		if IsSupported(p) {
			t.Errorf("IsSupported(%q) = true, want false", p)
		}
	}
}

// TestDefaultOutDir checks the output folder sits next to the first source image.
func TestDefaultOutDir(t *testing.T) {
	got := DefaultOutDir(filepath.Join("/tmp", "photos", "one.jpg"))
	want := filepath.Join("/tmp", "photos", "signed")
	if got != want {
		t.Fatalf("DefaultOutDir = %q, want %q", got, want)
	}
}

// TestCreateOutputSuffixes checks missing folders are created and existing names get numbered suffixes.
func TestCreateOutputSuffixes(t *testing.T) {
	root := t.TempDir()
	src := writeFile(t, filepath.Join(root, "pic.jpg"), "original")
	outDir := filepath.Join(root, "new", "signed")

	f1, err := CreateOutput(outDir, src)
	if err != nil {
		t.Fatalf("first CreateOutput: %v", err)
	}
	first := f1.Name()
	if err := f1.Close(); err != nil {
		t.Fatalf("close first: %v", err)
	}
	if want := filepath.Join(outDir, "pic-signed.jpg"); first != want {
		t.Fatalf("first path = %q, want %q", first, want)
	}
	info, err := os.Stat(outDir)
	if err != nil {
		t.Fatalf("stat outDir: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o755 {
		t.Fatalf("outDir perm = %o, want 755", perm)
	}

	writeFile(t, first, "already here")
	f2, err := CreateOutput(outDir, src)
	if err != nil {
		t.Fatalf("second CreateOutput: %v", err)
	}
	second := f2.Name()
	if err := f2.Close(); err != nil {
		t.Fatalf("close second: %v", err)
	}
	if want := filepath.Join(outDir, "pic-signed (2).jpg"); second != want {
		t.Fatalf("second path = %q, want %q", second, want)
	}

	writeFile(t, second, "also here")
	f3, err := CreateOutput(outDir, src)
	if err != nil {
		t.Fatalf("third CreateOutput: %v", err)
	}
	third := f3.Name()
	if err := f3.Close(); err != nil {
		t.Fatalf("close third: %v", err)
	}
	if want := filepath.Join(outDir, "pic-signed (3).jpg"); third != want {
		t.Fatalf("third path = %q, want %q", third, want)
	}

	got, err := os.ReadFile(first)
	if err != nil {
		t.Fatalf("read first: %v", err)
	}
	if string(got) != "already here" {
		t.Fatalf("first content = %q, want unchanged", string(got))
	}
	orig, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read src: %v", err)
	}
	if string(orig) != "original" {
		t.Fatalf("src content = %q, want unchanged", string(orig))
	}
}

// TestListImages checks directory expansion is one level, skips hidden files, and returns sorted lists.
func TestListImages(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "inbox")
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	b := writeFile(t, filepath.Join(dir, "b.PNG"), "x")
	a := writeFile(t, filepath.Join(dir, "a.jpg"), "x")
	writeFile(t, filepath.Join(dir, "note.webp"), "x")
	writeFile(t, filepath.Join(dir, ".hidden.jpg"), "x")
	writeFile(t, filepath.Join(dir, "nested", "deep.jpg"), "x")
	extra := writeFile(t, filepath.Join(root, "z.jpeg"), "x")
	other := writeFile(t, filepath.Join(root, "readme.txt"), "x")

	supported, unsupported, err := ListImages([]string{dir, extra, other})
	if err != nil {
		t.Fatalf("ListImages: %v", err)
	}
	wantSupported := []string{a, b, extra}
	wantUnsupported := []string{filepath.Join(dir, "note.webp"), other}
	if !reflect.DeepEqual(supported, wantSupported) {
		t.Fatalf("supported = %v, want %v", supported, wantSupported)
	}
	if !reflect.DeepEqual(unsupported, wantUnsupported) {
		t.Fatalf("unsupported = %v, want %v", unsupported, wantUnsupported)
	}
}

// TestListImagesMissingPath checks a missing path returns an error instead of being skipped.
func TestListImagesMissingPath(t *testing.T) {
	_, _, err := ListImages([]string{filepath.Join(t.TempDir(), "nope.jpg")})
	if err == nil {
		t.Fatal("ListImages on missing path returned nil error")
	}
}
