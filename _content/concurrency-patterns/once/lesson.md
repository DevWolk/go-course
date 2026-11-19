Some work should happen at most once even when many goroutines ask for it: parsing an embedded file, opening a shared connection, closing a channel. Package-level initialization runs before `main`, whether or not the program needs the result. `sync.Once` runs it on first use instead, and is safe when the first use comes from several goroutines at once.

```go
var (
	profileOnce sync.Once
	profile     *Profile
	errProfile  error
)

func DefaultProfile() (*Profile, error) {
	profileOnce.Do(func() {
		profile, errProfile = parseProfile(profileJSON)
	})

	return profile, errProfile
}
```

`once.Do(f)` calls `f` on the first call only. A goroutine that calls `Do` while `f` is still running waits until it returns, so every caller sees the finished result. If `f` calls `Do` on the same `Once`, it deadlocks.

Go 1.21 added three helpers that wrap a `Once` and the variables it fills:

- `sync.OnceFunc(f)` returns a function that calls `f` the first time and does nothing after that.
- `sync.OnceValue(f)` returns a function that calls `f` once and returns its result on every call.
- `sync.OnceValues(f)` does the same for a function with two results, usually a value and an error.

With `OnceValues` the code above becomes one variable:

```go
var DefaultProfile = sync.OnceValues(func() (*Profile, error) {
	return parseProfile(profileJSON)
})
```

Things to know:

- The error is cached too. If the first call fails, every later call gets the same error and `f` is not run again. That fits data compiled into the program, which cannot get better on a second try. For something that can recover, such as a network call, use a cache that keeps successes only ([Single-flight](#/concurrency-patterns/single-flight)).
- Every caller gets the same value. If it is a map, slice or pointer, callers share it and must not modify it, or the function should return a copy.
- Panics differ. When `f` panics inside `once.Do`, the `Once` counts as done and later calls return without doing anything. A function from `OnceFunc`, `OnceValue` or `OnceValues` panics again with the same value on every call.
- A `Once` must not be copied after first use. Keep it in a struct you pass by pointer, as `Conn` in the example does.

`OnceFunc` is also useful for functions that release something. If `release` can be called twice, for example once early on success and once more from a `defer`, wrapping it with `OnceFunc` makes the second call harmless. The example shows this together with a `Close` method that may be called twice.
