package fsutil_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/goutil/fsutil"
	"github.com/gookit/goutil/x/assert"
)

// ReadOrErr opened a file for a path input and must close that one, but a caller
// supplied *os.File is owned by the caller and has to stay usable.
func TestReadOrErr_keepsCallerFileOpen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	assert.NoErr(t, os.WriteFile(path, []byte("sample contents"), 0600))

	readers := map[string]func(any) ([]byte, error){
		"ReadOrErr":   fsutil.ReadOrErr,
		"ReadAll":     func(in any) ([]byte, error) { return fsutil.ReadAll(in), nil },
		"GetContents": func(in any) ([]byte, error) { return fsutil.GetContents(in), nil },
		"MustRead":    func(in any) ([]byte, error) { return fsutil.MustRead(in), nil },
	}

	for name, read := range readers {
		t.Run(name, func(t *testing.T) {
			f, err := os.Open(path)
			assert.NoErr(t, err, "name %s", name)
			defer func() { _ = f.Close() }()

			bs, err := read(f)
			assert.NoErr(t, err, "name %s", name)
			assert.Eq(t, "sample contents", string(bs), "name %s", name)

			// the caller file is still open: a second read from the start works
			_, err = f.Seek(0, io.SeekStart)
			assert.NoErr(t, err, "name %s: the caller file must not be closed", name)
			again, err := io.ReadAll(f)
			assert.NoErr(t, err, "name %s", name)
			assert.Eq(t, "sample contents", string(again), "name %s", name)
		})
	}

	// a path input is opened by the function, so it must be closed again. else the
	// remove of the same file fails on Windows.
	readPath := filepath.Join(dir, "owned.txt")
	assert.NoErr(t, os.WriteFile(readPath, []byte("owned"), 0600))
	bs, err := fsutil.ReadOrErr(readPath)
	assert.NoErr(t, err)
	assert.Eq(t, "owned", string(bs))
	assert.NoErr(t, os.Remove(readPath))

	// the aliases inherit the ownership rule
	aliasPath := filepath.Join(dir, "owned2.txt")
	assert.NoErr(t, os.WriteFile(aliasPath, []byte("owned2"), 0600))
	assert.Eq(t, "owned2", fsutil.ReadString(aliasPath))
	assert.NoErr(t, os.Remove(aliasPath))

	// a directory cannot be read as contents, the read error is reported
	_, err = fsutil.ReadOrErr(dir)
	assert.Err(t, err)
}
