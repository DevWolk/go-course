Given a string of digits, output all the contiguous substrings of length `n` in that string in the order that they appear.

For example, the string "49142" has the following 3-digit series:

- "491"
- "914"
- "142"

And the following 4-digit series:

- "4914"
- "9142"

A 5-digit string has no 6-digit series.

Note that these series are only required to occupy _adjacent positions_ in the input;
the digits need not be _numerically consecutive_.

## Implementation

Implement two functions:

- `All(n int, s string) []string` returns all substrings of `s` with length `n`. There are none when `n` is less than 1 or greater than the length of `s`.
- `UnsafeFirst(n int, s string) string` returns the first substring of `s` with length `n`. The tests call it only when there is one.

At this point you could consider this exercise complete and move on.

But wait, maybe you ask a reasonable question: Why is the function called **Unsafe** First? If you are interested, read on for a bonus exercise.

## Bonus exercise

`UnsafeFirst` has no way to say that `s` is shorter than `n`: it only returns a string. Add a second result: define `First(n int, s string) (first string, ok bool)`, where `ok` is false when `All` would return no substrings.

`first_test.go` tests `First`, but only when the `first` build tag is set ([Build constraints](#/building/build-constraints)), so Check does not run it. Run it in the directory that the course shows below the output as "Your files". With the Docker setup, open a shell that has Go with `make bash` first:

```sh
cd .cache/workspace/lessons/easy/series
go test -tags first
```

The `ok bool` second result is a common and idiomatic pattern in Go. You have seen it in [map lookups](#/maps-and-functions/mutating-maps) and [type assertions](#/interfaces/type-assertions).
