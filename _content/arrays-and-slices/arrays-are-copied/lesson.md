Assigning an array copies all its elements, and so does passing it to a function. An array behaves like a [struct](#/pointers-and-structs/copying-and-comparing-structs) here.

Assigning or passing a slice copies only its description: which array, which section. Both slices [refer to the same array](#/arrays-and-slices/slices-are-like-references-to-arrays), so a change to an element through one is visible through the other.

| Value | `b := a` copies | `b[0] = 9` changes `a` |
| --- | --- | --- |
| array `[3]int` | the elements | no |
| slice `[]int` | the reference to the array | yes |
| [map](#/maps-and-functions/maps) `map[int]int` | the reference to the map | yes |

So a function can change the elements of a slice that it receives. It cannot change the length of the caller's slice. A function that appends returns the new slice, as [`append`](#/arrays-and-slices/appending-to-a-slice) itself does.

A copied struct keeps the difference: an array field is copied with its elements, and a slice or map field still shares them with the original.

## Comparing

`==` works on two arrays of the same type and compares the elements. The length is part of the type, so a `[2]int` and a `[3]int` cannot be compared.

A slice or a map can be compared to `nil` only: `invalid operation: a == b (slice can only be compared to nil)`. [`slices.Equal`](https://pkg.go.dev/slices#Equal) compares the elements of two slices, and [`maps.Equal`](https://pkg.go.dev/maps#Equal) those of two maps.
