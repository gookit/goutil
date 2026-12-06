package mathutil_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/gookit/goutil/mathutil"
	"github.com/gookit/goutil/x/assert"
)

func TestRandomInt(t *testing.T) {
	min, max := 1000, 9999

	for i := 0; i < 5; i++ {
		val := mathutil.RandomInt(min, max)
		fmt.Println(val)
		assert.True(t, val >= min)
		assert.True(t, val <= max)

		seed := time.Now().UnixNano()
		val = mathutil.RandomIntWithSeed(min, max, seed)
		assert.True(t, val >= min)
	}

	assert.True(t, mathutil.RandInt(min, max) > 999)
	assert.True(t, mathutil.RandIntWithSeed(min, max, 23) > 999)
}

func TestRandomIntWideRanges(t *testing.T) {
	for _, bounds := range [][2]int{{math.MinInt, 0}, {-1, math.MaxInt}, {math.MinInt, math.MaxInt}} {
		t.Run(fmt.Sprint(bounds), func(t *testing.T) {
			for seed := int64(0); seed < 32; seed++ {
				for _, value := range []int{
					mathutil.RandomInt(bounds[0], bounds[1]),
					mathutil.RandInt(bounds[0], bounds[1]),
					mathutil.RandomIntWithSeed(bounds[0], bounds[1], seed),
					mathutil.RandIntWithSeed(bounds[0], bounds[1], seed),
				} {
					assert.True(t, value >= bounds[0] && value < bounds[1])
				}
			}
		})
	}
}

func TestRandomIntSeedCompatibility(t *testing.T) {
	for _, bounds := range [][2]int{{0, 1}, {1, 100}, {-100, 100}, {math.MinInt, -1}, {0, math.MaxInt}} {
		t.Run(fmt.Sprint(bounds), func(t *testing.T) {
			for seed := int64(0); seed < 32; seed++ {
				want := bounds[0] + rand.New(rand.NewSource(seed)).Intn(bounds[1]-bounds[0])
				assert.Equal(t, want, mathutil.RandomIntWithSeed(bounds[0], bounds[1], seed))
				assert.Equal(t, want, mathutil.RandIntWithSeed(bounds[0], bounds[1], seed))
			}
		})
	}
}
