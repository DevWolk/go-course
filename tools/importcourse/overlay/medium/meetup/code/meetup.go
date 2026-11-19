package main

import "time"

// Define the WeekSchedule type here.
type WeekSchedule int

// The week schedules the tests use. Change their values to suit Day.
const (
	First WeekSchedule = iota
	Second
	Third
	Fourth
	Teenth
	Last
)

func Day(wSched WeekSchedule, wDay time.Weekday, month time.Month, year int) int {
	return 0 // TODO: implement
}
