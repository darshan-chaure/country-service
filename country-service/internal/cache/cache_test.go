package cache

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCache_SetGet(t *testing.T) {
	c := NewCache()
	c.Set("key", "value")

	val, ok := c.Get("key")

	assert.True(t, ok)
	assert.Equal(t, "value", val)
}

func TestCache_ConcurrentAccess(t *testing.T) {
	c := NewCache()
	wg := sync.WaitGroup{}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c.Set("k", i)
			c.Get("k")
		}(i)
	}

	wg.Wait()
}