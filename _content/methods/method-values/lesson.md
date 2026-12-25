A method can be used as a [function value](#/maps-and-functions/function-values), for example to pass it to another function.

`c.Add`, without parentheses, is a *method value*: a function that remembers its receiver `c`. Its parameters are those of the method.

```go
c := &Counter{}
add := c.Add // a func(int)
add(5)       // the same as c.Add(5)
```

The receiver is fixed when the method value is made, not when the function is called. With a pointer receiver the function keeps the pointer, so it sees later changes to the struct. With a value receiver it keeps a copy of the value at that moment:

```go
v := Vertex{3, 4}
abs := v.Abs // copies v
v.X = 0
abs() // 5, for the Vertex{3, 4}
```

`Vertex.Abs`, with the type in place of a variable, is a *method expression*: a function that takes the receiver as its first parameter. For a method with a pointer receiver, write the pointer type in parentheses.

```go
Vertex.Abs     // a func(Vertex) float64
(*Counter).Add // a func(*Counter, int)
```

Method values are the common form: `each(numbers, c.Add)` passes the method without a function literal around it. A method expression is for code that chooses the method first and the receiver later.
