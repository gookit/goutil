package maputil

import (
	"io"
	"reflect"
	"sort"

	"github.com/gookit/goutil/comdef"
	"github.com/gookit/goutil/strutil"
)

// MapFormatter struct
type MapFormatter struct {
	comdef.BaseFormatter
	// Prefix string for each element
	Prefix string
	// Indent string for each element
	Indent string
	// ClosePrefix string for last "}"
	ClosePrefix string
	// AfterReset after reset on call Format().
	// AfterReset bool
}

// NewFormatter instance
func NewFormatter(mp any) *MapFormatter {
	f := &MapFormatter{}
	f.Src = mp

	return f
}

// WithFn for config self
func (f *MapFormatter) WithFn(fn func(f *MapFormatter)) *MapFormatter {
	fn(f)
	return f
}

// WithIndent string
func (f *MapFormatter) WithIndent(indent string) *MapFormatter {
	f.Indent = indent
	return f
}

// FormatTo to custom buffer
func (f *MapFormatter) FormatTo(w io.Writer) {
	f.SetOutput(w)
	f.doFormat()
}

// Format to string
func (f *MapFormatter) String() string {
	return f.Format()
}

// Format to string
func (f *MapFormatter) Format() string {
	f.SetOutput(f.Out)
	f.doFormat()
	return f.BsWriter().String()
}

// Format map data to string.
//
//goland:noinspection GoUnhandledErrorResult
func (f *MapFormatter) doFormat() {
	if f.Src == nil {
		return
	}

	rv, ok := f.Src.(reflect.Value)
	if !ok {
		rv = reflect.ValueOf(f.Src)
	}

	rv = reflect.Indirect(rv)
	if rv.Kind() != reflect.Map {
		return
	}

	buf := f.BsWriter()
	ln := rv.Len()
	if ln == 0 {
		buf.WriteString("{}")
		return
	}

	// buf.Grow(ln * 16)
	buf.WriteByte('{')

	indentLn := len(f.Indent)
	if indentLn > 0 {
		buf.WriteByte('\n')
	}

	// sort the entries by their rendered key so the output is stable. fmt prints
	// map keys in sorted order for the same reason.
	type entry struct {
		key string
		val reflect.Value
	}

	entries := make([]entry, 0, ln)
	for _, key := range rv.MapKeys() {
		entries = append(entries, entry{strutil.SafeString(key.Interface()), rv.MapIndex(key)})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].key < entries[j].key })

	for i, item := range entries {
		if indentLn > 0 {
			buf.WriteString(f.Indent)
		}

		buf.WriteString(item.key)
		buf.WriteByte(':')

		strV := strutil.SafeString(item.val.Interface())
		buf.WriteString(strV)
		if i < ln-1 {
			buf.WriteByte(',')

			// no indent, with space
			if indentLn == 0 {
				buf.WriteByte(' ')
			}
		}

		// with newline
		if indentLn > 0 {
			buf.WriteByte('\n')
		}
	}

	if f.ClosePrefix != "" {
		buf.WriteString(f.ClosePrefix)
	}

	buf.WriteByte('}')
}
