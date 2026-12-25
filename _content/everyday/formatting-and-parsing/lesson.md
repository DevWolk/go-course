## String Formatting

The lesson's files hold the exercise at the end, not the programs before it; to run one of those, join its pieces in the [Go Playground](https://go.dev/play/).

Go offers excellent support for string formatting in
the `printf` tradition. Here are some examples of
common string formatting tasks.

```go
package main

import (
	"fmt"
	"os"
)

type point struct {
	x, y int
}

func main() {
```

Go offers several printing "verbs" designed to
format general Go values. For example, this prints
an instance of our `point` struct.

```go
p := point{1, 2}
fmt.Printf("struct1: %v\n", p)
```

If the value is a struct, the `%+v` variant will
include the struct's field names.

```go
fmt.Printf("struct2: %+v\n", p)
```

The `%#v` variant prints a Go syntax representation
of the value, i.e. the source code snippet that
would produce that value.

```go
fmt.Printf("struct3: %#v\n", p)
```

To print the type of a value, use `%T`.

```go
fmt.Printf("type: %T\n", p)
```

Formatting booleans is straight-forward.

```go
fmt.Printf("bool: %t\n", true)
```

There are many options for formatting integers.
Use `%d` for standard, base-10 formatting.

```go
fmt.Printf("int: %d\n", 123)
```

This prints a binary representation.

```go
fmt.Printf("bin: %b\n", 14)
```

This prints the character corresponding to the
given integer.

```go
fmt.Printf("char: %c\n", 33)
```

`%x` provides hex encoding.

```go
fmt.Printf("hex: %x\n", 456)
```

There are also several formatting options for
floats. For basic decimal formatting use `%f`.

```go
fmt.Printf("float1: %f\n", 78.9)
```

`%e` and `%E` format the float in (slightly
different versions of) scientific notation.

```go
fmt.Printf("float2: %e\n", 123400000.0)
fmt.Printf("float3: %E\n", 123400000.0)
```

For basic string printing use `%s`.

```go
fmt.Printf("str1: %s\n", "\"string\"")
```

To double-quote strings as in Go source, use `%q`.

```go
fmt.Printf("str2: %q\n", "\"string\"")
```

As with integers seen earlier, `%x` renders
the string in base-16, with two output characters
per byte of input.

```go
fmt.Printf("str3: %x\n", "hex this")
```

To print a representation of a pointer, use `%p`.

```go
fmt.Printf("pointer: %p\n", &p)
```

When formatting numbers you will often want to
control the width and precision of the resulting
figure. To specify the width of an integer, use a
number after the `%` in the verb. By default the
result will be right-justified and padded with
spaces.

```go
fmt.Printf("width1: |%6d|%6d|\n", 12, 345)
```

A `0` before the width pads with zeros instead of
spaces: `fmt.Printf("%06d", 12)` prints `000012`.

You can also specify the width of printed floats,
though usually you'll also want to restrict the
decimal precision at the same time with the
width.precision syntax.

```go
fmt.Printf("width2: |%6.2f|%6.2f|\n", 1.2, 3.45)
```

To left-justify, use the `-` flag.

```go
fmt.Printf("width3: |%-6.2f|%-6.2f|\n", 1.2, 3.45)
```

You may also want to control width when formatting
strings, especially to ensure that they align in
table-like output. For basic right-justified width.

```go
fmt.Printf("width4: |%6s|%6s|\n", "foo", "b")
```

To left-justify use the `-` flag as with numbers.

```go
fmt.Printf("width5: |%-6s|%-6s|\n", "foo", "b")
```

So far we've seen `Printf`, which prints the
formatted string to `os.Stdout`. `Sprintf` formats
and returns a string without printing it anywhere.

```go
s := fmt.Sprintf("sprintf: a %s", "string")
fmt.Println(s)
```

You can format+print to `io.Writers` other than
`os.Stdout` using `Fprintf`.

```go
	fmt.Fprintf(os.Stderr, "io: an %s\n", "error")
}
```

The program prints:

```
struct1: {1 2}
struct2: {x:1 y:2}
struct3: main.point{x:1, y:2}
type: main.point
bool: true
int: 123
bin: 1110
char: !
hex: 1c8
float1: 78.900000
float2: 1.234000e+08
float3: 1.234000E+08
str1: "string"
str2: "\"string\""
str3: 6865782074686973
pointer: 0xc0000ba000
width1: |    12|   345|
width2: |  1.20|  3.45|
width3: |1.20  |3.45  |
width4: |   foo|     b|
width5: |foo   |b     |
sprintf: a string
io: an error
```

## Number Parsing

Parsing numbers from strings is a basic but common task
in many programs; here's how to do it in Go.

```go
package main
```

The built-in package `strconv` provides the number
parsing.

```go
import (
	"fmt"
	"strconv"
)

func main() {
```

With `ParseFloat`, this `64` tells how many bits of
precision to parse.

```go
f, _ := strconv.ParseFloat("1.234", 64)
fmt.Println(f)
```

For `ParseInt`, the `0` means infer the base from
the string. `64` requires that the result fit in 64
bits.

```go
i, _ := strconv.ParseInt("123", 0, 64)
fmt.Println(i)
```

`ParseInt` will recognize hex-formatted numbers.

```go
d, _ := strconv.ParseInt("0x1c8", 0, 64)
fmt.Println(d)
```

A `ParseUint` is also available.

```go
u, _ := strconv.ParseUint("789", 0, 64)
fmt.Println(u)
```

`Atoi` is a convenience function for basic base-10
`int` parsing.

```go
k, _ := strconv.Atoi("135")
fmt.Println(k)
```

Parse functions return an error on bad input.

```go
	_, e := strconv.Atoi("wat")
	fmt.Println(e)
}
```

The program prints:

```
1.234
123
456
789
135
strconv.Atoi: parsing "wat": invalid syntax
```

URLs have a parser of their own: [URL Parsing](#/http/url-parsing).

## Exercise: Party Robot

Once there was an eccentric programmer living in a strange house with barred windows.
One day he accepted a job from an online job board to build a party robot.
The robot is supposed to greet people and help them to their seats.
The first edition was very technical and showed the programmer's lack of human interaction.
Some of which also made it into the next edition.

### 1. Welcome a new guest to the party

Implement the `Welcome` function to return a welcome message using the given name:

```go
Welcome("Christiane")
// => Welcome to my party, Christiane!
```

### 2. Welcome a new guest to the party whose birthday is today

Implement the `HappyBirthday` function to return a birthday message using the given name and age of the person.
Unfortunately the programmer is a bit of a show-off, so the robot has to demonstrate its knowledge of every guest's birthday.

```go
HappyBirthday("Frank", 58)
// => Happy birthday Frank! You are now 58 years old!
```

### 3. Give directions

Implement the `AssignTable` function to give directions.
It should accept 5 parameters.

- The name of the new guest to greet (`string`)
- The table number (`int`)
- The name of the seatmate (`string`)
- The direction where to find the table (`string`)
- The distance to the table (`float64`)

The exact result format can be seen in the example below.

The robot provides the table number in a 3 digits format.
If the number is less than 3 digits it gets extra leading zeroes to become 3 digits (e.g. 3 becomes 003).
The robot also mentions the distance of the table.
Fortunately only with a precision that's limited to 1 digit.

```go
AssignTable("Christiane", 27, "Frank", "on the left", 23.7834298)
// =>
// Welcome to my party, Christiane!
// You have been assigned to table 027. Your table is on the left, exactly 23.8 meters from here.
// You will be sitting next to Frank.
```

### Hints

#### General

- The `fmt` package of the standard library has some [formatting functionality for strings][fmt-package].
- There is a way to [concatenate strings][string-concatenation].

#### 1. Welcome a new guest to the party

- `fmt.Sprintf` lets you use a [template to create a string][sprintf].

#### 2. Welcome a new guest to the party whose birthday is today

- `fmt.Sprintf` can interpolate [more than one value into your string][sprintf-multiple-values]!

#### 3. Give directions

- You can use [newline characters in your string][string-newline].
- Padding with zeroes could be achieved with one of the [formatting verbs][formatting-verbs].
- The shorthand assignment operator `+=` can help you build up your result via string concatenation.

[fmt-package]: https://golang.org/pkg/fmt/
[string-concatenation]: https://golang.org/ref/spec#String_concatenation
[sprintf]: https://pkg.go.dev/fmt#Sprintf
[sprintf-multiple-values]: https://www.geeksforgeeks.org/fmt-sprintf-function-in-golang-with-examples/
[string-newline]: https://yourbasic.org/golang/multiline-string/#interpreted-string-literals
[formatting-verbs]: https://yourbasic.org/golang/fmt-printf-reference-cheat-sheet/#cheat-sheet
