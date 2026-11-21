A least-recently-used (LRU) cache keeps a fixed number of entries. When it is full and a new key arrives, it drops the entry that nobody has read or written for the longest time. A cache has nothing to do with the types of its keys and values, which makes it a good fit for a generic type with two parameters:

```go
type Cache[K comparable, V any] struct { ... }
```

`K` is used as a map key, so it must be `comparable`. `V` is only stored and returned, so `any` is enough. Pick the loosest constraint the code allows: every extra requirement shuts out some types.

## Writing the type arguments

`New[K, V](capacity int)` takes only an `int`. Neither `K` nor `V` appears in its arguments, so the caller names both: `New[string, activity](2)`. Once `c` exists, its type `*Cache[string, activity]` fixes `K` and `V` for every method call, and `c.Put("mon", a)` needs no brackets.

## Returning "nothing"

When `Get` misses, it still has to return a `V`. As in [Ordered types and the cmp package](#/generics/cmp-ordered), declare `var zero V` and return it with `false`. For a struct `V` that is the struct with all fields zero, for a pointer `V` it is `nil`; the `bool` tells the caller which case it got.

## Generic helper types

A cache needs two things: a map to find a key quickly, and an order of use to know which entry to drop. One way, in O(1) per operation, is the standard `container/list` package: a doubly linked list where `MoveToFront`, `PushFront`, `Back` and `Remove` are cheap. Keep a `map[K]*list.Element` that points into the list.

`container/list` predates generics: its elements hold `Value any`. Store a small generic struct in it, such as `entry[K, V]` with the key and the value, and get it back with a type assertion, `el.Value.(*entry[K, V])`. The key in the entry is what lets you delete the map entry when you drop the oldest element. The assertion cannot fail as long as only your code puts values into the list, and the cache's own API stays fully typed.

A simpler design is fine too: a map for the values and a `[]K` of keys in order of use, where a use moves the key to the front. Moving a key costs O(n), which does not matter for small capacities.

The cache is not safe for use from several goroutines at once; a cache shared between goroutines needs a `sync.Mutex` around each method ([sync.Mutex](#/concurrency/sync-mutex), in the next chapter).

## Your task

Implement `Cache`: add the fields you need, set them up in `New`, then write `Get`, `Put`, `Len` and `Keys`. The tests replay sequences of calls such as `Put(a), Put(b), Get(a), Put(c)` and check which keys survive and in what order `Keys` returns them. In that sequence the cache has capacity 2, `Get(a)` makes `a` the most recent, so `Put(c)` drops `b`.

Rules the tests check:

- `Get` and `Put` both make the key the most recently used; a `Get` that misses changes nothing.
- `Put` on a key that is already there replaces its value and never evicts.
- `Keys` returns a new slice, most recently used first.
