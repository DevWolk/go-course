package main

import (
	"os"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{name: "name from config", config: "name=Gopher\n", want: "hello, Gopher\n"},
		{name: "empty config", config: "", want: "hello, world\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := setupApp(t, tt.config)
			if log == nil {
				t.Fatal("setupApp returned nil; it should return the open log file")
			}

			if err := Run(t.Context(), log); err != nil {
				t.Fatalf("Run() returned error: %v", err)
			}

			got, err := os.ReadFile(log.Name())
			if err != nil {
				t.Fatal(err)
			}

			if string(got) != tt.want {
				t.Errorf("Run() wrote %q to the log, want %q", got, tt.want)
			}
		})
	}
}
