package structs_test

import (
	"testing"
	"time"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/testutil"
	"github.com/gookit/goutil/x/assert"
)

func TestInitDefaults(t *testing.T) {
	type User struct {
		Name string `default:"inhere"`
		Age  int    `default:""`
		city string `default:""`
	}

	u := &User{}
	err := structs.InitDefaults(u)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 0, u.Age)
	assert.Eq(t, "", u.city)
	// dump.P(u)

	type User1 struct {
		Name string `default:"inhere"`
		Age  int32  `default:"30"`
		city string `default:"val0"`
	}

	u1 := &User1{}
	err = structs.InitDefaults(u1)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u1.Name)
	assert.Eq(t, int32(30), u1.Age)
	assert.Eq(t, "", u1.city)
	// dump.P(u1)
	// fmt.Printf("%+v\n", u1)
}

func TestInitDefaults_error(t *testing.T) {
	err := structs.InitDefaults([]string{"invalid"})
	assert.ErrMsg(t, err, "must be provider an pointer value")

	err = structs.InitDefaults(nil)
	assert.ErrMsg(t, err, "must be provider an pointer value")

	var i1 *int
	err = structs.InitDefaults(i1)
	assert.ErrMsg(t, err, "must be provider an pointer value")

	arr := []string{"invalid"}
	err = structs.InitDefaults(&arr)
	assert.ErrMsg(t, err, "must be provider an struct value")

	type User struct {
		Name string `default:"inhere"`
		Age  int    `default:"abc"`
	}

	u := &User{}
	err = structs.InitDefaults(u)
	assert.ErrSubMsg(t, err, `parsing "abc": invalid syntax`)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 0, u.Age)
	// dump.P(u)
}

func TestInitDefaults_parseEnv(t *testing.T) {
	type Child struct {
		Name string `default:"${ NAME | child-name }"`
	}
	type App struct {
		Name   string `default:"${ APP_NAME | my-app }"`
		Env    string `default:"${ APP_ENV | dev}"`
		Debug  bool   `default:"${ APP_DEBUG | false}"`
		Child1 Child  `default:""`
		Child2 Child  `default:"" defaultenvprefix:"APP_CHILD_"`
	}

	optFn := func(opt *structs.InitOptions) {
		opt.ParseEnv = true
	}

	// use default value
	obj := &App{}
	err := structs.InitDefaults(obj, optFn)
	assert.NoErr(t, err)
	assert.Eq(t, "my-app", obj.Name)
	assert.Eq(t, "dev", obj.Env)
	assert.False(t, obj.Debug)
	assert.Eq(t, "child-name", obj.Child1.Name)
	assert.Eq(t, "child-name", obj.Child2.Name)

	// load from env
	obj = &App{}
	testutil.MockEnvValues(map[string]string{
		"APP_NAME":       "goods",
		"APP_ENV":        "prod",
		"APP_DEBUG":      "true",
		"NAME":           "child1",
		"APP_CHILD_NAME": "child2",
	}, func() {
		err := structs.InitDefaults(obj, optFn)
		assert.NoErr(t, err)
	})

	assert.Eq(t, "goods", obj.Name)
	assert.Eq(t, "prod", obj.Env)
	assert.True(t, obj.Debug)
	assert.Eq(t, "child1", obj.Child1.Name)
	assert.Eq(t, "child2", obj.Child2.Name)
}

func TestInitDefaults_envPrefixAfterNestStruct(t *testing.T) {
	type Child struct {
		Name string `default:"${NAME|child}"`
	}
	type Server struct {
		Before string  `default:"${HOST|none}"`
		Child  Child   `default:"" defaultenvprefix:"CHILD_"`
		After  string  `default:"${HOST|none}"`
		Ptr    *Child  `default:"" defaultenvprefix:"PTR_"`
		Last   *string `default:"${HOST|none}"`
	}
	type App struct {
		Server Server `default:"" defaultenvprefix:"APP_"`
		Host   string `default:"${HOST|none}"`
	}

	obj := &App{}
	testutil.MockEnvValues(map[string]string{
		"HOST":           "root-host",
		"APP_HOST":       "app-host",
		"APP_CHILD_HOST": "child-host",
		"APP_CHILD_NAME": "child-name",
		"APP_PTR_HOST":   "ptr-host",
		"APP_PTR_NAME":   "ptr-name",
	}, func() {
		assert.NoErr(t, structs.InitDefaults(obj, func(opt *structs.InitOptions) {
			opt.ParseEnv = true
		}))
	})

	assert.Eq(t, "app-host", obj.Server.Before)
	assert.Eq(t, "child-name", obj.Server.Child.Name)
	assert.Eq(t, "app-host", obj.Server.After)
	assert.Eq(t, "ptr-name", obj.Server.Ptr.Name)
	assert.Eq(t, "app-host", *obj.Server.Last)
	assert.Eq(t, "root-host", obj.Host)
}

func TestInitDefaults_parseTime(t *testing.T) {
	type User struct {
		Name     string        `default:"inhere"`
		Age      int           `default:"30"`
		DurVal   time.Duration `default:"1h"`
		Birthday time.Time     `default:"2022-01-01 13:34:45"`
	}

	u := &User{}
	err := structs.InitDefaults(u, func(opt *structs.InitOptions) {
		opt.ParseTime = true
	})
	dump.P(u)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 30, u.Age)
	assert.Eq(t, time.Hour, u.DurVal)
	assert.Eq(t, "2022-01-01 13:34:45", u.Birthday.Format("2006-01-02 15:04:05"))

	// not enable ParseTime
	u1 := &User{}
	assert.Err(t, structs.InitDefaults(u1))
}

func TestInitDefaults_convTypeError(t *testing.T) {
	type User struct {
		Name string `default:"inhere"`
		Age  int    `default:"abc"`
	}

	u := &User{}
	err := structs.InitDefaults(u)
	assert.ErrSubMsg(t, err, `parsing "abc": invalid syntax`)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 0, u.Age)
	// dump.P(u)
}

type ExtraDefault struct {
	City   string `default:"chengdu"`
	Github string `default:"https://github.com/inhere"`
}

func TestInitDefaults_nestStruct(t *testing.T) {
	type User struct {
		Name  string       `default:"inhere"`
		Age   int          `default:"30"`
		Extra ExtraDefault `default:""`
	}

	u := &User{}
	err := structs.InitDefaults(u)
	dump.P(u)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 30, u.Age)
	assert.Eq(t, "chengdu", u.Extra.City)
	assert.Eq(t, "https://github.com/inhere", u.Extra.Github)

	u = &User{Extra: ExtraDefault{Github: "some url"}}
	err = structs.InitDefaults(u)
	// dump.P(u)
	assert.NoErr(t, err)
	assert.Eq(t, "chengdu", u.Extra.City)
	assert.Eq(t, "some url", u.Extra.Github)
}

func TestInitDefaults_ptrStructField(t *testing.T) {
	// test for pointer struct field
	type User struct {
		Name  string        `default:"inhere"`
		Age   int           `default:"30"`
		Extra *ExtraDefault `default:""`
	}

	u := &User{}
	err := structs.InitDefaults(u)
	dump.P(u)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 30, u.Age)
	assert.Eq(t, "chengdu", u.Extra.City)
	assert.Eq(t, "https://github.com/inhere", u.Extra.Github)

	u = &User{Extra: &ExtraDefault{Github: "some url"}}
	err = structs.InitDefaults(u)
	// dump.P(u)
	assert.NoErr(t, err)
	assert.Eq(t, "chengdu", u.Extra.City)
	assert.Eq(t, "some url", u.Extra.Github)
}

func TestInitDefaults_sliceField(t *testing.T) {
	type InitSliceFld struct {
		Name   string   `default:"inhere"`
		Age    int      `default:""`
		Tags   []string `default:"php,go"`
		TagIds []int64  `default:"34,456"`
	}

	u := &InitSliceFld{}
	err := structs.InitDefaults(u)
	dump.P(u)

	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, []string{"php", "go"}, u.Tags)
	assert.Eq(t, []int64{34, 456}, u.TagIds)
}

func TestInitDefaults_initStructSlice(t *testing.T) {
	// test for slice struct field
	type User struct {
		Name  string         `default:"inhere"`
		Age   int            `default:"30"`
		Extra []ExtraDefault `default:""`
	}

	u := &User{}
	err := structs.Init(u)
	// dump.P(u)
	assert.NoErr(t, err)
	assert.Empty(t, u.Extra)

	u = &User{Extra: []ExtraDefault{{City: "sh"}, {Github: "some url"}}}
	err = structs.Init(u)
	dump.P(u)
	assert.NoErr(t, err)
	assert.NotEmpty(t, u.Extra)
	assert.Eq(t, "sh", u.Extra[0].City)
	assert.NotEmpty(t, u.Extra[0].Github)
	assert.Eq(t, "chengdu", u.Extra[1].City)
	assert.Eq(t, "some url", u.Extra[1].Github)

	// test for slice struct field
	type User1 struct {
		Name  string          `default:"inhere"`
		Age   int             `default:"30"`
		Extra []*ExtraDefault `default:""`
	}

	u1 := &User1{}
	err = structs.Init(u1)
	dump.P(u1)
	assert.NoErr(t, err)
	assert.Empty(t, u1.Extra)

	// test for not empty slice struct field
	u2 := &User1{Extra: []*ExtraDefault{{City: "sh"}}}
	err = structs.Init(u2)
	// dump.P(u2)
	assert.NoErr(t, err)
	assert.Eq(t, "sh", u2.Extra[0].City)
	assert.NotEmpty(t, "sh", u2.Extra[0].Github)
}

func TestInitDefaults_ptrField(t *testing.T) {
	type User struct {
		Name string `default:"inhere"`
		Age  *int   `default:"30"`
		City string `default:"cd"`
	}

	u := &User{City: "sh"}
	err := structs.InitDefaults(u)
	dump.P(u)
	assert.NoErr(t, err)
	assert.Eq(t, "inhere", u.Name)
	assert.Eq(t, 30, *u.Age)
	assert.Eq(t, "sh", u.City)
}

// https://github.com/gookit/goutil/issues/172
// panic: reflect.Set: value of type []int is not assignable to type [3]int
func TestIssues172(t *testing.T) {
	type Config struct {
		Ints [3]int `default:"1,2,3"`
	}

	var c Config

	err := structs.InitDefaults(&c)
	assert.NoErr(t, err)
	assert.Eq(t, [3]int{1, 2, 3}, c.Ints)
}

func TestInitDefaults_nilSliceElem(t *testing.T) {
	type Item struct {
		Name string `default:"inhere"`
	}
	type Conf struct {
		Items []*Item `default:""`
	}

	c := &Conf{Items: []*Item{nil, {}}}
	assert.NoErr(t, structs.InitDefaults(c))
	assert.Nil(t, c.Items[0])
	assert.Eq(t, "inhere", c.Items[1].Name)
}
