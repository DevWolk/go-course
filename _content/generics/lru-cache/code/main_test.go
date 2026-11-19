package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// op is one call on a Cache[string, int]: a Put, or a Get with its expected
// result.
type op struct {
	get    bool
	key    string
	value  int  // Put: the value to store; Get: the value expected
	wantOK bool // Get only
}

func put(key string, value int) op { return op{key: key, value: value} }
func get(key string, want int) op  { return op{get: true, key: key, value: want, wantOK: true} }
func miss(key string) op           { return op{get: true, key: key} }

func (o op) String() string {
	if o.get {
		return fmt.Sprintf("Get(%q)", o.key)
	}

	return fmt.Sprintf("Put(%q, %d)", o.key, o.value)
}

func TestCache(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
		ops      []op
		wantKeys []string // most recently used first
	}{
		{
			name: "fills up to capacity", capacity: 3,
			ops:      []op{put("a", 1), put("b", 2), put("c", 3), get("a", 1), get("b", 2), get("c", 3)},
			wantKeys: []string{"c", "b", "a"},
		},
		{
			name: "drops the oldest key when full", capacity: 2,
			ops:      []op{put("a", 1), put("b", 2), put("c", 3), miss("a"), get("b", 2), get("c", 3)},
			wantKeys: []string{"c", "b"},
		},
		{
			name: "Get makes a key the most recent", capacity: 2,
			ops:      []op{put("a", 1), put("b", 2), get("a", 1), put("c", 3), miss("b"), get("a", 1)},
			wantKeys: []string{"a", "c"},
		},
		{
			name: "Put on an existing key updates it and makes it the most recent", capacity: 2,
			ops:      []op{put("a", 1), put("b", 2), put("a", 10), put("c", 3), miss("b"), get("a", 10)},
			wantKeys: []string{"a", "c"},
		},
		{
			name: "updating a key does not evict", capacity: 2,
			ops:      []op{put("a", 1), put("b", 2), put("b", 20), put("b", 200), get("a", 1)},
			wantKeys: []string{"a", "b"},
		},
		{
			name: "a miss changes nothing", capacity: 2,
			ops:      []op{put("a", 1), put("b", 2), miss("z"), put("c", 3), miss("a")},
			wantKeys: []string{"c", "b"},
		},
		{
			name: "capacity one", capacity: 1,
			ops:      []op{put("a", 1), put("b", 2), miss("a"), get("b", 2)},
			wantKeys: []string{"b"},
		},
		{
			name: "empty cache", capacity: 2,
			ops:      []op{miss("a")},
			wantKeys: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New[string, int](tt.capacity)

			var done []string

			for _, o := range tt.ops {
				done = append(done, o.String())

				if !o.get {
					c.Put(o.key, o.value)
					continue
				}

				got, ok := c.Get(o.key)
				if got != o.value || ok != o.wantOK {
					t.Fatalf("New(%d), then %s: the last Get returned %d, %v; want %d, %v",
						tt.capacity, strings.Join(done, ", "), got, ok, o.value, o.wantOK)
				}
			}

			if got := c.Keys(); !slices.Equal(got, tt.wantKeys) {
				t.Errorf("New(%d), then %s: Keys() = %q; want %q (most recently used first)",
					tt.capacity, strings.Join(done, ", "), got, tt.wantKeys)
			}

			if got := c.Len(); got != len(tt.wantKeys) {
				t.Errorf("New(%d), then %s: Len() = %d; want %d",
					tt.capacity, strings.Join(done, ", "), got, len(tt.wantKeys))
			}
		})
	}
}

func TestGetMissReturnsZeroValue(t *testing.T) {
	t.Run("struct value", func(t *testing.T) {
		c := New[int, activity](1)
		c.Put(1, activity{"run", 10})

		got, ok := c.Get(2)
		if got != (activity{}) || ok {
			t.Errorf("Get on a missing key = %+v, %v; want the zero activity and false", got, ok)
		}
	})

	t.Run("pointer value", func(t *testing.T) {
		c := New[string, *activity](1)

		got, ok := c.Get("x")
		if got != nil || ok {
			t.Errorf("Get on a missing key = %v, %v; want nil, false", got, ok)
		}
	})
}

func TestKeysReturnsCopy(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)

	keys := c.Keys()
	if len(keys) != 2 {
		t.Fatalf("after Put(a), Put(b): Keys() = %q; want [\"b\" \"a\"]", keys)
	}

	keys[0] = "z"

	if got := c.Keys(); !slices.Equal(got, []string{"b", "a"}) {
		t.Errorf("changing the slice from Keys changed the cache: Keys() = %q; want [\"b\" \"a\"]. Return a new slice.", got)
	}
}
