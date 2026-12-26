package textscan_test

import (
	"testing"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/strutil/textscan"
	"github.com/gookit/goutil/x/assert"
)

func TestParser_ParseText(t *testing.T) {
	p := textscan.NewParser(func(t textscan.Token) {
		dump.P(t)
	})
	p.AddMatchers(&textscan.CommentsMatcher{}, &textscan.KeyValueMatcher{})

	err := p.ParseText(`
# comments 1
# comments 1.1
# comments 1.2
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
	assert.NoErr(t, err)

}

func TestParser_AddMatchers(t *testing.T) {
	values := make(map[string]string)
	p := textscan.NewParser(func(t textscan.Token) {
		if vt, ok := t.(*textscan.ValueToken); ok {
			values[vt.Key()] = vt.Value()
		}
	})
	p.AddMatchers(&textscan.CommentsMatcher{}, &textscan.KeyValueMatcher{})

	assert.NoErr(t, p.ParseText("# comments\nname = inhere\nage = 20\n"))
	assert.Eq(t, map[string]string{"name": "inhere", "age": "20"}, values)

	// returns the scan error, and the line number starts from 1 on each parse
	err := p.ParseText("city = chengdu\ninvalid line")
	assert.ErrMsg(t, err, `invalid syntax, no matcher available. line 2: "invalid line"`)
	assert.Eq(t, "chengdu", values["city"])
	assert.NoErr(t, p.Parse([]byte("k = v")))
}
