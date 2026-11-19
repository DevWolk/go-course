package main

import "fmt"

// main computes delivery dates for a few orders from the tests.
func main() {
	for _, order := range [][2]string{
		{"2012-02-13T09:00:00", "NOW"},
		{"1999-06-03T09:45:00", "ASAP"},
		{"2008-12-21T14:50:00", "ASAP"},
		{"2025-02-03T16:00:00", "EOW"},
		{"2007-01-02T14:15:00", "2M"},
		{"2013-11-21T15:30:00", "11M"},
		{"2003-01-01T10:45:00", "Q1"},
		{"2022-10-06T11:00:00", "Q3"},
	} {
		fmt.Printf("DeliveryDate(%q, %q) = %q\n", order[0], order[1], DeliveryDate(order[0], order[1]))
	}
}
