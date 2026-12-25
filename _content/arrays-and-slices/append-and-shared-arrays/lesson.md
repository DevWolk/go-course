[`append`](#/arrays-and-slices/appending-to-a-slice) writes into the array behind the slice as long as there is [capacity](#/arrays-and-slices/slice-length-and-capacity) left. It does not know whether another slice uses the same place in the array. So two appends to one slice can write to the same element:

```go
path := make([]int, 2, 4) // length 2, room for 2 more
a := append(path, 3)
b := append(path, 4)
fmt.Println(a, b) // [0 0 4] [0 0 4]
```

Without spare capacity each `append` allocates a new array, and the result is `[0 0 3] [0 0 4]`. The code is the same, so this mistake can stay hidden until a slice happens to have room.

`s = append(s, x)`, which assigns to the slice it appends to, is safe while no other slice uses the array after `s`. When you need a slice that shares nothing, copy it first:

- `c := slices.Clone(s)` returns a copy. The [`slices`](https://pkg.go.dev/slices) package came with Go 1.21.
- `copy(dst, src)` copies elements into a slice that exists, as many as the shorter of the two holds. It does not make `dst` longer: `c := make([]int, len(s))`, then `copy(c, s)`.

Without a copy, a *full slice expression* limits what `append` can reach. `s[low:high:max]` is `s[low:high]` with a capacity of `max-low`. After `left := s[:2:2]` the length and the capacity of `left` are both 2, so the next `append` to it allocates a new array and leaves the rest of `s` alone. Assigning to `left[0]` still changes `s[0]`.

## Your task

The three functions in the editor write into an array that something else still uses. Run the program to see the wrong results, then fix them:

1. `Fork` returns two slices, `path` followed by `a` and `path` followed by `b`. Neither may change the other, or the array of `path`.
2. `Without` returns a new slice with the elements of `s` except `s[i]`, and leaves `s` as it was. In `append(a, b...)` the dots pass all elements of `b` ([Variadic functions](#/arrays-and-slices/variadic-functions)). `append(s[:i], s[i+1:]...)` moves the later elements down inside the array of `s`. That is fine only when nobody needs the old `s`.
3. `SplitAt` returns the first `i` elements of `s` and the rest. When the caller appends to `left`, `right` must stay as it is. It need not copy anything.
