package main

import (
	"container/list"
	"fmt"
)

// Cache is a least-recently-used cache. It holds at most capacity entries;
// when a new key does not fit, it drops the entry that was used longest ago.
// Get and Put both count as a use.
type Cache[K comparable, V any] struct {
	capacity int
	order    *list.List          // *entry[K, V] values, most recently used at the front
	items    map[K]*list.Element // the element of order that holds each key
}

// entry is what the list stores. The key is needed to delete the map entry
// when the element is evicted.
type entry[K comparable, V any] struct {
	key   K
	value V
}

// New returns an empty cache that holds at most capacity entries.
// capacity must be at least 1.
func New[K comparable, V any](capacity int) *Cache[K, V] {
	return &Cache[K, V]{
		capacity: capacity,
		order:    list.New(),
		items:    make(map[K]*list.Element),
	}
}

// Get returns the value stored for key and true, and marks key as the most
// recently used. If key is not in the cache, Get returns the zero value of V
// and false, and changes nothing.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	el, ok := c.items[key]
	if !ok {
		var zero V

		return zero, false
	}

	c.order.MoveToFront(el)

	// container/list predates generics and stores any, so the value needs a
	// type assertion. Only this file puts values into the list, so it holds.
	return el.Value.(*entry[K, V]).value, true
}

// Put stores value for key and marks key as the most recently used. If key
// is new and the cache is full, Put first drops the least recently used entry.
func (c *Cache[K, V]) Put(key K, value V) {
	if el, ok := c.items[key]; ok {
		el.Value.(*entry[K, V]).value = value
		c.order.MoveToFront(el)

		return
	}

	if c.order.Len() >= c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*entry[K, V]).key)
	}

	c.items[key] = c.order.PushFront(&entry[K, V]{key: key, value: value})
}

// Len returns the number of entries in the cache.
func (c *Cache[K, V]) Len() int {
	return c.order.Len()
}

// Keys returns the keys from the most recently used to the least recently
// used, in a new slice.
func (c *Cache[K, V]) Keys() []K {
	keys := make([]K, 0, c.order.Len())
	for el := c.order.Front(); el != nil; el = el.Next() {
		keys = append(keys, el.Value.(*entry[K, V]).key)
	}

	return keys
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
