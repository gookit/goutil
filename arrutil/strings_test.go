package arrutil_test

import (
	"fmt"
	"testing"

	"github.com/gookit/goutil/arrutil"
	"github.com/gookit/goutil/x/assert"
)

func TestStringsToSlice(t *testing.T) {
	is := assert.New(t)

	as := arrutil.StringsToSlice([]string{"1", "2"})
	is.Eq(`[]interface {}{"1", "2"}`, fmt.Sprintf("%#v", as))
}

func TestStringsToInts(t *testing.T) {
	is := assert.New(t)

	ints, err := arrutil.StringsToInts([]string{"1", "2"})
	is.Nil(err)
	is.Eq("[]int{1, 2}", fmt.Sprintf("%#v", ints))

	_, err = arrutil.StringsToInts([]string{"a", "b"})
	is.Err(err)

	ints = arrutil.StringsAsInts([]string{"1", "2"})
	is.Eq("[]int{1, 2}", fmt.Sprintf("%#v", ints))
	is.Nil(arrutil.StringsAsInts([]string{"abc"}))
}

func TestStringsUnique(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{"EmptyInput", []string{}, []string{}},
		{"NoDuplicates", []string{"a", "b", "c"}, []string{"a", "b", "c"}},
		{"WithDuplicates", []string{"a", "b", "a", "c", "b"}, []string{"a", "b", "c"}},
		{"AllDuplicates", []string{"a", "a", "a"}, []string{"a"}},
		{"Mixed", []string{"a", "b", "c", "a", "d", "b"}, []string{"a", "b", "c", "d"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := arrutil.StringsUnique(tt.input)
			assert.Eq(t, tt.expected, result)
		})
	}
}

func TestStringsRemove(t *testing.T) {
	ss := []string{"a", "b", "c"}
	ns := arrutil.StringsRemove(ss, "b")

	assert.Contains(t, ns, "a")
	assert.NotContains(t, ns, "b")
	assert.Len(t, ns, 2)
}

func TestStringsFilter(t *testing.T) {
	is := assert.New(t)

	ss := arrutil.StringsFilter([]string{"a", "", "b", ""})
	is.Eq([]string{"a", "b"}, ss)
}

func TestStringsMap(t *testing.T) {
	is := assert.New(t)

	ss := arrutil.StringsMap([]string{"a", "b", "c"}, func(s string) string {
		return s + "1"
	})
	is.Eq([]string{"a1", "b1", "c1"}, ss)
}

func TestTrimStrings(t *testing.T) {
	is := assert.New(t)

	// TrimStrings
	ss := arrutil.TrimStrings([]string{" a", "b ", " c "})
	is.Eq("[a b c]", fmt.Sprint(ss))
	ss = arrutil.TrimStrings([]string{",a", "b.", ",.c,"}, ",.")
	is.Eq("[a b c]", fmt.Sprint(ss))
	ss = arrutil.TrimStrings([]string{",a", "b.", ",.c,"}, ",", ".")
	is.Eq("[a b c]", fmt.Sprint(ss))

	input := []string{",a,", " a ", "\tb\t"}
	want := []string{"a", " a ", "\tb\t"}
	is.Eq(want, arrutil.TrimStrings(input, "", ","))
	is.Eq(want, arrutil.TrimStrings(input, ",", ""))
	is.Eq([]string{",a,", "a", "b"}, arrutil.TrimStrings(input, "", ""))
	is.Eq([]string{"a", "b"}, arrutil.TrimStrings([]string{"界a界", "界b界"}, "", "", "界"))
}

func TestFirstNonEmptyString(t *testing.T) {
	t.Run("return first non blank string", func(t *testing.T) {
		val := arrutil.FirstNonEmptyString("", " \t", " name ", "fallback")

		assert.Eq(t, " name ", val)
	})

	t.Run("return empty for all blank values", func(t *testing.T) {
		val := arrutil.FirstNonEmptyString("", " ", "\n")

		assert.Eq(t, "", val)
	})

	t.Run("return empty for no values", func(t *testing.T) {
		assert.Eq(t, "", arrutil.FirstNonEmptyString())
	})
}

func TestStringsUniqueLarge(t *testing.T) {
	var want []string
	for i := 0; i < 128; i++ {
		want = append(want, fmt.Sprint(i))
	}
	input := append([]string{}, want...)
	input = append(input, want...)
	got := arrutil.StringsUnique(input)
	assert.Eq(t, want, got)
	got[0] = "changed"
	assert.Eq(t, "0", input[0])
}

func BenchmarkStringsUnique(b *testing.B) {
	for _, tc := range []struct{ size, distinct int }{{8, 8}, {4096, 4}, {4096, 4096}} {
		b.Run(fmt.Sprintf("%d/%d", tc.size, tc.distinct), func(b *testing.B) {
			input := make([]string, tc.size)
			for i := range input {
				input[i] = fmt.Sprint(i % tc.distinct)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				arrutil.StringsUnique(input)
			}
		})
	}
}
