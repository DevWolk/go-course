The operators `+`, `-`, `*` and `/` work on two numbers of the same type, and the result has that type.

So dividing two integers gives an integer: `/` drops the fraction, and `%` gives the remainder.

```go
7 / 2  // 3
7 % 2  // 1
-7 / 2 // -3
-7 % 2 // -1
```

The remainder has the sign of the left operand. To test for an odd number write `n%2 != 0`; `n%2 == 1` is false for `-7`.

For the exact quotient, convert before you divide. With `n := 7`, `float64(n) / 2` is `3.5`, but `float64(n / 2)` is `3`: the fraction is gone before the conversion. Converting a floating-point variable to an integer type drops the fraction too: with `f := 23.9`, `int(f)` is `23`.

Dividing an integer by zero stops the program with `panic: runtime error: integer divide by zero`.

`x += 5` is short for `x = x + 5`, and the other operators have the same short form. `x++` adds one to `x` and `x--` subtracts one. Both are statements, not values, so `y := x++` does not compile.

## Overflow

An integer type holds a fixed range of values, such as -128 to 127 for `int8`. A result outside the range wraps around to the other end, without an error:

```go
var i int8 = 127
i++ // -128
```

The same happens to an `int`, at about 9.2 × 10¹⁸ when it has 64 bits, and to an unsigned integer that goes below zero. Converting to a smaller type keeps only the low bits: with `n := 300`, `uint8(n)` is `44`.

The compiler checks constants only. `var i int8 = 128` does not compile: `cannot use 128 (untyped int constant) as int8 value in variable declaration (overflows)`.

## min and max

The built-in functions `min` and `max` (Go 1.21) return the smallest and the largest of their arguments. Together they keep a value inside a range: `max(0, min(n, 100))`.
