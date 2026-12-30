package structs_test

import (
	"testing"
	"time"

	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/x/assert"
)

type namedTime time.Time

func TestStructToMap_TimeTypes(t *testing.T) {
	type record struct {
		Std     time.Time
		Named   namedTime
		private time.Time
	}
	tm := time.Date(2025, 4, 23, 15, 4, 5, 0, time.UTC)
	st := &record{Std: tm, Named: namedTime(tm), private: tm}
	want := "2025-04-23T15:04:05Z"

	mp, err := structs.StructToMap(st)
	assert.NoErr(t, err)
	assert.Eq(t, map[string]any{"Std": want, "Named": want}, mp)

	mp, err = structs.StructToMap(st, structs.ExportPrivate)
	assert.NoErr(t, err)
	assert.Eq(t, map[string]any{"Std": want, "Named": want, "private": want}, mp)
}
