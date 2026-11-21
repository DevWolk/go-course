This exercise uses [Range](#/arrays-and-slices/range) over a slice and over a
map. Over a map, `range` visits the keys in no fixed order, and the order can
change from one run to the next:

```go
hash := map[int]int{9: 10, 99: 20, 999: 30}
for k, v := range hash {
	fmt.Println(k, v)
}
```

## Defining types

A type definition creates a new named type, distinct from every other type,
even one with the same underlying type.

```go
type File []bool
```

`File` here refers to a single vertical column on a chessboard, commonly
labeled A to H. Each square in this column is a Boolean value marking whether
it is occupied. Once `File` is defined, other definitions can use it:

```go
type Chessboard map[string]File

board := Chessboard{
	"A": File{true, false, true},
	"B": File{false, true, false},
}
```

`Chessboard` maps file identifiers to `File` values. Without these type
definitions, `board` would be a `map[string][]bool`, which says less about what
it represents.

## Instructions
