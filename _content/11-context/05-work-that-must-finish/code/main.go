package main

import (
	"context"
	"fmt"
	"time"
)

type requestIDKey struct{}

// saveAudit pretends to write an audit record, which takes 10 ms.
func saveAudit(ctx context.Context, event string) error {
	timer := time.NewTimer(10 * time.Millisecond)
	defer timer.Stop()

	select {
	case <-timer.C:
		fmt.Printf("  audit saved: %s (request %v)\n", event, ctx.Value(requestIDKey{}))
		return nil
	case <-ctx.Done():
		return fmt.Errorf("save audit %q: %w", event, ctx.Err())
	}
}

func main() {
	// The request's context. Its client has already hung up.
	request, cancelRequest := context.WithCancel(context.Background())
	request = context.WithValue(request, requestIDKey{}, "req-42")
	cancelRequest()

	fmt.Println("With the request's context:")

	if err := saveAudit(request, "order paid"); err != nil {
		fmt.Println("  error:", err)
	}

	fmt.Println("With context.WithoutCancel and a timeout of its own:")

	detached := context.WithoutCancel(request)
	fmt.Println("  detached.Err() =", detached.Err(), "| Done() is nil:", detached.Done() == nil)

	ctx, cancel := context.WithTimeout(detached, time.Second)
	defer cancel()

	if err := saveAudit(ctx, "order paid"); err != nil {
		fmt.Println("  error:", err)
	}

	fmt.Println("context.AfterFunc:")

	conn, closeConn := context.WithCancel(context.Background())
	defer closeConn()

	closed := make(chan struct{})
	stop := context.AfterFunc(conn, func() {
		fmt.Println("  connection closed because its context ended")
		close(closed)
	})

	closeConn()
	<-closed // f runs in a goroutine of its own
	fmt.Println("  stop() after f started returns", stop())

	other, cancelOther := context.WithCancel(context.Background())
	stopOther := context.AfterFunc(other, func() { fmt.Println("  never printed") })
	fmt.Println("  stop() before the context ends returns", stopOther())
	cancelOther() // f was unregistered, so it does not run
}
