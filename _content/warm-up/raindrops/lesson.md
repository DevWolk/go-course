The exercises in this chapter come from the Exercism Go track, with its tests. Where those tests miss something the text asks for, a `course_test.go` adds it.

Raindrops is a slightly more complex version of the FizzBuzz challenge, a classic interview question.

Most exercises in this chapter have two test files. `cases_test.go` holds the test data: Exercism generates it from a set of test cases shared by all its language tracks. The other file, here `raindrops_test.go`, loops over that data and calls your code. Both are read-only; you edit `raindrops.go`.

Your task is to convert a number into its corresponding raindrop sounds.

If a given number:

- is divisible by 3, add "Pling" to the result.
- is divisible by 5, add "Plang" to the result.
- is divisible by 7, add "Plong" to the result.
- **is not** divisible by 3, 5, or 7, the result should be the number as a string.

## Examples

- 28 is divisible by 7, but not 3 or 5, so the result would be `"Plong"`.
- 30 is divisible by 3 and 5, but not 7, so the result would be `"PlingPlang"`.
- 34 is not divisible by 3, 5, or 7, so the result would be `"34"`.

> **Note**
>
> A common way to test if one number is evenly divisible by another is to compare the [remainder][remainder] or [modulus][modulo] to zero.
> Most languages provide operators or functions for one (or both) of these.
>
> [remainder]: https://exercism.org/docs/programming/operators/remainder
> [modulo]: https://en.wikipedia.org/wiki/Modulo_operation
