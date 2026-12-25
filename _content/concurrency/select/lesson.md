The `select` statement lets a goroutine wait on multiple communication operations.

A `select` blocks until one of its cases can run, then it executes that case.  It chooses one at random if multiple are ready.

A `break` in a case leaves the `select`, not a loop around it. The example uses `return`; [Break, labels and fallthrough](#/flowcontrol/labels-and-fallthrough) shows a `break` with a label.
