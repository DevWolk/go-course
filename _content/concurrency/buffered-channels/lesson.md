Channels can be *buffered*.  Provide the buffer length as the second argument to `make` to initialize a buffered channel:

```
ch := make(chan int, 100)
```

Sends to a buffered channel block only when the buffer is full. Receives block when the buffer is empty.

Modify the example to overfill the buffer and see what happens.

With a third send before the first receive, the program stops with `fatal error: all goroutines are asleep - deadlock!`. In a *deadlock*, goroutines wait for something that cannot happen any more: here `main` waits for a receive, and no other goroutine is there to receive. Go reports a deadlock only when every goroutine is blocked. While one of them can still run, the blocked ones wait without an error.
