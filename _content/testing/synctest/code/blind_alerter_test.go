package main

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestNewAlerter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		alerter, alerts := NewAlerter()

		start := time.Now()
		alerter.ScheduleAlertAt(5*time.Second, 100)

		synctest.Wait()
		select {
		case got := <-alerts:
			t.Fatalf("did not expect an alert yet, got %q", got)
		default:
		}

		got := <-alerts
		want := "Blind is now 100"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}

		if elapsed := time.Since(start); elapsed != 5*time.Second {
			t.Errorf("the alert came after %v, want 5s", elapsed)
		}
	})
}
