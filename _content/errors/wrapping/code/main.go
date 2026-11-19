package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// The second setting has a typo.
const appConf = `timeout = 30
retries = ten
workers = 4`

// parseSetting reads one "key = number" line.
func parseSetting(line string) (string, int, error) {
	key, value, ok := strings.Cut(line, "=")
	if !ok {
		return "", 0, fmt.Errorf("want key = value, got %q", line)
	}

	key = strings.TrimSpace(key)

	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return "", 0, fmt.Errorf("%s: %w", key, err)
	}

	return key, n, nil
}

// loadConfig reads every line of a config file.
func loadConfig(name, text string) (map[string]int, error) {
	config := map[string]int{}

	for i, line := range strings.Split(text, "\n") {
		key, n, err := parseSetting(line)
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", name, i+1, err)
		}

		config[key] = n
	}

	return config, nil
}

func main() {
	_, err := loadConfig("app.conf", appConf)
	fmt.Println(err)

	// The original error is still inside, so errors.Is can find it.
	fmt.Println("invalid syntax:", errors.Is(err, strconv.ErrSyntax))

	// Each layer wraps the one below. errors.Unwrap removes one layer.
	fmt.Println("the chain:")

	for e := err; e != nil; e = errors.Unwrap(e) {
		fmt.Printf("  %-20T %v\n", e, e)
	}

	// %v copies the text but not the error, so the chain ends here.
	flat := fmt.Errorf("start: %v", err)
	fmt.Println(flat)
	fmt.Println("invalid syntax:", errors.Is(flat, strconv.ErrSyntax))
}
