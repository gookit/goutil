package structs_test

import (
	"sync"
	"testing"

	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/x/assert"
)

// run with -race: every method that touches the data must take the lock.
func TestData_lockCoversAllAccess(t *testing.T) {
	md := structs.NewData()
	md.Set("key0", 1)

	var wg sync.WaitGroup
	run := func(fn func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				fn()
			}
		}()
	}

	run(func() { md.SetData(map[string]any{"key0": 2}) })
	run(func() { md.Merge(map[string]any{"key1": "abc"}) })
	run(func() { md.ResetData() })
	run(func() { md.Set("key2", true) })
	run(func() { _ = md.Get("key0") })
	run(func() { _ = md.DataLen() })
	run(func() { _ = md.String() })
	wg.Wait()

	md.SetData(map[string]any{"key0": 3})
	assert.Eq(t, 3, md.Get("key0"))
	assert.Eq(t, 1, md.DataLen())
}
