package fsutil_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/goutil/fsutil"
	"github.com/gookit/goutil/x/assert"
)

func TestFindInParentDirs_uncleanPath(t *testing.T) {
	const name = "goutil-find-parent.txt"
	sep := string(os.PathSeparator)

	dir := filepath.Join(t.TempDir(), "top", "sub")
	assert.NoErr(t, os.MkdirAll(dir, 0o755))
	file := filepath.Join(dir, name)
	assert.NoErr(t, os.WriteFile(file, nil, 0o644))

	for _, start := range []string{dir, dir + sep, dir + sep + "child" + sep + ".."} {
		assert.Eq(t, []string{file}, fsutil.FindAllInParentDirs(start, name), start)

		got, changed := fsutil.SearchNameUpx(start, name)
		assert.Eq(t, dir, got, start)
		assert.False(t, changed, start)
	}
}
