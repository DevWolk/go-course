This exercise uses [Pointers](#/pointers-and-structs/pointers) and [Pointers to structs](#/pointers-and-structs/pointers-to-structs), with a map. `fmt.Sprintf("%s (%d)", name, votes)` returns a formatted string: `%s` prints a string and `%d` an integer. [String formatting and number parsing](#/everyday/formatting-and-parsing) explains the verbs.

`new` makes a pointer to a new variable that has no name. `new(int)` points to an `int` that holds 0, and since Go 1.26 `new` also takes a value: `new(10)` points to an `int` that holds 10. Code written before Go 1.26 declares a variable and takes its address:

```go
v := 10
p := &v // the same as p := new(10)
```
