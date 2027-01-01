package envutil_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/goutil/envutil"
	"github.com/gookit/goutil/x/assert"
)

func Test_dotenv(t *testing.T) {
	std := envutil.StdDotenv()
	assert.NotNil(t, std)
	assert.False(t, std.UnloadEnv())

	err := envutil.LoadEnvFiles("testdata")
	assert.NoErr(t, err)
	// dump.P(std.LoadedData())

	// check env value
	assert.Eq(t, "dev", envutil.Getenv("T_APP_ENV"))
	assert.True(t, envutil.GetBool("T_APP_DEBUG"))
	assert.Eq(t, "", envutil.Getenv("T_APP_NAME"))
	assert.Eq(t, "value has space", envutil.Getenv("T_APP_VAL1"))
	assert.Eq(t, "value has = char", envutil.Getenv("T_APP_VAL2"))
	assert.False(t, envutil.HasEnv("T_INVALID"))
	assert.Empty(t, envutil.Getenv("T_INVALID"))

	// check loaded
	assert.NotEmpty(t, std.LoadedFiles())
	assert.NotEmpty(t, std.LoadedData())

	// LoadFiles
	err = std.LoadFiles(".env.prod")
	assert.NoErr(t, err)
	assert.Len(t, std.LoadedFiles(), 2)

	// check env value
	assert.Eq(t, "prod", envutil.Getenv("T_APP_ENV"))
	assert.False(t, envutil.GetBool("T_APP_DEBUG"))

	// load contents
	err = std.LoadText(`
# comments
T_APP_KEY009 = value009
`)
	assert.NoErr(t, err)
	assert.Eq(t, "value009", envutil.Getenv("T_APP_KEY009"))

	// unload env
	assert.True(t, std.UnloadEnv())
	assert.False(t, envutil.HasEnv("T_APP_ENV"))
	assert.False(t, envutil.HasEnv("T_APP_DEBUG"))

	// reset
	std.Reset()
	assert.Empty(t, std.LoadedFiles())
}

func Test_Dotenv_loadGlob(t *testing.T) {
	std := envutil.StdDotenv()
	defer std.Reset()

	err := envutil.LoadEnvFiles("testdata", ".env.*")
	assert.NoErr(t, err)

	assert.NotEmpty(t, std.LoadedFiles())
}

func Test_Dotenv_notExistFile(t *testing.T) {
	err := envutil.LoadEnvFiles("testdata", "not-exist-file.env")
	assert.Err(t, err)

	err = envutil.DotenvLoad(func(cfg *envutil.Dotenv) {
		cfg.IgnoreNotExist = true
		cfg.Files = []string{"not-exist-file.env"}
	})
	assert.NoErr(t, err)
}

func Test_Dotenv_envPriority(t *testing.T) {
	const key = "T_APP_ENV"

	t.Run("os env first", func(t *testing.T) {
		c := envutil.NewDotenv()
		t.Setenv(key, "local")

		err := c.LoadText("T_APP_ENV=dev")
		assert.NoErr(t, err)
		assert.Eq(t, "local", os.Getenv(key))
	})

	t.Run("dotenv first", func(t *testing.T) {
		c := envutil.NewDotenv()
		c.DotenvFirst = true
		t.Setenv(key, "local")

		err := c.LoadText("T_APP_ENV=dev")
		assert.NoErr(t, err)
		assert.Eq(t, "dev", os.Getenv(key))
	})
}

func Test_Dotenv_upperKey(t *testing.T) {
	t.Setenv("t_app_key", "")
	t.Setenv("T_APP_KEY", "")

	c := envutil.NewDotenv()
	c.UpperKey = false
	c.DotenvFirst = true

	assert.NoErr(t, c.LoadText("t_app_key=value"))
	assert.Eq(t, map[string]string{"t_app_key": "value"}, c.LoadedData())
}

func Test_Dotenv_loadFirstExist(t *testing.T) {
	t.Run("first existing file only", func(t *testing.T) {
		c := envutil.NewDotenv()
		defer c.Reset()
		c.BaseDir = "testdata"
		c.DotenvFirst = true
		c.LoadFirstExist = true
		c.IgnoreNotExist = true

		err := c.LoadFiles("not-exist-file.env", ".env.prod", ".env")
		assert.NoErr(t, err)
		assert.Eq(t, []string{filepath.Join("testdata", ".env.prod")}, c.LoadedFiles())
		assert.Eq(t, "prod", os.Getenv("T_APP_ENV"))
	})

	t.Run("files loaded by an earlier call", func(t *testing.T) {
		c := envutil.NewDotenv()
		defer c.Reset()
		c.BaseDir = "testdata"
		c.DotenvFirst = true
		c.IgnoreNotExist = true
		assert.NoErr(t, c.LoadFiles(".env"))
		assert.Eq(t, "dev", os.Getenv("T_APP_ENV"))

		c.LoadFirstExist = true
		err := c.LoadFiles("not-exist-file.env", ".env.prod")
		assert.NoErr(t, err)
		assert.Eq(t, []string{filepath.Join("testdata", ".env"), filepath.Join("testdata", ".env.prod")}, c.LoadedFiles())
		assert.Eq(t, "prod", os.Getenv("T_APP_ENV"))
	})
}

func Test_Dotenv_trimFileWithBaseDir(t *testing.T) {
	c := envutil.NewDotenv()
	defer c.Reset()
	c.BaseDir = "testdata"

	err := c.LoadFiles(" .env.prod ")
	assert.NoErr(t, err)
	assert.Eq(t, []string{filepath.Join("testdata", ".env.prod")}, c.LoadedFiles())
}

func Test_Dotenv_zeroValue(t *testing.T) {
	// A Dotenv built as a struct literal (not via NewDotenv) must not
	// panic on a nil loadData map when loading values.
	c := &envutil.Dotenv{UpperKey: true, DotenvFirst: true}
	defer c.Reset()

	assert.NoErr(t, c.LoadText("T_ZERO_VALUE_KEY=zero"))
	assert.Eq(t, "zero", os.Getenv("T_ZERO_VALUE_KEY"))
	assert.Eq(t, map[string]string{"T_ZERO_VALUE_KEY": "zero"}, c.LoadedData())

	// The zero value is usable too.
	var z envutil.Dotenv
	defer z.Reset()
	assert.NoErr(t, z.LoadText("T_ZERO_VALUE_KEY2=zero2"))
	assert.Eq(t, "zero2", os.Getenv("T_ZERO_VALUE_KEY2"))
}

func TestDotenv_UnloadEnv_restoreOverwritten(t *testing.T) {
	t.Setenv("T_DOTENV_OLD", "from-os")
	t.Setenv("T_DOTENV_EMPTY", "")

	c := envutil.NewDotenv()
	c.DotenvFirst = true
	assert.NoErr(t, c.LoadText("T_DOTENV_OLD=first\nT_DOTENV_EMPTY=first\nT_DOTENV_NEW=first"))
	// loading again must not take the loaded value for the original one
	assert.NoErr(t, c.LoadText("T_DOTENV_OLD=second"))
	assert.Eq(t, "second", os.Getenv("T_DOTENV_OLD"))

	c.Reset()
	assert.Eq(t, "from-os", os.Getenv("T_DOTENV_OLD"))
	val, ok := os.LookupEnv("T_DOTENV_EMPTY")
	assert.True(t, ok)
	assert.Eq(t, "", val)
	assert.False(t, envutil.HasEnv("T_DOTENV_NEW"))

	// Reset also forgets the old values
	t.Setenv("T_DOTENV_OLD", "changed")
	assert.NoErr(t, c.LoadText("T_DOTENV_OLD=third"))
	assert.True(t, c.UnloadEnv())
	assert.Eq(t, "changed", os.Getenv("T_DOTENV_OLD"))
}
