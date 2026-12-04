package fsutil_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/goutil/fsutil"
	"github.com/gookit/goutil/x/assert"
)

// The name filters of Glob are given the file name, so a filter may match "a.txt"
// directly. path.Base does not split a Windows path ("C:\dir\a.txt" has no "/"),
// so on Windows the filter used to receive the whole path and never matched.
func TestGlob_filterReceivesFileName(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.txt")
	assert.NoErr(t, os.WriteFile(file, []byte("x"), 0644))

	got := fsutil.Glob(filepath.Join(dir, "*.txt"), func(name string) bool {
		return name == "note.txt"
	})
	assert.Eq(t, []string{file}, got)

	// an unmatched filter still drops the file
	assert.Empty(t, fsutil.Glob(filepath.Join(dir, "*.txt"), func(name string) bool {
		return name == "other.txt"
	}))
}
