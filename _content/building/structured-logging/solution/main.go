package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
)

// Payment is one payment to make.
type Payment struct {
	ID     int
	Amount int // in cents
	Card   string
}

// newLogger returns a logger that writes each record to w as one line of JSON.
//
// It leaves out records below level. level may be a *slog.LevelVar, which the
// program can change while the logger is in use. The value of every attribute
// with the key "card", inside a group too, is replaced by "REDACTED".
func newLogger(w io.Writer, level slog.Leveler) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == "card" {
				return slog.String("card", "REDACTED")
			}

			return a
		},
	}))
}

// payAll makes every payment by calling pay and logs what happens:
//
//	DEBUG "paying"          before each payment
//	INFO  "paid"            when it worked
//	ERROR "payment failed"  when pay returned an error, which is in "err"
//
// Every record has a group "payment" with the attributes "id", "amount" and
// "card". A payment that fails does not stop the others.
func payAll(logger *slog.Logger, payments []Payment, pay func(Payment) error) {
	for _, p := range payments {
		logger := logger.With(slog.Group("payment", "id", p.ID, "amount", p.Amount, "card", p.Card))
		logger.Debug("paying")

		if err := pay(p); err != nil {
			logger.Error("payment failed", "err", err)
			continue
		}

		logger.Info("paid")
	}
}

func main() {
	var level slog.LevelVar // Info until Set changes it

	logger := newLogger(os.Stdout, &level)

	payments := []Payment{
		{ID: 1, Amount: 1250, Card: "4111 1111 1111 1111"},
		{ID: 2, Amount: 99, Card: "5500 0000 0000 0004"},
	}
	pay := func(p Payment) error {
		if p.ID == 2 {
			return errors.New("card declined")
		}

		return nil
	}

	payAll(logger, payments, pay)

	fmt.Println("== again, with debug records")
	level.Set(slog.LevelDebug)
	payAll(logger, payments, pay)

	fmt.Println("== package log, after SetDefault")
	slog.SetDefault(logger)
	log.Println("a line from older code")
}
