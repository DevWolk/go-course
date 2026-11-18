garminctl talks to Garmin Connect with a short-lived access token, valid for about an hour. When it expires, the client trades the long-lived sign-in for a new one. That exchange is a network round trip.

Several goroutines can use the client at once. When the token expires, all of them notice at about the same moment. If each one runs its own exchange, the server sees a burst of identical requests, and the tokens overwrite each other in some random order.

## Check, lock, check again

The fix in garminctl's `bearer` has three parts.

1. **A fast path without waiting.** Read the token under the state mutex `mu`. If it is still valid, return it. Most calls end here.
2. **One refresh at a time.** A second mutex, `refreshMu`, is held only by the caller doing a refresh. A caller that finds the token expired takes it, and the others queue behind it.
3. **Look again after the lock.** When a waiting caller finally gets `refreshMu`, the caller before it has usually stored a new token already. So read the state again and return the new token if it is valid. Without this second check every waiting caller still runs its own exchange, one after another.

```go
c.refreshMu.Lock()
defer c.refreshMu.Unlock()

gen, signedIn, tok := c.state() // again: it may have changed while we waited
```

Why two mutexes? `mu` guards the fields and is held for a few instructions. If the refresh held `mu` across the network call, every other method, even `SignedIn`, would wait for the network. `refreshMu` makes only the callers that need a new token wait.

## The session may change meanwhile

While the exchange runs, nothing stops the user from signing out, or signing out and signing in with another account. The exchange then returns a token for a session that no longer exists, and storing it would put the old account's token into the new session.

garminctl compares the identity of the sign-in before and after the exchange and refuses to store the token if it changed. Here every `SignIn` and `SignOut` increments `gen`; remember it at the second check and compare it under `mu` before you store. If it changed, return an error that wraps `ErrNotLoggedIn` and store nothing.

A failed exchange is different: a network error is temporary, so keep the session and return the error. (garminctl signs out only when Garmin answers the exchange with HTTP 401.)

## Your task

`Bearer` starts with the naive version: it refreshes without any coordination. The program shows the problem: five callers, five exchanges.

1. Add `refreshMu` to `Client`.
2. In `Bearer`, take it after the fast path and check the state again.
3. After the exchange, store the token only if `gen` is unchanged.

The tests start eight callers on an expired token and expect one exchange, check that `SignedIn` answers while a refresh is running, and sign out during a refresh.
