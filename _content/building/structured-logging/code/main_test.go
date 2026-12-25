package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
)

// records reads the JSON lines in buf and returns them without the time and
// with sorted keys, so that a test can compare them.
func records(t *testing.T, buf *bytes.Buffer) []string {
	t.Helper()

	var out []string

	for line := range strings.Lines(buf.String()) {
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("the log line %q is not JSON: %v. Use slog.NewJSONHandler.", line, err)
		}

		delete(rec, "time")

		b, err := json.Marshal(rec)
		if err != nil {
			t.Fatal(err)
		}

		out = append(out, string(b))
	}

	return out
}

func TestNewLoggerLevel(t *testing.T) {
	var (
		buf   bytes.Buffer
		level slog.LevelVar
	)

	level.Set(slog.LevelWarn)
	logger := newLogger(&buf, &level)

	logger.Info("one")
	logger.Warn("two")
	level.Set(slog.LevelDebug)
	logger.Debug("three")

	got := records(t, &buf)

	want := []string{`{"level":"WARN","msg":"two"}`, `{"level":"DEBUG","msg":"three"}`}
	if !slices.Equal(got, want) {
		t.Errorf("Info(one) and Warn(two) at level WARN, then Debug(three) at level DEBUG wrote\n%s\nwant\n%s\n"+
			"Pass level itself in HandlerOptions.Level, so that a later Set on the LevelVar counts.",
			strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestNewLoggerRedacts(t *testing.T) {
	tests := []struct {
		name string
		log  func(l *slog.Logger)
		want string
	}{
		{
			name: "top level", log: func(l *slog.Logger) { l.Info("m", "card", "4111", "id", 1) },
			want: `{"card":"REDACTED","id":1,"level":"INFO","msg":"m"}`,
		},
		{
			name: "in a group", log: func(l *slog.Logger) { l.Info("m", slog.Group("payment", "card", "4111", "id", 1)) },
			want: `{"level":"INFO","msg":"m","payment":{"card":"REDACTED","id":1}}`,
		},
		{
			name: "added by With", log: func(l *slog.Logger) { l.With("card", "4111").Info("m") },
			want: `{"card":"REDACTED","level":"INFO","msg":"m"}`,
		},
		{
			name: "other keys", log: func(l *slog.Logger) { l.Info("m", "cardinal", "red") },
			want: `{"cardinal":"red","level":"INFO","msg":"m"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			tt.log(newLogger(&buf, slog.LevelInfo))

			got := strings.Join(records(t, &buf), "\n")
			if got != tt.want {
				t.Errorf("wrote %s\n want %s\nCompare a.Key with \"card\" in HandlerOptions.ReplaceAttr and return every other attribute as it is.", got, tt.want)
			}
		})
	}
}

func TestPayAll(t *testing.T) {
	payments := []Payment{{ID: 1, Amount: 500, Card: "4111"}, {ID: 2, Amount: 70, Card: "5500"}, {ID: 3, Amount: 9, Card: "3400"}}

	var (
		buf  bytes.Buffer
		paid []int
	)

	// This logger redacts nothing, so the test does not depend on newLogger.
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	payAll(logger, payments, func(p Payment) error {
		paid = append(paid, p.ID)

		written := records(t, &buf)
		if n := len(written); n == 0 || !strings.Contains(written[n-1], `"msg":"paying"`) || !strings.Contains(written[n-1], fmt.Sprintf(`"id":%d`, p.ID)) {
			t.Errorf("payAll called pay for payment %d before it logged \"paying\" for it", p.ID)
		}

		if p.ID == 2 {
			return errors.New("card declined")
		}

		return nil
	})

	if want := []int{1, 2, 3}; !slices.Equal(paid, want) {
		t.Errorf("payAll called pay for the payments %v; want %v. A payment that fails must not stop the others.", paid, want)
	}

	got := records(t, &buf)

	want := []string{
		`{"level":"DEBUG","msg":"paying","payment":{"amount":500,"card":"4111","id":1}}`,
		`{"level":"INFO","msg":"paid","payment":{"amount":500,"card":"4111","id":1}}`,
		`{"level":"DEBUG","msg":"paying","payment":{"amount":70,"card":"5500","id":2}}`,
		`{"err":"card declined","level":"ERROR","msg":"payment failed","payment":{"amount":70,"card":"5500","id":2}}`,
		`{"level":"DEBUG","msg":"paying","payment":{"amount":9,"card":"3400","id":3}}`,
		`{"level":"INFO","msg":"paid","payment":{"amount":9,"card":"3400","id":3}}`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("payAll logged these records (time left out):\n%s\nwant\n%s\n"+
			"Make a logger for each payment with logger.With(slog.Group(\"payment\", ...)). WithGroup would put err into the group too.",
			strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
