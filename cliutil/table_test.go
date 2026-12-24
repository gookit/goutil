package cliutil_test

import (
	"fmt"
	"testing"

	"github.com/gookit/goutil/cliutil"
	"github.com/gookit/goutil/x/assert"
)

func TestFormatTableDefaultAlign(t *testing.T) {
	cases := []struct {
		name         string
		defaultAlign int
		align        []int
		want         string
	}{
		{
			name: "left",
			want: "| A     | B   |\n| alpha | one |\n| x     | y   |\n",
		},
		{
			name:         "center",
			defaultAlign: 1,
			want:         "|   A   |  B  |\n| alpha | one |\n|   x   |  y  |\n",
		},
		{
			name:         "right",
			defaultAlign: 2,
			want:         "|     A |   B |\n| alpha | one |\n|     x |   y |\n",
		},
		{
			name:         "empty overrides",
			defaultAlign: 2,
			align:        []int{},
			want:         "|     A |   B |\n| alpha | one |\n|     x |   y |\n",
		},
		{
			name:         "partial overrides",
			defaultAlign: 2,
			align:        []int{0},
			want:         "| A     |   B |\n| alpha | one |\n| x     |   y |\n",
		},
		{
			name:         "all columns overridden",
			defaultAlign: 2,
			align:        []int{1, 0},
			want:         "|   A   | B   |\n| alpha | one |\n|   x   | y   |\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			style := &cliutil.TableStyle{
				BorderLeft:    "|",
				BorderRight:   "|",
				ColumnSep:     "|",
				ColumnPadding: 1,
				DefaultAlign:  tc.defaultAlign,
				Align:         tc.align,
			}
			got := cliutil.FormatTable([]string{"A", "B"}, [][]any{
				{"alpha", "one"},
				{"x", "y"},
			}, style)
			assert.Eq(t, tc.want, got)
		})
	}
}

func TestShowTable(t *testing.T) {
	cols := []string{"ID", "Name", "Age", "Active"}
	rows := [][]any{
		{1, "Alice", 28, true},
		{2, "Bob", 32, false},
		{3, "Charlie", 24, true},
	}

	fmt.Println("Base on text/tabwriter")
	cliutil.SimpleTable(cols, rows)

	fmt.Println("Use custom render:")
	cliutil.ShowTable(cols, rows)
	fmt.Println("Use MinimalStyle:")
	cliutil.ShowTable(cols, rows, cliutil.MinimalStyle)
}

func TestFormatTableWideRunes(t *testing.T) {
	style := &cliutil.TableStyle{
		BorderLeft:    "|",
		BorderRight:   "|",
		ColumnSep:     "|",
		ColumnPadding: 1,
	}
	got := cliutil.FormatTable([]string{"Name", "City"}, [][]any{
		{"Alice", "北京"},
		{"Bob", "NY"},
	}, style)
	// 北京 is 4 columns wide (6 bytes), so NY needs 2 trailing spaces
	// beyond the 1-space padding to line up with it.
	want := "| Name  | City |\n| Alice | 北京 |\n| Bob   | NY   |\n"
	assert.Eq(t, want, got)

	style.DefaultAlign = 2 // right
	got = cliutil.FormatTable([]string{"城市"}, [][]any{{"NY"}}, style)
	assert.Eq(t, "| 城市 |\n|   NY |\n", got)
}

func TestFormatTableRowCellCount(t *testing.T) {
	cols := []string{"A", "B"}

	t.Run("more cells than columns", func(t *testing.T) {
		// the cells past the last column are dropped, and do not widen any column
		got := cliutil.FormatTable(cols, [][]any{{"x", "y", "a long extra cell"}, {1, 2, 3, 4}})
		assert.Eq(t, "|---+---|\n| <bold>A</> | <bold>B</> |\n|===+===|\n| x | y |\n| 1 | 2 |\n|---+---|", got)
	})

	t.Run("fewer cells than columns", func(t *testing.T) {
		got := cliutil.FormatTable(cols, [][]any{{"x"}, {}})
		assert.Eq(t, "|---+---|\n| <bold>A</> | <bold>B</> |\n|===+===|\n| x |   |\n|   |   |\n|---+---|", got)
	})
}
