Create a custom set type.

Sometimes it is necessary to define a custom data structure of some type, like a set.
In this exercise you will define your own set.
How it works internally doesn't matter, as long as it behaves like a set of unique elements.

## Implementation

The starting code declares `Set` as a map; you may choose another type.

- `Subset(s1, s2)` reports whether every element of `s1` is also in `s2`.
- `Disjoint(s1, s2)` reports whether the sets have no element in common.
- `Difference(s1, s2)` returns the elements of `s1` that are not in `s2`.
- `String` returns the elements in any order. The comment above `Set` gives the format; the verb `%q` ([String formatting and number parsing](#/everyday/formatting-and-parsing)) quotes and escapes a string.
