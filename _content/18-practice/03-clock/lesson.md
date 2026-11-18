Design a small value type: pick a representation, keep it normalized, give it a `String` method, and make two clocks for the same time compare equal with `==`.

## Instructions

Implement a clock that handles times without dates.

You should be able to add and subtract minutes to it.

Two clocks that represent the same time should be equal to each other.

## Implementation Notes

To satisfy the requirement in the instructions about clocks being equal, values of your Clock type need to work with the `==` operator.
This means that if your New function returns a pointer rather than a value, your clocks will probably not work with `==`.

While the [time.Time](https://pkg.go.dev/time#Time) type in the standard library doesn't necessarily need to be used as a basis for your Clock type, it might help to look at how constructors there (Date and Now) return values rather than pointers.
Note also how most time.Time methods have value receivers rather than pointer receivers.

For some useful guidelines on when to use a value receiver or a pointer receiver see [Go Wiki: Receiver Type](https://go.dev/wiki/CodeReviewComments#receiver-type)

## In this course

The starting code declares `type Clock struct{}` so that it compiles. Replace it with the representation you choose; the tests only use `New`, `Add`, `Subtract`, `String` and `==`.

When `TestCompareClocks` fails it may log "(Hint: see comments in clock_test.go.)". The test file has no such comments. The hint appears when `reflect.DeepEqual` finds the two clocks identical but `==` gives the wrong answer: either `New` does not store the time yet, or it returns a pointer.

In Go, `%` keeps the sign of the dividend: `-90 % 1440` is `-90`. Plan for negative hours and minutes.

Adapted from the [Exercism Go track](https://github.com/exercism/go/tree/dafded5b8d89b1d289053efb9a7b2783a22a07b0/exercises/practice/clock), MIT licence.
