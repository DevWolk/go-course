A context can carry values. `context.WithValue(parent, key, value)` returns a child context, and `ctx.Value(key)` looks the key up in that context and then in each parent in turn, returning `nil` if no context in the chain has it.

Values exist for data that belongs to the request and has to cross API boundaries that you don't control: a request ID that every log line should include, the signed-in user that a middleware found, a trace ID that has to reach the next service. The middleware and the code that logs are in different packages, and the handlers between them should not need an extra parameter each.

## Not a way to pass parameters

`ctx.Value` returns `any`, and nothing in a function's signature says which values it reads. If a function needs something to do its job, such as a database handle, a limit or an option, make it a parameter. Then the compiler checks the type, and the reader sees the dependency. A function that quietly behaves differently because of a value in its context is hard to test and hard to understand.

A rough test: if the program still works correctly without the value, and the value describes the request rather than how to process it, the context may be the right place for it.

## Keys

Two packages that both use the string `"user"` as a key collide: the later `WithValue` hides the earlier one, and each can read the other's value. `ctx.Value` compares keys with `==`, so the cure is a key that no other package can produce: a value of an unexported type.

```go
type userKey struct{}
```

No other package can name `userKey`, so no other package can make a key equal to `userKey{}`. A value of an empty struct type has size zero.

Don't export the key. Export two functions instead, so the package controls the type of the value:

```go
func WithUser(ctx context.Context, u *User) context.Context
func UserFromContext(ctx context.Context) (*User, bool)
```

`UserFromContext` must survive a context without the value. `ctx.Value` then returns `nil`, and the one-result type assertion `v.(*User)` panics on it. Use the two-result form, `u, ok := v.(*User)`, which reports `false` instead.

One more case: `WithUser(ctx, nil)` stores a nil `*User`. The type assertion succeeds on it, with `ok == true`, and a caller that trusts `ok` dereferences a nil pointer. Treat a nil user as no user.

## Your task

The starting code uses the string `"user"` as its key and a one-result type assertion. Fix it:

1. Replace the key with a value of an unexported type.
2. Make `UserFromContext` return `nil, false` when the context has no user, a value of another type, or a nil `*User`. It must never panic.

Press Run first to see `greet` panic on a context without a user.
