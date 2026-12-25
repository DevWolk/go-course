`fmt.Println` prints its arguments with a space between them and ends the line.

`fmt.Printf` prints a format string. Each *verb* in it, a `%` and a letter, stands for the next argument and says how to print it:

| Verb | Prints |
| --- | --- |
| `%v` | any value, as `Println` prints it |
| `%+v` | the same, with the field names of a [struct](#/pointers-and-structs/structs) |
| `%T` | the type of the value |
| `%d` | an integer |
| `%g` | a floating-point number with as many digits as it needs |
| `%.2f` | a floating-point number with two digits after the decimal point, rounded |
| `%s` | a string |
| `%q` | a string in double quotes, with special characters such as a newline written as `\n` |
| `%t` | `true` or `false` |
| `%%` | a percent sign |

`Printf` does not end the line. Write `\n`, a newline, at the end of the format string.

`fmt.Sprintf` takes the same arguments as `Printf`, but returns the text as a string instead of printing it.

The compiler does not compare the verbs with the arguments; [`go vet`](#/building/go-vet) does. When they do not match, `Printf` writes the mistake into the output:

```go
fmt.Printf("%d\n", "three") // %!d(string=three)
fmt.Printf("%d %d\n", 1)    // 1 %!d(MISSING)
```

`%v` is right when any readable form will do. Use the other verbs when the form matters. [String formatting and number parsing](#/everyday/formatting-and-parsing) shows more verbs, and how to set the width of a column.
