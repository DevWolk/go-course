When declaring a variable without specifying an explicit type (either by using the `:=` syntax or `var =` expression syntax), the variable's type is inferred from the value on the right hand side.

When the right hand side of the declaration is typed, the new variable is of that same type:

```
var i int
j := i // j is an int
```

But when the right hand side is an untyped constant, the new variable gets the constant's default type: `int` for an integer constant, `float64` for a floating-point one, `complex128` for a complex one and `rune` for a character:

```
i := 42           // int
f := 3.142        // float64
g := 0.867 + 0.5i // complex128
r := 'a'          // rune (int32)
```

Try changing the initial value of `v` in the example code and observe how its type is affected.
