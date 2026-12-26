package structs_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/x/assert"
)

func TestSetValues(t *testing.T) {
	data := map[string]any{
		"Name": "inhere",
		"Age":  234,
		"Tags": []string{"php", "go"},
		"city": "chengdu",
	}

	type User struct {
		Name string
		Age  int
		Tags []string
		city string
	}

	u := &User{}
	err := structs.BindData(u, data)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 234, u.Age)
	assert.Eq(t, []string{"php", "go"}, u.Tags)
	assert.Eq(t, "", u.city)
	// dump.P(u)

	err = structs.SetValues(u, nil)
	assert.NoErr(t, err)
}

func TestSetValues_useFieldTag(t *testing.T) {
	data := map[string]any{
		"name": "inhere",
		"age":  234,
		"tags": []string{"php", "go"},
		"city": "chengdu",
	}

	type User struct {
		Name string   `json:"name"`
		Age  int      `json:"age"`
		Tags []string `json:"tags"`
		City string   `json:"city"`
	}

	u := &User{}
	err := structs.SetValues(u, data)
	dump.P(u)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 234, u.Age)
	assert.Eq(t, []string{"php", "go"}, u.Tags)
	assert.Eq(t, "chengdu", u.City)

	// test for ptr field
	type User2 struct {
		Name *string  `json:"name"`
		Age  *int     `json:"age"`
		Tags []string `json:"tags"`
	}

	u2 := &User2{}
	err = structs.SetValues(u2, data)
	dump.P(u2)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", *u2.Name)
	assert.Eq(t, 234, *u2.Age)
	assert.Eq(t, []string{"php", "go"}, u2.Tags)
}

func TestSetValues_structField(t *testing.T) {
	type Address struct {
		City string `json:"city"`
	}

	data := map[string]any{
		"name": "inhere",
		"age":  234,
		"address": map[string]any{
			"city": "chengdu",
		},
	}

	// test for struct field
	t.Run("struct field", func(t *testing.T) {
		type User struct {
			Name    string  `json:"name"`
			Age     int     `json:"age"`
			Address Address `json:"address"`
		}

		u := &User{}
		err := structs.SetValues(u, data)
		dump.P(u)
		assert.NoErr(t, err)
		assert.Eq(t, "inhere", u.Name)
		assert.Eq(t, 234, u.Age)
		assert.Eq(t, "chengdu", u.Address.City)

		// test for error data
		assert.Err(t, structs.SetValues(u, map[string]any{
			"address": "string",
		}))
	})

	// test for struct ptr field
	t.Run("struct ptr field", func(t *testing.T) {
		type User2 struct {
			Name    string   `json:"name"`
			Age     int      `json:"age"`
			Address *Address `json:"address"`
		}

		u2 := &User2{}
		err := structs.SetValues(u2, data)
		dump.P(u2)
		assert.NoErr(t, err)
		assert.Eq(t, "inhere", u2.Name)
	})
}

func TestSetValues_beforeSetFn(t *testing.T) {
	u := &User{}
	data := map[string]any{
		"name": "inhere",
	}

	err := structs.BindData(u, data, structs.WithBeforeSetFn(func(fName string, val any, fv reflect.Value) any {
		if fName == "Age" && val == nil {
			return 234
		}
		return val
	}))

	assert.NoErr(t, err)
	assert.Eq(t, 234, u.Age)
	assert.Eq(t, "inhere", u.Name)
}

func TestSetValues_timeField(t *testing.T) {
	type User1 struct {
		Name     string    `json:"name"`
		Age      int       `json:"age" default:"345"`
		Birthday time.Time `json:"birthday"`
	}

	// test date string
	u := &User1{}
	d := map[string]any{"name": "inhere", "birthday": "2025-08-12 13:45:21"}
	err := structs.SetValues(u, d, structs.WithParseDefault)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 345, u.Age)
	assert.Eq(t, "2025-08-12 13:45:21", u.Birthday.Format("2006-01-02 15:04:05"))

	// test time.Time value
	u = &User1{}
	d = map[string]any{"name": "inhere", "birthday": time.Now()}
	err = structs.SetValues(u, d)
	assert.NoErr(t, err)
	assert.Eq(t, 0, u.Age)
	assert.Eq(t, "inhere", u.Name)
	assert.False(t, u.Birthday.IsZero())

	// empty birthday value
	u = &User1{}
	d = map[string]any{"name": "inhere", "birthday": ""}
	err = structs.SetValues(u, d)
	assert.Err(t, err)
}

func TestSetValues_useDefaultTag(t *testing.T) {
	data := map[string]any{
		"name": "inhere",
		// "age":  234,
		// "city": "chengdu",
	}

	type User struct {
		Name string `json:"name"`
		Age  int    `json:"age" default:"345"`
		City string `json:"city" default:"shanghai"`
	}

	u := &User{}
	err := structs.SetValues(u, data, structs.WithParseDefault)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 345, u.Age)
	assert.Eq(t, "shanghai", u.City)
}

func TestSetValues_defaultsWithEmptyData(t *testing.T) {
	type Server struct {
		Host string `json:"host" default:"localhost"`
		Port int    `json:"port" default:"8080"`
	}
	type Config struct {
		Name   string `json:"name" default:"app"`
		Server Server `json:"server"`
	}

	for _, data := range []map[string]any{nil, {}} {
		c := &Config{}
		assert.NoErr(t, structs.SetValues(c, data, structs.WithParseDefault))
		assert.Eq(t, "app", c.Name)

		// existing values are kept
		c = &Config{Name: "custom"}
		assert.NoErr(t, structs.SetValues(c, data, structs.WithParseDefault))
		assert.Eq(t, "custom", c.Name)

		// no defaults without the option
		c = &Config{}
		assert.NoErr(t, structs.SetValues(c, data))
		assert.Eq(t, &Config{}, c)
	}

	// empty data for a sub-struct
	c := &Config{}
	data := map[string]any{"server": map[string]any{}}
	assert.NoErr(t, structs.SetValues(c, data, structs.WithParseDefault))
	assert.Eq(t, Server{Host: "localhost", Port: 8080}, c.Server)
}

func TestSetValues_missingValue(t *testing.T) {
	type Address struct {
		City string `json:"city"`
	}
	type User struct {
		Name     string     `json:"name"`
		Age      *int       `json:"age"`
		Address  Address    `json:"address"`
		Company  *Address   `json:"company"`
		Birthday time.Time  `json:"birthday"`
		LoginAt  *time.Time `json:"login_at"`
	}

	now := time.Now()
	keepNil := structs.WithBeforeSetFn(func(_ string, val any, _ reflect.Value) any { return val })

	for _, data := range []map[string]any{
		{"name": "inhere"},
		{"name": "inhere", "age": nil, "address": nil, "company": nil, "birthday": nil, "login_at": nil},
	} {
		for _, optFns := range [][]structs.SetOptFunc{nil, {keepNil}} {
			// a field without a value is not changed
			u := &User{Address: Address{City: "chengdu"}, Birthday: now}
			assert.NoErr(t, structs.SetValues(u, data, optFns...))
			assert.Eq(t, &User{Name: "inhere", Address: Address{City: "chengdu"}, Birthday: now}, u)
		}
	}

	// the hook can still set a value for a nil pointer field
	u := &User{}
	err := structs.SetValues(u, map[string]any{"name": "inhere"}, structs.WithBeforeSetFn(func(name string, val any, _ reflect.Value) any {
		if name == "Age" {
			return 23
		}
		return val
	}))
	assert.NoErr(t, err)
	assert.Eq(t, 23, *u.Age)
	assert.Nil(t, u.Company)
}
