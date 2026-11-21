package main

import "fmt"

// main formats a few ledgers from the tests. Run it before and after each
// refactoring step: the output must stay the same.
func main() {
	entries := []Entry{
		{Date: "2015-01-01", Description: "Buy present", Change: -1000},
		{Date: "2015-01-02", Description: "Get present", Change: 1000},
		{Date: "2015-01-01", Description: "Freude schoner Gotterfunken", Change: -123456},
	}
	for _, f := range [][2]string{{"USD", "en-US"}, {"EUR", "nl-NL"}} {
		out, err := FormatLedger(f[0], f[1], entries)
		fmt.Printf("FormatLedger(%q, %q, entries) error: %v\n%s\n", f[0], f[1], err, out)
	}

	_, err := FormatLedger("USD", "nl-US", nil)
	fmt.Printf("FormatLedger(%q, %q, nil) returns an error: %t\n", "USD", "nl-US", err != nil)
}
