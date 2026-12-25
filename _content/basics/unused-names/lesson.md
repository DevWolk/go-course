The compiler refuses a program that declares a variable inside a function and never uses it, or imports a package and never uses it.

Run the code. It reports both:

```
./main.go:5:2: "os" imported and not used
./main.go:14:2: declared and not used: count
```

To fix the errors, delete the import of `"os"` and the line that declares `count`.

Using a variable means reading it. A variable that only gets new values, such as `n` in `n := 1` and `n = 2`, is still unused. Function parameters, constants and variables outside functions may stay unused.

Sometimes a value has to go somewhere although you do not need it, such as one of two results. Assign it to `_`, the *blank identifier*. It accepts any value and cannot be read:

```go
_, b := swap("hello", "world")
```

While you try something out, `_ = count` counts as a use and silences the error. Remove such a line when you are done.

`_` also has a use in imports: [Package initialization](#/packages/initialization) shows it.
