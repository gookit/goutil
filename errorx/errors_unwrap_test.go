//go:build go1.20
// +build go1.20

package errorx_test

import (
	"errors"
	"io"
	"os"
	"testing"

	"github.com/gookit/goutil/errorx"
	"github.com/gookit/goutil/x/assert"
)

func TestMultiErrors_isAs(t *testing.T) {
	pathErr := &os.PathError{Op: "open", Path: "x", Err: io.ErrUnexpectedEOF}

	for name, err := range map[string]error{
		"ErrorM": errorx.ErrorM{"a": io.EOF, "b": pathErr},
		"Errors": errorx.Errors{io.EOF, pathErr},
	} {
		assert.True(t, errors.Is(err, io.EOF), name)
		assert.True(t, errors.Is(err, io.ErrUnexpectedEOF), name)
		assert.False(t, errors.Is(err, io.ErrClosedPipe), name)

		var pe *os.PathError
		assert.True(t, errors.As(err, &pe), name)
		assert.Eq(t, "open", pe.Op, name)
	}
}
