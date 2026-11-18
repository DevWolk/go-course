package main

import "fmt"

// Cache is a least-recently-used cache. It holds at most capacity entries;
// when a new key does not fit, it drops the entry that was used longest ago.
// Get and Put both count as a use.
type Cache[K comparable, V any] struct {
	capacity int
	// TODO: add the fields you need, for example a map from key to value
	// and the keys in order of use.
}

// New returns an empty cache that holds at most capacity entries.
// capacity must be at least 1.
func New[K comparable, V any](capacity int) *Cache[K, V] {
	return &Cache[K, V]{capacity: capacity}
}

// Get returns the value stored for key and true, and marks key as the most
// recently used. If key is not in the cache, Get returns the zero value of V
// and false, and changes nothing.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	var zero V

	return zero, false // TODO
}

// Put stores value for key and marks key as the most recently used. If key
// is new and the cache is full, Put first drops the least recently used entry.
func (c *Cache[K, V]) Put(key K, value V) {
	// TODO
}

// Len returns the number of entries in the cache.
func (c *Cache[K, V]) Len() int {
	return 0 // TODO
}

// Keys returns the keys from the most recently used to the least recently
// used, in a new slice.
func (c *Cache[K, V]) Keys() []K {
	return nil // TODO
}

type activity struct {
	Sport    string
	Distance float64
}

func main() {
	// K and V appear in no argument of New, so both are written out.
	c := New[string, activity](2)

	c.Put("mon", activity{"run", 10})
	c.Put("tue", activity{"bike", 42})
	c.Get("mon")                        // mon is now the most recent
	c.Put("wed", activity{"swim", 1.5}) // full: drops tue

	fmt.Println(c.Keys(), c.Len())

	a, ok := c.Get("tue")
	fmt.Printf("%+v %v\n", a, ok) // the zero activity and false
}
