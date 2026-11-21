Tests written first do more than check code: each one is a small decision about the API. This lesson grows a dictionary one test at a time, and the error results of its methods come from tests that asked for them.

## How Search grew

The first test put `"test"` into a map and wanted its definition back. A function `Search(dictionary map[string]string, word string) string` returning `dictionary[word]` made it pass. The refactor gave the map a name and made `Search` a method:

```go
type Dictionary map[string]string

func (d Dictionary) Search(word string) string { return d[word] }
```

The next test searched for a word that is not there. Looking up a missing key returns the zero value, `""`, and the caller cannot tell "no such word" from "a word with an empty definition". The test asked for an error:

```go
_, err := d.Search("unknown")
if err == nil {
	t.Fatal("want an error")
}
```

That does not compile yet:

```
./main_test.go:7:12: assignment mismatch: 2 variables but d.Search returns 1 value
```

The smallest change that compiles returns `d[word], nil`, and the test fails with its own message. The comma-ok form of a map lookup, `definition, ok := d[word]`, tells the two cases apart, and returning an error when `ok` is false makes it pass.

The first version created the error with `errors.New` inside `Search`, and the test compared its text. The refactor moved it into a package variable, `ErrNotFound`, and the test switched to `errors.Is(err, ErrNotFound)`. Now the message can change without breaking the test, and callers have something to check against.

## Add

The test for a new word passed with one line, `d[word] = definition`. `Add` has a value receiver, yet the caller sees the new word: a map value refers to the map's data, so a copy of it refers to the same data. That data has to exist, though. Reading a nil map works like reading an empty one, but writing to it panics with `assignment to entry in nil map`. So a `Dictionary` has to start as `Dictionary{}` or `make(Dictionary)`, never as `var d Dictionary`.

## Your task

The tests in `main_test.go` are in the order they were written, and the code stops after the first test for `Add`. Press Check and take the failures one at a time, in that order:

1. **Add an existing word.** Assigning to a map key overwrites what was there, so `Add` replaces the definition silently. The test wants `ErrWordExists` and the old definition kept. In a real cycle this test would first fail to compile, because `Add` returned nothing; here `Add` already returns an `error`, so you start at the failing run.
2. **Update.** The first test wants the definition replaced. Make that pass, then look at the second: updating a word that is not there must not add it, and must return `ErrWordDoesNotExist`.
3. **Delete.** The built-in `delete(m, key)` removes a key. Deleting a word that is not there returns `ErrWordDoesNotExist`.

Why a separate `ErrWordDoesNotExist` and not `ErrNotFound` again? They mean different things to a caller: a search that found nothing is a normal answer, while an update of a missing word is a mistake in the request. A web page might show "no results" for the first and report a bad request for the second.

## Refactor

When everything passes, look at the three methods. Each starts by asking whether the word is there. That question deserves a name:

```go
func (d Dictionary) has(word string) bool {
	_, ok := d[word]
	return ok
}
```

With it, each method reads as its rule: `Add` refuses a word it has, `Update` and `Delete` refuse a word it does not. Press Check after the change: the tests stay green.

The test file went through the same kind of refactoring. `assertDefinition`, `assertMissing` and `assertError` appeared when the second and third test repeated the same checks, and each new test then took a few lines. They are not the generic `assertEqual` helpers that [Helpers, t.Error and t.Fatal](#/testing/helpers) advises against: each checks one thing about a `Dictionary` and says in its message what was wrong.

*Adapted from the "Maps" chapter of Learn Go with Tests (MIT licence).*
