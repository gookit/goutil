package dump_test

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/x/assert"
)

func isTimeType(v interface{}) bool {
	return reflect.TypeOf(v).ConvertibleTo(reflect.TypeOf(time.Time{}))
}

// https://github.com/gookit/goutil/issues/200
func TestIssues_200(t *testing.T) {
	var dateValue = "2024-10-02T19:02:46"
	type RestorePointTimestamp time.Time
	type NormalRestore struct {
		TimeStamp time.Time
	}
	type CustomRestore struct {
		TimeStamp RestorePointTimestamp
	}

	t.Run("normal time", func(t *testing.T) {
		normal, _ := time.Parse("2006-01-02T15:04:05", dateValue)
		normalRestore := NormalRestore{
			TimeStamp: normal,
		}
		dump.Print(normalRestore)
	})

	t.Run("custom time", func(t *testing.T) {
		custom, _ := time.Parse("2006-01-02T15:04:05", dateValue)
		customRestore := CustomRestore{
			TimeStamp: RestorePointTimestamp(custom),
		}
		fmt.Println(isTimeType(customRestore.TimeStamp))
		dump.Print(customRestore)
	})
}

func TestDump_sharedPointer(t *testing.T) {
	type user struct {
		Name string
		Next *user
	}
	u := &user{Name: "inhere"}

	// the same pointer several times is not a cyclic reference
	buf := new(bytes.Buffer)
	dump.NewDumper(buf, 2).WithoutColor().Print([]*user{u, u}, u)
	assert.NotContains(t, buf.String(), "CYCLIC REFERENCE")
	assert.Eq(t, 3, strings.Count(buf.String(), `Name: string("inhere")`))

	// a value inside itself still is
	u.Next = &user{Name: "other", Next: u}
	buf.Reset()
	dump.NewDumper(buf, 2).WithoutColor().Print(u)
	assert.Eq(t, 1, strings.Count(buf.String(), "CYCLIC REFERENCE"))
	assert.Eq(t, 1, strings.Count(buf.String(), `Name: string("inhere")`))
}
