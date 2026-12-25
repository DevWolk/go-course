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

small := Chessboard{
	"A": File{true, false, true},
	"B": File{false, true, false},
}
```

`Chessboard` maps file identifiers to `File` values. Without these type
definitions, `small` would be a `map[string][]bool`, which says less about what
it represents.

## Instructions

As a chess enthusiast, you would like to write your own version of the game.
Yes, there may be plenty of implementations of chess available online already, but yours will be unique!

Each square of the chessboard is identified by a letter-number pair:

- The horizontal rows of squares, called ranks, are numbered 1 through 8.
- The vertical columns of squares, called files, are labeled A through H.

```text
   A B C D E F G H
 8 # _ _ _ # _ _ # 8
 7 _ _ _ _ _ _ _ _ 7
 6 _ _ _ _ # _ _ # 6
 5 _ # _ _ _ _ _ # 5
 4 _ _ _ _ _ _ # # 4
 3 # _ # _ _ _ _ # 3
 2 _ _ _ _ _ _ _ # 2
 1 # _ _ _ _ _ _ # 1
   A B C D E F G H
```

A `#` marks an occupied square. In the examples below, `board` is this chessboard.

## 1. Given a Chessboard and a File, count how many squares are occupied

Implement the `CountInFile(board Chessboard, file string) int` function.
It should count the occupied squares by ranging over the squares of that file.
Return an integer.
Return a count of zero (`0`) if the given file cannot be found in the map.

```go
CountInFile(board, "A")
// => 3
```

## 2. Given a Chessboard and a Rank, count how many squares are occupied

Implement the `CountInRank(board Chessboard, rank int) int` function.
It should count the occupied squares in the given rank: one square of every file.
Return an integer.
Return a count of zero (`0`) if the given rank is not a valid one (not between `1` and `8`, inclusive).

```go
CountInRank(board, 2)
// => 1
```

## 3. Count how many squares are present in the given chessboard

Implement the `CountAll(board Chessboard) int` function.
It should count how many squares are present in the chessboard and returns an integer.
Since you don't need to check the content of the squares, consider using range omitting both `index` and `value`.

```go
CountAll(board)
// => 64
```

## 4. Count how many squares are occupied in the given chessboard

Implement the `CountOccupied(board Chessboard) int` function.
It should count how many squares are occupied in the chessboard.
Return an integer.

```go
CountOccupied(board)
// => 15
```

## Hints

### General

- An [integer value][integers] can be defined as one or more consecutive digits.
- A [map value][maps] stores key-value data

### 1. Given a Chessboard and a File, count how many squares are occupied

- `board[file]` is the file with that name in the [map][maps]. If there is none, it is an empty `File`, and a loop over it does nothing.
- Check if the value is true.
  If it is increment.
  This is to count pieces.
- You have to [explicitly return an integer][return] from a function.

### 2. Given a Chessboard and a Rank, count how many squares are occupied

- You'll first need to check the rank is within range.
- Loop over the chessboard.
- Add one if the square is occupied.

### 3. Count how many squares are present in the given chessboard

- There are many ways to solve this.
- This should return how many squares are configured in a chess-board.

### 4. Count how many squares are occupied in the given chessboard

- Get the CountInFile for all files in the chessboard.

[return]: https://golang.org/ref/spec#Return_statements
[integers]: https://golang.org/ref/spec#Integer_literals
[maps]: #/maps-and-functions/maps
