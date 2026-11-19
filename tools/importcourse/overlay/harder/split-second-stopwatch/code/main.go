package main

import "fmt"

// main runs a stopwatch through a few commands from its tests.
func main() {
	sw := NewSplitSecondStopwatch()
	fmt.Printf("State() = %q\n", sw.State())
	fmt.Println("Start() =", sw.Start())
	sw.AdvanceTime("00:01:30")
	fmt.Println("AdvanceTime(\"00:01:30\")")
	fmt.Println("Lap() =", sw.Lap())
	sw.AdvanceTime("00:00:20")
	fmt.Println("AdvanceTime(\"00:00:20\")")
	fmt.Printf("CurrentLap() = %q\n", sw.CurrentLap())
	fmt.Printf("Total() = %q\n", sw.Total())
	fmt.Printf("PreviousLaps() = %q\n", sw.PreviousLaps())
	fmt.Println("Stop() =", sw.Stop())
	fmt.Printf("State() = %q\n", sw.State())
	fmt.Println("Stop() =", sw.Stop())
	fmt.Println("Reset() =", sw.Reset())
	fmt.Printf("Total() = %q\n", sw.Total())
}
