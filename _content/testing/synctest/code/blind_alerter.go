package main

import (
	"time"
)

// BlindAlerter schedules alerts for blind amounts.
type BlindAlerter interface {
	ScheduleAlertAt(duration time.Duration, amount int)
}

// BlindAlerterFunc allows you to implement BlindAlerter with a function.
type BlindAlerterFunc func(duration time.Duration, amount int)

// ScheduleAlertAt is BlindAlerterFunc's implementation of BlindAlerter.
func (a BlindAlerterFunc) ScheduleAlertAt(duration time.Duration, amount int) {
	// TODO: implement
}

// NewAlerter returns a BlindAlerterFunc and a channel that receives the
// formatted alert message once each scheduled duration elapses.
func NewAlerter() (BlindAlerterFunc, <-chan string) {
	return nil, nil // TODO: implement
}
