`break` ends the loop. `continue` skips the rest of the body and goes on with the next iteration. In a three-part loop, `continue` still runs the post statement.

```go
for i := 1; ; i++ {
	if i%2 == 0 {
		continue // next i
	}
	if i > 7 {
		break // out of the loop
	}
	fmt.Println(i) // 1 3 5 7
}
```

Both act on the innermost loop they are in. [Break, labels and fallthrough](#/flowcontrol/labels-and-fallthrough) shows how to leave an outer loop.

`continue` helps to deal with the cases you want to skip first, so that the main part of the body needs no `else` and less indentation.

## Conditions are bool

The condition of an `if` or a `for` must be a `bool`. Go converts no other type, so a number or a string is not a condition:

```go
n := 3
if n { // non-boolean condition in if statement
}
```

Write the comparison you mean: `if n != 0`, `if s != ""`.
