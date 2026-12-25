A Go string is a read-only slice of bytes. The language
and the standard library treat strings specially - as
containers of text encoded in [UTF-8](https://en.wikipedia.org/wiki/UTF-8).
In other languages, strings are made of "characters".
In Go, the concept of a character is called a `rune` - it's
an integer that represents a Unicode code point.
[This Go blog post](https://go.dev/blog/strings) is a good
introduction to the topic.

The lesson's files hold the exercise at the end, not the program below; to run it, join its pieces in the [Go Playground](https://go.dev/play/).

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
```

`s` is a `string` assigned a literal value
representing the word "hello" in the Thai
language. Go string literals are UTF-8
encoded text.

```go
const s = "สวัสดี"
```

Since strings are equivalent to `[]byte`, this
will produce the length of the raw bytes stored within.

```go
fmt.Println("Len:", len(s))
```

Indexing into a string produces the raw byte values at
each index. This loop generates the hex values of all
the bytes that constitute the code points in `s`.

```go
for i := 0; i < len(s); i++ {
	fmt.Printf("%x ", s[i])
}
fmt.Println()
```

To count how many _runes_ are in a string, we can use
the `utf8` package. Note that the run-time of
`RuneCountInString` depends on the size of the string,
because it has to decode each UTF-8 rune sequentially.
Some Thai characters are represented by UTF-8 code points
that can span multiple bytes, so the result of this count
may be surprising.

```go
fmt.Println("Rune count:", utf8.RuneCountInString(s))
```

A `range` loop handles strings specially and decodes
each `rune` along with its offset in the string.

```go
for idx, runeValue := range s {
	fmt.Printf("%#U starts at %d\n", runeValue, idx)
}
```

We can achieve the same iteration by using the
`utf8.DecodeRuneInString` function explicitly.

```go
fmt.Println("\nUsing DecodeRuneInString")
for i, w := 0, 0; i < len(s); i += w {
	runeValue, width := utf8.DecodeRuneInString(s[i:])
	fmt.Printf("%#U starts at %d\n", runeValue, i)
	w = width
```

This demonstrates passing a `rune` value to a function.

```go
		examineRune(runeValue)
	}
}

func examineRune(r rune) {
```

Values enclosed in single quotes are _rune literals_. We
can compare a `rune` value to a rune literal directly.

```go
	if r == 't' {
		fmt.Println("found tee")
	} else if r == 'ส' {
		fmt.Println("found so sua")
	}
}
```

The program prints:

```
Len: 18
e0 b8 aa e0 b8 a7 e0 b8 b1 e0 b8 aa e0 b8 94 e0 b8 b5 
Rune count: 6
U+0E2A 'ส' starts at 0
U+0E27 'ว' starts at 3
U+0E31 'ั' starts at 6
U+0E2A 'ส' starts at 9
U+0E14 'ด' starts at 12
U+0E35 'ี' starts at 15

Using DecodeRuneInString
U+0E2A 'ส' starts at 0
found so sua
U+0E27 'ว' starts at 3
U+0E31 'ั' starts at 6
U+0E2A 'ส' starts at 9
found so sua
U+0E14 'ด' starts at 12
U+0E35 'ี' starts at 15
```

## Exercise: Logs, Logs, Logs!

You have been tasked with creating a log library to assist with managing your organization's logs.
This library will allow users to identify which application emitted a given log, to fix corrupted logs, and to determine if a given log line is within a certain character limit.

### 1. Identify which application emitted a log

Logs come from multiple applications that each use their own proprietary log format.
The application emitting a log must be identified before it can be stored in a log aggregation system.

Implement the `Application` function that takes a log line and returns the application that emitted the log line.

To identify which application emitted a given log line, search the log line for a specific character as specified by the following table:

| Application      | Character | Unicode Code Point |
|------------------|-----------|--------------------|
| `recommendation` | ❗        | `U+2757`           |
| `search`         | 🔍        | `U+1F50D`          |
| `weather`        | ☀         | `U+2600`           |

If a log line does not contain one of the characters from the above table, return `default` to the caller.
If a log line contains more than one character in the above table, return the application corresponding to the first character found in the log line starting from left to right.

```go
Application("❗ recommended search product 🔍")
// => recommendation
```

### 2. Fix corrupted logs

Due to a rare but persistent bug in the logging infrastructure, certain characters in logs can become corrupted.
After spending time identifying the corrupted characters and their original value, you decide to update the log library to assist in fixing corrupted logs.

Implement the `Replace` function that takes a log line, a corrupted character, and the original value and returns a modified log line that has all occurrences of the corrupted character replaced with the original value.

```go
log := "please replace '👎' with '👍'"

Replace(log, '👎', '👍')
// => please replace '👍' with '👍'
```

### 3. Determine if a log can be displayed

Systems responsible for displaying logs have a limit on the number of characters that can be displayed per log line.
As such, users are asking for this library to include a helper function to determine whether or not a log line is within a specific character limit.

Implement the `WithinLimit` function that takes a log line and character limit and returns whether or not the log line is within the character limit.

```go
WithinLimit("hello❗", 6)
// => true
```

### Hints

#### 1. Identify which application emitted a log

- The `range` keyword can be used to iterate over a given string's runes.
- Runes can be compared to other runes using an `if` conditional.
- A character within single quotes is a `rune` in Go.

#### 2. Fix corrupted logs

- String concatenation can be used to build the modified log line rune by rune.
- For that concatenation to work, each `rune` may have to be converted to string first.
- You can convert a rune `r` to `string` with `string(r)`.

#### 3. Determine if a log can be displayed

- Runes can be 1, 2, 3, or 4 bytes so the builtin `len` function may not accurately reflect the number of characters in a string.
