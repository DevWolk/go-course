A *block* is the code between `{` and `}`. A variable declared in a block exists from its declaration to the end of that block. This is its *scope*, and it includes the blocks inside.

An inner block can declare a variable with a name that the outer block uses already. The new variable *shadows* the outer one: until the inner block ends, the name means the new variable, and the outer one keeps its value.

`total := ...` in an inner block declares a new variable, `total = ...` assigns to the outer one. One character makes the difference:

```go
total := 100
if member {
	total := total - 20 // a new variable, gone after the }
	fmt.Println(total)  // 80
}
fmt.Println(total) // 100
```

With `total = total - 20` the outer variable changes, and the last line prints 80.

Two names on the left make this easy to miss. In one block, `:=` needs at least one new name and assigns to the others:

```go
a, b := 1, 2
b, c := 5, 6 // c is new, b is the same variable as before
```

In an inner block all names on the left are new, also those that exist outside. To assign to an outer variable there, declare the new one with `var` and use `=`.

Neither the compiler nor `go vet` reports shadowing. If the inner variable is never read, the compiler does complain, with `declared and not used` ([Unused variables and imports](#/basics/unused-names)).

Names that Go predeclares can be shadowed too. After `len := 3`, the function `len` cannot be called in that block.

In the example, `price` has this bug. Fix it so that a member pays 80.
