package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Now()
	for {
		// Without a condition, only a statement in the body ends the loop.
		// This one stops after a second so that Run can finish.
		if time.Since(start) > time.Second {
			fmt.Println("stopped after a second")
			return
		}
	}
}
