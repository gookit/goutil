package errorx_test

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/gookit/goutil/errorx"
	"github.com/gookit/goutil/x/assert"
)

func TestWithStack_keepOriginalError(t *testing.T) {
	for name, fn := range map[string]func(error) error{
		"WithStack": errorx.WithStack,
		"Traced":    errorx.Traced,
		"Stacked":   errorx.Stacked,
	} {
		err := fn(io.EOF)
		assert.True(t, errors.Is(err, io.EOF), name)
		assert.Eq(t, "EOF", err.Error(), name)
		// the message is not printed twice
		assert.Eq(t, 1, strings.Count(fmt.Sprintf("%+v", err), "EOF"), name)

		var pe *os.PathError
		assert.True(t, errors.As(fn(&os.PathError{Op: "open", Path: "x", Err: io.EOF}), &pe), name)
		assert.Eq(t, "open", pe.Op, name)
	}
}
