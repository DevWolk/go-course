Assigning a struct copies it, all fields included. The two variables are then independent.

Passing a struct to a function copies it as well. A function that changes its parameter changes the copy, and the caller sees nothing of it:

```go
func moveRight(v Vertex) {
	v.X++ // changes the copy only
}
```

There are two ways to make the change reach the caller:

- return the changed copy, and let the caller assign it: `v = movedRight(v)`;
- take a pointer: `func moveRight(v *Vertex)`, called as `moveRight(&v)`. The pointer is copied too, but the copy points to the caller's struct.

## Comparing

`==` compares two structs of the same type field by field. Two pointers are equal when they point to the same variable, so `&a == &b` is false even when `a == b`.

`==` compiles only if every field can be compared. A struct with a slice field, for example, cannot: `invalid operation: t == u (struct containing []string cannot be compared)`.

In the condition of an `if`, `for` or `switch`, put a struct literal in parentheses. Otherwise the compiler takes its `{` for the start of the body:

```go
if v == (Vertex{1, 2}) {
```

[Arrays are copied, slices share](#/arrays-and-slices/arrays-are-copied) shows what happens to arrays, slices and maps, also as fields of a struct.
