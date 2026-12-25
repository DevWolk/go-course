package main

import (
	"fmt"
	"time"
	_ "time/tzdata" // the time zone database, for systems that have none
)

func main() {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		fmt.Println(err)
		return
	}

	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		fmt.Println(err)
		return
	}

	// One instant on two clocks.
	start := time.Date(2026, time.March, 28, 12, 0, 0, 0, berlin)
	there := start.In(newYork)

	fmt.Println("Berlin:  ", start)
	fmt.Println("New York:", there)
	fmt.Println("==:   ", start == there)
	fmt.Println("Equal:", start.Equal(there))

	// Text without a zone: Parse takes it as UTC.
	const layout = "2006-01-02 15:04"

	utc, _ := time.Parse(layout, "2026-07-01 09:00")
	local, _ := time.ParseInLocation(layout, "2026-07-01 09:00", berlin)

	fmt.Println("Parse:          ", utc)
	fmt.Println("ParseInLocation:", local)

	// A number of seconds from a variable.
	seconds := 90
	// wait := seconds * time.Second // does not compile: int times Duration
	wait := time.Duration(seconds) * time.Second

	fmt.Println("wait:", wait)
	fmt.Println("without the unit:", time.Duration(seconds))

	for _, s := range []string{"1h30m", "250ms", "90", "1d"} {
		d, err := time.ParseDuration(s)
		fmt.Printf("ParseDuration(%q) = %v, %v\n", s, d, err)
	}

	// Berlin moves its clocks forward in the night to March 29.
	fmt.Println("24 hours later:", start.Add(24*time.Hour))
	fmt.Println("one day later: ", start.AddDate(0, 0, 1))
}
