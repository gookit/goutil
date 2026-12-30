package structs_test

import (
	"testing"
	"time"

	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/x/assert"
)

func TestInitDefaults_TimePointer(t *testing.T) {
	type config struct {
		At    *time.Time `default:"2025-04-23 15:04:05"`
		Value time.Time  `default:"2025-04-23 15:04:05"`
	}
	withTime := func(opt *structs.InitOptions) { opt.ParseTime = true }

	c := &config{}
	assert.NoErr(t, structs.InitDefaults(c, withTime))
	assert.NotNil(t, c.At)
	assert.Eq(t, "2025-04-23 15:04:05", c.At.Format("2006-01-02 15:04:05"))
	assert.True(t, c.At.Equal(c.Value))

	// keep an existing value
	now := time.Now()
	c = &config{At: &now}
	assert.NoErr(t, structs.InitDefaults(c, withTime))
	assert.True(t, c.At.Equal(now))
}
