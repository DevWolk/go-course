package main

import (
	"errors"
	"fmt"
	"strconv"
)

// parsePort turns a string such as "8080" into a TCP port number.
func parsePort(s string) (int, error) {
	if s == "" {
		return 0, errors.New("port is empty")
	}

	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("port %q is not a number", s)
	}

	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port %d is out of range 1-65535", n)
	}

	return n, nil
}

func main() {
	// An error is a value like any other, so it can go into a slice.
	var rejected []error

	for _, s := range []string{"8080", "", "http", "70000", "443"} {
		port, err := parsePort(s)
		if err != nil {
			rejected = append(rejected, err)
			continue
		}

		fmt.Println("port", port)
	}

	fmt.Println(len(rejected), "inputs rejected:")

	for _, err := range rejected {
		fmt.Println("-", err)
	}
}
