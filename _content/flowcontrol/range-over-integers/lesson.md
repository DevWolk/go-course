Most loops count from zero up by one. For those, `range` over an integer is shorter:

```go
for i := range 5 {
	fmt.Println(i) // 0, 1, 2, 3, 4
}
```

`for i := range n` runs the body `n` times, with `i` going from `0` to `n-1`. It does what this three-part loop does:

```go
for i := 0; i < n; i++ {
	fmt.Println(i)
}
```

When the body does not need the count, leave the variable out:

```go
for range 3 {
	fmt.Println("hello")
}
```

`n` is evaluated once, before the first iteration. When it is zero or negative, the body does not run. `i` has the type of `n`; for an untyped constant such as `5`, it is an `int`.

Range over an integer came with Go 1.22. Code written before that counts with the three-part loop, so you will see it often. The three-part loop is still the right tool when a loop counts down, takes larger steps or stops on another condition.

Later lessons use `range` over slices, maps, channels and functions as well.
