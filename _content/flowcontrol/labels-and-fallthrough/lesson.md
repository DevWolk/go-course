A `break` leaves the innermost `for`, `switch` or `select` around it. In a `switch` inside a loop it leaves the `switch` only, and the loop goes on. `continue` belongs to loops, so inside a `switch` it does act on the loop.

To leave the loop, put a *label* in front of it and name the label:

```go
loop:
	for i := range 5 {
		switch i {
		case 2:
			break loop
		default:
			fmt.Println(i)
		}
	}
```

`continue` takes a label too. It goes on with the next iteration of that loop, from any loop inside it.

A label that no statement uses is a compile error. If the loop is the last thing a function does, `return` does the same without a label.

[Select](#/concurrency/select), a later statement for goroutines, has the same rule: `break` leaves the `select`, not the loop around it.

## fallthrough

A case ends where the next one begins. `fallthrough` as its last statement goes on with the body of the next case, without testing the condition of that case:

```go
switch n {
case 1:
	fmt.Println("one")
	fallthrough
case 2:
	fmt.Println("one or two")
}
```

It is rarely needed. To run the same code for several values, list them in one case: `case 1, 2:`.
