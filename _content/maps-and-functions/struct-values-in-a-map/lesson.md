A field of a struct in a map cannot be assigned to:

```go
m := map[string]Vertex{"a": {1, 2}}
m["a"].X = 5 // cannot assign to struct field m["a"].X in map
```

`m["a"]` gives a copy of the value in the map, not a variable you can change in place. For the same reason `&m["a"]` does not compile. There are two ways around it.

Copy the struct, change the copy and store it again:

```go
v := m["a"]
v.X = 5
m["a"] = v
```

Or keep pointers in the map. The map then holds the address of a struct, and the struct itself can be changed:

```go
p := map[string]*Vertex{"a": {1, 2}}
p["a"].X = 5
```

With pointers a missing key becomes a problem: `p["b"]` is `nil`, and `p["b"].X = 5` stops the program with a panic. Test for the key first. All code that gets the pointer changes the same struct, so prefer plain values for small structs that change rarely.

Assigning to a whole entry is always possible: `m["a"] = Vertex{5, 2}`, and `counts["a"]++` for a `map[string]int`. The elements of a slice are variables, so `s[0].X = 5` compiles for a `[]Vertex`.
