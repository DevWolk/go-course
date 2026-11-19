A collection type offers iterators as methods that return `iter.Seq` or `iter.Seq2`. The convention from the `iter` package:

- `All` walks every element in the natural order of the type: `func (s *Set[V]) All() iter.Seq[V]`.
- `Backward` walks in the opposite order, where that makes sense.
- Other iterators are named for what they produce: `Keys`, `Values`, `Lines`, or `Scan(min, max)` when they take arguments.

The method returns a function and does no work itself; the walk happens when a loop calls that function. Callers then range over your type as they would over a slice, and they can stop at any point without knowing how the type stores its data.

## Recursive walks

A tree is walked recursively, and the recursion is where early exit goes wrong. When `yield` returns `false` deep inside the tree, returning from the innermost call is not enough: the calls above it would carry on with their own values and right subtrees, and call `yield` again. Each level has to learn that the walk is over. The usual way is a helper that returns a `bool`, `false` meaning "stop":

```go
func (n *node) walk(yield func(int) bool) bool {
	if n == nil {
		return true // an empty subtree: nothing to do, keep going
	}
	// ... return false as soon as a subtree or yield returns false
}
```

The method then only starts the walk: `return func(yield func(int) bool) { t.root.walk(yield) }`.

## Your task

`Tree` is a binary search tree: smaller values go to the left, others to the right. Walking it left subtree, node, right subtree visits the values in ascending order.

1. Write `All`, which yields the values in ascending order.
2. Write `Backward`, which yields them in descending order.

Both must stop calling `yield` as soon as it returns `false`. The tests call your iterators by hand with a `yield` that returns `false` after a given number of values and record every call, so a missing check shows up as a failed test with the extra values, not as a panic.

When the tests pass, press Run: `main` prints the tree in order and then the three largest values, taken from `Backward` with `break`.
