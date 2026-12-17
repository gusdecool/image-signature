package sign

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// IsSupported reports whether path has a supported image extension (jpg, jpeg or png, any case).
func IsSupported(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png":
		return true
	default:
		return false
	}
}

// DefaultOutDir returns the "signed" folder next to firstSource.
func DefaultOutDir(firstSource string) string {
	return filepath.Join(filepath.Dir(firstSource), "signed")
}

// CreateOutput creates outDir when missing and returns a new file named <base>-signed<ext>, adding " (2)",
// " (3)" and so on until the name is free. It never overwrites an existing file or touches srcPath.
func CreateOutput(outDir, srcPath string) (*os.File, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	base := filepath.Base(srcPath)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)

	candidate := filepath.Join(outDir, stem+"-signed"+ext)
	f, err := os.OpenFile(candidate, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err == nil {
		return f, nil
	}
	if !os.IsExist(err) {
		return nil, err
	}

	for n := 2; n <= 9999; n++ {
		name := fmt.Sprintf("%s-signed (%d)%s", stem, n, ext)
		candidate = filepath.Join(outDir, name)
		f, err = os.OpenFile(candidate, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			return f, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("no free output name for %q after 9999 attempts", srcPath)
}

// ListImages separates paths into supported and unsupported images. Directories are expanded one level
// without recursing, hidden entries are skipped, and both result lists are sorted.
func ListImages(paths []string) (supported []string, unsupported []string, err error) {
	supported = []string{}
	unsupported = []string{}

	for _, p := range paths {
		info, statErr := os.Stat(p)
		if statErr != nil {
			return nil, nil, statErr
		}
		if info.IsDir() {
			entries, readErr := os.ReadDir(p)
			if readErr != nil {
				return nil, nil, readErr
			}
			for _, entry := range entries {
				if entry.IsDir() || isHiddenName(entry.Name()) {
					continue
				}
				full := filepath.Join(p, entry.Name())
				if IsSupported(full) {
					supported = append(supported, full)
				} else {
					unsupported = append(unsupported, full)
				}
			}
			continue
		}
		if isHiddenName(filepath.Base(p)) {
			continue
		}
		if IsSupported(p) {
			supported = append(supported, p)
		} else {
			unsupported = append(unsupported, p)
		}
	}

	sort.Strings(supported)
	sort.Strings(unsupported)
	return supported, unsupported, nil
}

// isHiddenName reports whether name is a dot-prefixed file name other than "." and "..".
func isHiddenName(name string) bool {
	if name == "." || name == ".." {
		return false
	}
	return strings.HasPrefix(name, ".")
}
