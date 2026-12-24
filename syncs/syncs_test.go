package syncs_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gookit/goutil/syncs"
	"github.com/gookit/goutil/testutil"
	"github.com/gookit/goutil/x/assert"
)

var testSrvAddr string

func TestMain(m *testing.M) {
	s := testutil.NewEchoServer()
	defer s.Close()
	testSrvAddr = "http://" + s.Listener.Addr().String()
	fmt.Println("Test server listen on:", testSrvAddr)

	m.Run()
}

func TestWaitGroupGo(t *testing.T) {
	var wg syncs.WaitGroup
	var counter int32
	expected := int32(5)

	// 启动多个 goroutines
	for i := int32(0); i < expected; i++ {
		wg.Go(func() {
			atomic.AddInt32(&counter, 1)
		})
	}

	// 等待所有 goroutines 完成
	wg.Wait()
	assert.Eq(t, expected, counter)
}

func TestContextValue(t *testing.T) {
	assert.NotEmpty(t, syncs.ContextValue("key", "value"))
}

func TestSafeMap(t *testing.T) {
	t.Run("syncs.NewSafeMap", func(t *testing.T) {
		m := syncs.NewSafeMap[string, int]()
		assert.NotNil(t, m)
		assert.Equal(t, 0, m.Len())
	})

	t.Run("SetAndGet", func(t *testing.T) {
		m := syncs.NewSafeMap[string, int]()
		m.Set("key1", 100)

		value, ok := m.Get("key1")
		assert.True(t, ok)
		assert.Equal(t, 100, value)
	})

	t.Run("GetNonExistentKey", func(t *testing.T) {
		m := syncs.NewSafeMap[string, int]()
		value, ok := m.Get("nonexistent")
		assert.False(t, ok)
		assert.Equal(t, 0, value)
	})

	t.Run("Delete", func(t *testing.T) {
		m := syncs.NewSafeMap[string, int]()
		m.Set("key1", 100)

		// Verify key exists
		_, ok := m.Get("key1")
		assert.True(t, ok)

		// Delete the key
		m.Delete("key1")

		// Verify key is gone
		_, ok = m.Get("key1")
		assert.False(t, ok)
	})

	t.Run("ConcurrentSetAndGet", func(t *testing.T) {
		var wg sync.WaitGroup
		m := syncs.NewSafeMap[int, string]()
		const numGoroutines = 100

		// Concurrently set values
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)

			// Set operation
			go func(i int) {
				defer wg.Done()
				m.Set(i, "value"+string(rune(i+'0')))
			}(i)
		}
		// Wait for all Set operations to complete!
		wg.Wait()

		// Reset WaitGroup for Get operations
		wg = sync.WaitGroup{}

		// Give some time for goroutines to complete
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			// Get operation
			go func(i int) {
				defer wg.Done()
				_, ok := m.Get(i)
				if !ok {
					t.Errorf("Expected key %d to exist", i)
				}
			}(i)
		}
		wg.Wait()
	})

	t.Run("Range", func(t *testing.T) {
		m := syncs.NewSafeMap[string, int]()
		m.Set("a", 1)
		m.Set("b", 2)
		m.Set("c", 3)

		count := 0
		m.Range(func(key string, value int) {
			count++
			assert.Contains(t, []string{"a", "b", "c"}, key)
			assert.Contains(t, []int{1, 2, 3}, value)
		})

		assert.Equal(t, 3, count)
	})

	t.Run("Clear", func(t *testing.T) {
		m := syncs.NewSafeMap[string, int]()
		m.Set("key1", 100)
		m.Set("key2", 200)

		// Verify map has items
		_, ok := m.Get("key1")
		assert.True(t, ok)

		// Clear the map
		m.Clear()

		// Verify map is empty
		_, ok = m.Get("key1")
		assert.False(t, ok)
		_, ok = m.Get("key2")
		assert.False(t, ok)
		assert.Equal(t, 0, m.Len())
	})

	t.Run("MultipleTypes", func(t *testing.T) {
		// Test with different key and value types
		m1 := syncs.NewSafeMap[int, string]()
		m1.Set(1, "one")
		value1, ok1 := m1.Get(1)
		assert.True(t, ok1)
		assert.Equal(t, "one", value1)

		m2 := syncs.NewSafeMap[string, bool]()
		m2.Set("enabled", true)
		value2, ok2 := m2.Get("enabled")
		assert.True(t, ok2)
		assert.Equal(t, true, value2)
	})
}

func TestSafeMapZeroValueUsable(t *testing.T) {
	var m syncs.SafeMap[string, int]
	m.Set("a", 1)
	value, ok := m.Get("a")
	assert.True(t, ok)
	assert.Equal(t, 1, value)
	assert.Equal(t, 1, m.Len())
}

func TestSafeMapLenConcurrentWithSet(t *testing.T) {
	m := syncs.NewSafeMap[int, int]()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				m.Set(g*1000+i, i)
				_ = m.Len()
			}
		}(g)
	}
	wg.Wait()
	assert.Equal(t, 2000, m.Len())
}

func TestSafeMapRangeCallbackCanSet(t *testing.T) {
	m := syncs.NewSafeMap[string, int]()
	m.Set("a", 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		m.Range(func(key string, value int) { m.Set("b", 2) })
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Range deadlocked when callback calls Set")
	}
	_, ok := m.Get("b")
	assert.True(t, ok)
}
