Given a string of digits, output all the contiguous substrings of length `n` in that string in the order that they appear.

For example, the string "49142" has the following 3-digit series:

- "491"
- "914"
- "142"

And the following 4-digit series:

- "4914"
- "9142"

And if you ask for a 6-digit series from a 5-digit string, you deserve whatever you get.

Note that these series are only required to occupy _adjacent positions_ in the input;
the digits need not be _numerically consecutive_.

## Implementation

Define two functions: (Two? Yes, sometimes we ask more out of Go.)

All returns a list of all substrings of s with length n.

`All(n int, s string) []string`

UnsafeFirst returns the first substring of s with length n.

`UnsafeFirst(n int, s string) string`

At this point you could consider this exercise complete and move on.

But wait, maybe you ask a reasonable question: Why is the function called **Unsafe** First? If you are interested, read on for a bonus exercise.

## Bonus exercise

`UnsafeFirst` has no way to say that `s` is shorter than `n`: it only returns a string. Add a second result: define `First(n int, s string) (first string, ok bool)`, where `ok` is false when there is no such substring.

`first_test.go` tests `First`, but only when the `first` build tag is set ([Build constraints](#/building/build-constraints)), so Check does not run it. Run `go test -tags first` in the lesson's directory.

The `ok bool` second result is a common and idiomatic pattern in Go. You have seen it in [map lookups](#/maps-and-functions/mutating-maps) and [type assertions](#/interfaces/type-assertions).
