An integer is stored as a row of bits. The *bitwise operators* work on the single bits. `0b1100` is the number 12 written in base 2. The verb `%b` prints an integer in base 2, and `%04b` fills it up to four digits with zeros in front.

With `a := 0b1100` and `b := 0b1010`:

| Expression | Result | Meaning |
| --- | --- | --- |
| `a & b` | `1000` | 1 where both bits are 1 |
| `a \| b` | `1110` | 1 where at least one bit is 1 |
| `a ^ b` | `0110` | 1 where the bits differ |
| `a &^ b` | `0100` | 1 where `a` has a 1 and `b` a 0 |
| `a << 1` | `11000` | the bits move left, and a 0 comes in on the right |
| `a >> 2` | `11` | the bits move right, and the last two drop out |

`x << n` multiplies by 2 `n` times, and `x >> n` divides by 2 `n` times and rounds down, so `-7 >> 1` is `-4`, while `-7 / 2` is `-3`. So `1 << n` is the number in which only bit `n` is 1, counted from 0 on the right. With one operand, `^a` flips every bit of `a`.

## Flags

One integer can hold several yes-or-no values, one per bit. Such bits are called *flags*:

```go
const (
	Read    = 1 << 0 // 0b001
	Write   = 1 << 1 // 0b010
	Execute = 1 << 2 // 0b100
)
```

`Read | Write` is `0b011`, both permissions in one number. A second number, the *mask*, says which bits an operation is about: `p & Write` keeps the write bit of `p` and makes all others 0.

A mask also takes numbers apart: `x & 0b111` is the number in the lowest three bits of `x`. To get at higher bits, move them down with `>>` first.

`&` binds tighter than `==` in Go, so `p&Write == 0` means `(p & Write) == 0`.

## Your task

Write five functions. Each needs one line.

1. `Set` returns `p` with the bits of `flags` set. Bits that are set already stay set.
2. `Clear` returns `p` with the bits of `flags` cleared. Bits that are cleared already stay cleared.
3. `Toggle` returns `p` with the bits of `flags` flipped.
4. `Has` reports whether *all* bits of `flags` are set in `p`.
5. `Split` returns the upper four and the lower four bits of `b`, each as a number from 0 to 15: `Split(0b1010_0011)` returns `0b1010` and `0b0011`. An underscore in a number only makes it easier to read.
