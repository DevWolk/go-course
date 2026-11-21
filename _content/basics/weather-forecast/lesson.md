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

Goblinocus is a country that takes its weather forecast very seriously.
Since you are a renowned, responsible and proficient developer, they asked you to write a program that can forecast the current weather condition of various cities in Goblinocus.
You were busy at the time and asked one of your friends to do the job instead.
After a while, the president of Goblinocus contacted you and said they do not understand your friend's code.
When you check the code, you discover that your friend did not act as a responsible programmer and there are no comments in the code.
You feel obligated to clarify the program so goblins can understand them as well.

## 1. Document package weather

Since goblins are not as smart as you are, they forgot what the package should do for them.
Please write a comment for `package weather` that describes its contents.
The package comment should introduce the package and provide information relevant to the package as a whole.

## 2. Document the CurrentCondition and CurrentLocation variables

The president of Goblinocus is a bit paranoid and fears uncommented variables are used to destroy their country.
Please clarify the usage of the package variables `CurrentCondition` and `CurrentLocation` and put the president's mind at ease.
This should tell any user of the package what information the variables store, and what they can do with it.

## 3. Document the Forecast() function

Goblinocus forecast operators want to know what the `Forecast()` function does (but do not tell them how it works, since unfortunately, they will get more confused).
Please write a comment for this function that describes what the function does, but not how it does it.

## Hints

### General

- A [documentation comment][comment] should be written directly before the entity that it is describing, start with the name of what it is describing, take the form of a sentence, and end with a period.

### 1. Document package weather

- The [package comment][comment] should be written directly before the package, start with `Package x`, and end with a period.

### 2. Document the CurrentCondition and CurrentLocation variables

- The [variable comment][variable comment] should be written right before the variable that it is describing, start with its name, and end with a period.

### 3. Document the Forecast() function

- The [function comment][comment] should come directly before the function, start with the name of the function and end with a period.

[comment]: https://golang.org/doc/effective_go.html#commentary
[variable comment]: https://dave.cheney.net/practical-go/presentations/qcon-china.html#_comments
