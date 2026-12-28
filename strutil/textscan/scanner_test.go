package textscan_test

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/strutil/textscan"
	"github.com/gookit/goutil/x/assert"
)

func ExampleNewScanner() {
	ts := textscan.NewScanner(`source code`)
	// add token matcher, can add your custom matcher
	ts.AddMatchers(
		&textscan.CommentsMatcher{
			InlineChars: []byte{'#'},
		},
		&textscan.KeyValueMatcher{
			MergeComments: true,
		},
	)

	// scan and parsing
	for ts.Scan() {
		tok := ts.Token()

		if !tok.IsValid() {
			continue
		}

		// Custom handle the parsed token
		if tok.Kind() == textscan.TokValue {
			vt := tok.(*textscan.ValueToken)
			fmt.Println(vt)
		}
	}

	if ts.Err() != nil {
		fmt.Println("ERROR:", ts.Err())
	}
}

func TestTextScanner_kvLine(t *testing.T) {
	ts := textscan.TextScanner{}
	ts.AddMatchers(
		&textscan.CommentsMatcher{},
		&textscan.KeyValueMatcher{},
	)

	ts.SetInput(`
# comments 1
name = inhere

// comments 2
age = 28

/*
multi line
comments 3
*/
desc = '''
a multi
line string
'''
`)

	data := make(map[string]string)
	err := ts.Each(func(t textscan.Token) {
		fmt.Println("====> Token kind:", t.Kind())
		fmt.Println(t.String())

		if t.Kind() == textscan.TokValue {
			v := t.(*textscan.ValueToken)
			data[v.Key()] = v.Value()
		}
	})

	fmt.Println("\n==== Collected data:")
	dump.P(data)
	assert.NoErr(t, err)
	assert.NotEmpty(t, data)
	assert.ContainsKeys(t, data, []string{"age", "name", "desc"})
}

func TestTextScanner_readError(t *testing.T) {
	newScanner := func(in any) *textscan.TextScanner {
		ts := textscan.NewScanner(in)
		ts.AddMatchers(&textscan.CommentsMatcher{}, &textscan.KeyValueMatcher{})
		return ts
	}

	t.Run("too long line", func(t *testing.T) {
		n := 0
		ts := newScanner("a = 1\nb = " + strings.Repeat("x", bufio.MaxScanTokenSize) + "\nc = 3")
		err := ts.Each(func(tok textscan.Token) { n++ })
		assert.Eq(t, 1, n)
		assert.True(t, errors.Is(err, bufio.ErrTooLong))
		assert.ErrMsg(t, err, "read line 2: bufio.Scanner: token too long")
	})

	t.Run("reader error", func(t *testing.T) {
		ts := newScanner(io.MultiReader(strings.NewReader("a = 1\n\n"), iotest.ErrReader(io.ErrUnexpectedEOF)))
		assert.True(t, ts.Scan())
		assert.False(t, ts.Scan())
		assert.True(t, errors.Is(ts.Err(), io.ErrUnexpectedEOF))
	})

	t.Run("end of input", func(t *testing.T) {
		ts := newScanner("a = 1\n")
		assert.NoErr(t, ts.Each(func(tok textscan.Token) {}))
	})

	// the read error must not be replaced by the "not end" error of the open token.
	for name, start := range map[string]string{
		"multi line value":    "a = '''\nfoo\n",
		"multi line comments": "/*\nfoo\n",
	} {
		t.Run("too long line in "+name, func(t *testing.T) {
			ts := newScanner(start + strings.Repeat("x", bufio.MaxScanTokenSize) + "\nbar")
			err := ts.Each(func(tok textscan.Token) {})
			assert.True(t, errors.Is(err, bufio.ErrTooLong))
			assert.ErrMsg(t, err, "read line 3: bufio.Scanner: token too long")
		})

		t.Run("reader error in "+name, func(t *testing.T) {
			ts := newScanner(io.MultiReader(strings.NewReader(start), iotest.ErrReader(io.ErrUnexpectedEOF)))
			err := ts.Each(func(tok textscan.Token) {})
			assert.True(t, errors.Is(err, io.ErrUnexpectedEOF))
		})

		t.Run("end of input in "+name, func(t *testing.T) {
			err := newScanner(start).Each(func(tok textscan.Token) {})
			assert.ErrSubMsg(t, err, "not end of multi")
		})
	}
}
