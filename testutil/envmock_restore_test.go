package testutil_test

import (
	"os"
	"testing"

	"github.com/gookit/goutil/testutil"
	"github.com/gookit/goutil/x/assert"
)

func TestMockEnvValue_restore(t *testing.T) {
	mocks := map[string]func(key string, fn func()){
		"MockEnvValue": func(key string, fn func()) {
			testutil.MockEnvValue(key, "new", func(string) { fn() })
		},
		"MockEnvValues": func(key string, fn func()) {
			testutil.MockEnvValues(map[string]string{key: "new"}, fn)
		},
	}

	for name, mock := range mocks {
		t.Run(name, func(t *testing.T) {
			// set, but empty
			t.Setenv("TEST_MOCK_EMPTY", "")
			mock("TEST_MOCK_EMPTY", func() {
				assert.Eq(t, "new", os.Getenv("TEST_MOCK_EMPTY"))
			})
			val, ok := os.LookupEnv("TEST_MOCK_EMPTY")
			assert.True(t, ok)
			assert.Eq(t, "", val)

			// not set
			mock("TEST_MOCK_UNSET", func() {})
			_, ok = os.LookupEnv("TEST_MOCK_UNSET")
			assert.False(t, ok)

			// fn panics
			t.Setenv("TEST_MOCK_PANIC", "old")
			assert.Panics(t, func() {
				mock("TEST_MOCK_PANIC", func() { panic("fail") })
			})
			assert.Eq(t, "old", os.Getenv("TEST_MOCK_PANIC"))
		})
	}
}
