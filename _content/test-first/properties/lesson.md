Converting 1984 to `MCMLXXXIV` looks like a job that needs a plan. Test first, it does not: start with the easiest case and let each new example push the code one step further.

## How the converters grew

`TestConvertToRoman` began with one case, 1 → `"I"`, and `return "I"` passed it. The case 2 → `"II"` got an `if`, and 3 → `"III"` showed the pattern: a loop that writes `I` n times into a `strings.Builder`. The case 4 → `"IV"` broke the loop, and the dumbest fix was a special case at the top: `if n == 4 { return "IV" }`. Then 5 → `"V"`, 9 → `"IX"`, 10 → `"X"` each added a similar special case, until the refactor saw what they had in common: subtract the largest value that fits, write its symbol, repeat. The special cases became rows of the table `allRomanNumerals`, ordered from the largest value down, with `CM`, `IV` and the other subtractive pairs as rows of their own. After that, every new case in the test passed without a code change; only rows were added.

`ConvertToArabic` is the same table read the other way: while the string starts with a symbol, add its value and cut the symbol off. Its test reused the same cases, starting with the first one only and adding the next when the code passed.

## From examples to properties

The tests so far are *examples*: an input and the output someone worked out by hand. They check exactly the cases someone thought of. A *property* is a rule that holds for every input, and a property-based test checks it on many generated inputs. For Roman numerals:

- **Round trip:** `ConvertToArabic(ConvertToRoman(n))` is `n` again.
- **No symbol four times in a row:** 4 is `IV`, not `IIII`.

The round trip alone is not enough. If both functions make the same mistake, say both write and read 4 as `IIII`, every number still comes back unchanged. The second property catches that.

The standard library's `testing/quick` runs such checks. `quick.Check` takes a function that returns `bool`, calls it with random arguments of its parameter types, 100 times by default, and returns an error for the first input that returns `false`:

```go
roundTrip := func(n uint16) bool {
	return toArabic(toRoman(n)) == n
}
if err := quick.Check(roundTrip, config); err != nil {
	t.Errorf("toArabic(toRoman(n)) != n: %v", err)
}
```

The error names the input, formatted with `%#v`, so a number appears in hexadecimal: `#1: failed on input 0x51c` is 1308. Each `Check` call seeds its random source from the clock, so every run tries different numbers. To run one sequence again, set `Config.Rand`.

## Choose the inputs

A `uint16` goes up to 65535, but with at most three equal symbols in a row the largest Roman numeral is 3999, `MMMCMXCIX`. Fed raw random `uint16` values, the second property fails for the correct converters, on numbers like 5000 that need `MMMMM`. That is the domain speaking, not a bug: the converters are only meant for 1 to 3999.

Returning `true` for inputs above 3999 makes that failure go away, but then about 94 of every 100 inputs check nothing. Generate only valid inputs instead, with `Config.Values`, and raise the count while you are there:

```go
config := &quick.Config{
	MaxCount: 1000,
	Values: func(args []reflect.Value, r *rand.Rand) {
		args[0] = reflect.ValueOf(uint16(r.Intn(3999) + 1))
	},
}
```

`Values` fills in the arguments of the checked function as `reflect.Value`s; `args[0]` is its first parameter, and `reflect.ValueOf` wraps a Go value in one ([Reflection](#/test-first/reflection) covers the package). `rand` is `math/rand` here, since that is the type `testing/quick` uses.

## Your task

Write `testRomanProperties` in `main.go` with `quick.Check`: one check for the round trip, one for "no symbol four times in a row". `strings.Contains(roman, "IIII")` finds a run of `I`; check `X`, `C` and `M` the same way. Report each error from `quick.Check` with `t.Errorf`.

`TestRomanProperties` runs your test with the real converters, so it must pass. `checker_test.go` runs it with five broken pairs, and it must fail for each. In three of them both functions share a mistake, once each with `IIII`, `XXXX` and `CCCC`.

## Properties and fuzzing

The fuzz tests from the Testing chapter check properties too, and they are the more powerful tool: the fuzzer watches which code an input reaches, mutates promising inputs, and saves failing ones in `testdata`. But it fuzzes only when you ask with `-fuzz`; a plain `go test` runs just the seed corpus. `quick.Check` tries new random inputs on every `go test` run, needs no flag, and suits small pure functions like these. Its package documentation says it is frozen: it gets no new features.

*Adapted from the "Roman Numerals" chapter of Learn Go with Tests (MIT licence).*
