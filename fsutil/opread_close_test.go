package fsutil_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/goutil/fsutil"
	"github.com/gookit/goutil/x/assert"
)

// the eager readers open the file themselves, so they must close it too. else a later
// os.Remove of the same path fails on Windows with a sharing violation.
func TestReadStringOrErr_closesOwnFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	assert.NoErr(t, os.WriteFile(path, []byte("sample contents"), 0600))

	text, err := fsutil.ReadStringOrErr(path)
	assert.NoErr(t, err)
	assert.Eq(t, "sample contents", text)
	assert.NoErr(t, os.Remove(path))

	// a caller-provided reader is not owned by the function, it must stay usable
	path2 := filepath.Join(dir, "borrowed.txt")
	assert.NoErr(t, os.WriteFile(path2, []byte("borrowed contents"), 0600))

	f, err := os.Open(path2)
	assert.NoErr(t, err)
	defer func() { _ = f.Close() }()

	text, err = fsutil.ReadStringOrErr(f)
	assert.NoErr(t, err)
	assert.Eq(t, "borrowed contents", text)
	// still open: a seek on a closed file fails
	_, err = f.Seek(0, 0)
	assert.NoErr(t, err)
}

func TestMimeType_closesOwnFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pixel.png")
	// the PNG signature is enough for the mime detection
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	assert.NoErr(t, os.WriteFile(path, png, 0600))

	mime := fsutil.MimeType(path)
	assert.NotEmpty(t, mime)
	assert.NoErr(t, os.Remove(path))

	// DetectMime and IsImageFile share the same reader
	path2 := filepath.Join(dir, "pixel2.png")
	assert.NoErr(t, os.WriteFile(path2, png, 0600))
	assert.NotEmpty(t, fsutil.DetectMime(path2))
	assert.True(t, fsutil.IsImageFile(path2))
	assert.NoErr(t, os.Remove(path2))
}
