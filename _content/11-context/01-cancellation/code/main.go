package main

import (
	"context"
	"fmt"
)

// count sends 1, 2, 3, ... on out until ctx is cancelled, then returns
// ctx.Err() to say why it stopped.
func count(ctx context.Context, out chan<- int) error {
	for i := 1; ; i++ {
		select {
		case out <- i:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // releases the context on every path out of main

	numbers := make(chan int)
	done := make(chan error)

	go func() { done <- count(ctx, numbers) }()

	for range 3 {
		fmt.Println("got", <-numbers)
	}

	fmt.Println("before cancel, ctx.Err() =", ctx.Err())
	cancel()
	fmt.Println("count returned:", <-done)
	fmt.Println("after cancel, ctx.Err() =", ctx.Err())

	cancel() // a second call does nothing

	// Contexts form a tree. Cancelling a parent cancels its children;
	// cancelling a child leaves the parent alone.
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()

	child, cancelChild := context.WithCancel(parent)
	defer cancelChild()

	cancelChild()
	fmt.Println("child cancelled: parent.Err() =", parent.Err(), "child.Err() =", child.Err())

	other, cancelOther := context.WithCancel(parent)
	defer cancelOther()

	cancelParent()
	<-other.Done() // closed because the parent was cancelled
	fmt.Println("parent cancelled: other.Err() =", other.Err())
}
