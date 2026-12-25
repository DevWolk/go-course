The standard library's `strings` package provides many
useful string-related functions. Here are some examples
to give you a sense of the package.

The lesson's files hold the exercise at the end, not the program below; to run it, join its pieces in the [Go Playground](https://go.dev/play/).

```go
package main

import (
	"fmt"
	s "strings"
)
```

We alias `fmt.Println` to a shorter name as we'll use
it a lot below.

```go
var p = fmt.Println

func main() {
```

Here's a sample of the functions available in
`strings`. Since these are functions from the
package, not methods on the string object itself,
we need to pass the string in question as the first
argument to the function. You can find more
functions in the [`strings`](https://pkg.go.dev/strings)
package docs.

```go
	p("Contains:  ", s.Contains("test", "es"))
	p("Count:     ", s.Count("test", "t"))
	p("HasPrefix: ", s.HasPrefix("test", "te"))
	p("HasSuffix: ", s.HasSuffix("test", "st"))
	p("Index:     ", s.Index("test", "e"))
	p("Join:      ", s.Join([]string{"a", "b"}, "-"))
	p("Repeat:    ", s.Repeat("a", 5))
	p("Replace:   ", s.Replace("foo", "o", "0", -1))
	p("Replace:   ", s.Replace("foo", "o", "0", 1))
	p("Split:     ", s.Split("a-b-c-d-e", "-"))
	p("ToLower:   ", s.ToLower("TEST"))
	p("ToUpper:   ", s.ToUpper("test"))
}
```

The program prints:

```
Contains:   true
Count:      2
HasPrefix:  true
HasSuffix:  true
Index:      1
Join:       a-b
Repeat:     aaaaa
Replace:    f00
Replace:    f0o
Split:      [a b c d e]
ToLower:    test
ToUpper:    TEST
```

## Exercise: Welcome To Tech Palace!

There is an appliance store called "Tech Palace" nearby.
The owner of the store recently installed a big display to use for marketing messages and to show a special greeting when customers scan their loyalty cards at the entrance.
The display consists of lots of small LED lights and can show multiple lines of text.

The store owner needs your help with the code that is used to generate the text for the new display.

### 1. Create the welcome message

For most customers who scan their loyalty cards, the store owner wants to see `"Welcome to the Tech Palace,"` followed by the name of the customer in capital letters on the display.

Implement the function `WelcomeMessage` that accepts the name of the customer as a `string` argument and returns the desired message as a `string`.

```go
WelcomeMessage("Judy")
// => Welcome to the Tech Palace, JUDY
```

### 2. Add a fancy border

For loyal customers that buy a lot at the store, the owner wants the welcome display to be more fancy by adding a line of stars before and after the welcome message.
They are not sure yet how many stars should be in the lines so they want that to be configurable.

Write a function `AddBorder` that accepts a welcome message (a `string`) and the number of stars per line (type `int`) as arguments.
It should return a `string` that consists of 3 lines, a line with the desired number of stars, then the welcome message as it was passed in, then another line of stars.

```go
AddBorder("Welcome!", 10)
```

Should return the following:

```text
**********
Welcome!
**********
```

### 3. Clean up old marketing messages

Before installing this new display, the store had a similar display that could only show non-configurable, static lines.
The owner would like to reuse some of the old marketing messages on the new display.
However, the data already includes a star border and some unfortunate whitespaces.
Your task is to clean up the messages so they can be re-used.

Implement a function `CleanupMessage` that accepts the old marketing message as a string.
The function should first remove all stars from the text and afterwards remove the leading and trailing whitespaces from the remaining text.
The function should then return the cleaned up message.

```go
message := `
**************************
*    BUY NOW, SAVE 10%   *
**************************
`

CleanupMessage(message)
// => BUY NOW, SAVE 10%
```

### Hints

#### General

- The [strings package][strings-package] contains many useful `string` functions.
- The `strings` package needs to be imported before it can be used.
- To call functions within the `strings` package, prefix them with `strings.`.

#### 1. Create the welcome message

- Strings can be concatenated using the `+` operator.
- There is a function to [convert a `string` to upper case][to-upper].

#### 2. Add a fancy border

- There is a function to [create a `string` with a specific character repeated a number of times][repeat].
- A newline is a special [escape character][escape-characters].

#### 3. Clean up old marketing messages

- There is a function to [replace strings within a `string`][replace-all].
- There is a function to [trim leading and trailing spaces from a `string`][trim-space].

[strings-package]: https://pkg.go.dev/strings
[to-upper]: https://pkg.go.dev/strings#ToUpper
[repeat]: https://pkg.go.dev/strings#Repeat
[replace-all]: https://pkg.go.dev/strings#ReplaceAll
[trim-space]: https://pkg.go.dev/strings#TrimSpace
[escape-characters]: https://yourbasic.org/golang/multiline-string/#all-escape-characters
