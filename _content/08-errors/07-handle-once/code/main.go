package main

import (
	"errors"
	"fmt"
	"log"
	"os"
)

// The log writes to standard output without timestamps, so the output is
// easy to read here.
var logger = log.New(os.Stdout, "log: ", 0)

var errDenied = errors.New("permission denied")

// Log and return: every layer reports the same failure.

func readFileNoisy(name string) error {
	logger.Printf("read %s failed: %v", name, errDenied)
	return errDenied
}

func loadConfigNoisy() error {
	if err := readFileNoisy("app.conf"); err != nil {
		logger.Printf("load config failed: %v", err)
		return err
	}

	return nil
}

// Wrap and return: each layer adds what it knows, and one place logs.

func readFile(name string) error {
	return fmt.Errorf("read %s: %w", name, errDenied)
}

func loadConfig() error {
	if err := readFile("app.conf"); err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	return nil
}

func main() {
	fmt.Println("Log and return:")

	if err := loadConfigNoisy(); err != nil {
		logger.Printf("start: %v", err)
	}

	fmt.Println()
	fmt.Println("Wrap, then handle once:")

	if err := loadConfig(); err != nil {
		logger.Printf("start: %v", err)
	}
}
