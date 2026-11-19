package main

import (
	"fmt"
	"time"
)

// main schedules an alert 10ms ahead and waits for it, at most a second.
// Unlike the test, it waits in real time.
func main() {
	alerter, alerts := NewAlerter()

	alerter.ScheduleAlertAt(10*time.Millisecond, 100)
	fmt.Println("ScheduleAlertAt(10ms, 100)")

	select {
	case got := <-alerts:
		fmt.Printf("alert: %q\n", got)
	case <-time.After(time.Second):
		fmt.Println("no alert within a second")
	}
}
