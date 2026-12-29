package fsutil_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/goutil/fsutil"
)

func TestWriteSameFile(t *testing.T) {
	want := []byte{0, 1, 0xff, 'a', '\n', 0, 'b', 0x80}
	for _, method := range []string{"PutContents", "WriteFile", "SaveFile", "WriteData"} {
		for _, alias := range []string{"same", "hardlink", "symlink"} {
			t.Run(method+"/"+alias, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "source")
				if err := os.WriteFile(path, want, 0600); err != nil {
					t.Fatal(err)
				}
				dst := path
				if alias != "same" {
					dst += ".link"
					link := os.Link
					if alias == "symlink" {
						link = os.Symlink
					}
					if err := link(path, dst); err != nil {
						t.Skipf("%s unavailable: %v", alias, err)
					}
				}
				src, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				defer src.Close()

				var n int
				switch method {
				case "PutContents":
					n, err = fsutil.PutContents(dst, src)
				case "WriteFile":
					err = fsutil.WriteFile(dst, src, 0600)
				case "SaveFile":
					err = fsutil.SaveFile(dst, src)
				case "WriteData":
					n, err = fsutil.WriteData(dst, src)
				}
				if err == nil || n != 0 {
					t.Errorf("got (%d, %v), want zero bytes and an error", n, err)
				}
				if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
					t.Errorf("source = %x (%d bytes), err = %v, want %x", got, len(got), err, want)
				}
				if got, err := io.ReadAll(src); err != nil || !bytes.Equal(got, want) {
					t.Errorf("caller read = %x, err = %v, want %x", got, err, want)
				}
			})
		}
	}
}

func TestWriteDistinctFile(t *testing.T) {
	dir := t.TempDir()
	path, dst := filepath.Join(dir, "source"), filepath.Join(dir, "out")
	if err := fsutil.WriteFile(path, []byte("abcdef"), 0600); err != nil {
		t.Fatal(err)
	}
	src, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	check := func(want string) {
		t.Helper()
		if got, err := os.ReadFile(dst); err != nil || string(got) != want {
			t.Fatalf("destination = %q, err = %v, want %q", got, err, want)
		}
	}

	if err := fsutil.WriteFile(dst, src, 0600); err != nil {
		t.Fatal(err)
	}
	check("abcdef")
	if _, err := src.Seek(3, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if n, err := fsutil.PutContents(dst, src); err != nil || n != 3 {
		t.Fatalf("overwrite = (%d, %v)", n, err)
	}
	check("def")
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if n, err := fsutil.PutContents(dst, src, fsutil.FsCWAFlags); err != nil || n != 6 {
		t.Fatalf("append = (%d, %v)", n, err)
	}
	check("defabcdef")
	if _, err := fsutil.PutContents(dst, "keep"); err != nil {
		t.Fatal(err)
	}
	if _, err := fsutil.PutContents(dst, src, fsutil.FsCWTFlags|os.O_EXCL); !os.IsExist(err) {
		t.Fatalf("exclusive create: %v", err)
	}
	if err := src.Close(); err != nil {
		t.Fatal(err)
	}
	if n, err := fsutil.PutContents(dst, src); err == nil || n != 0 {
		t.Fatalf("closed source = (%d, %v)", n, err)
	}
	check("keep")
}
