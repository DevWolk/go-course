Go has two kinds of comments: `//` runs to the end of the line, and `/* ... */` can span several lines. A *doc comment* is the comment directly before a package clause or an exported name. It is a full sentence that starts with that name and ends with a period; `go doc` and pkg.go.dev build a package's documentation from these comments.

```go
// TemperatureCelsius represents a certain temperature in degrees Celsius.
var TemperatureCelsius float64

// CelsiusFreezingTemp returns the temperature at which water freezes, in degrees Celsius.
func CelsiusFreezingTemp() int {
	return 0
}
```

A package comment goes directly before the package clause and starts with `Package` and the package name. The course runs this exercise as `package main`, but the tests treat it as the library package `weather`, so start its comment with `Package weather`. [Naming and documenting packages](#/packages/naming) returns to doc comments.
