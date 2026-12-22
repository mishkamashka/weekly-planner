package bot

import (
	"testing"
	"time"
)

func TestMantraForDateDoesNotRepeatWithinCycle(t *testing.T) {
	start := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	seen := make(map[string]bool)
	for i := range mantras {
		m := mantraForDate(start.AddDate(0, 0, i))
		if seen[m] {
			t.Fatalf("mantra repeated on day %d: %q", i, m)
		}
		seen[m] = true
	}
}

func TestMantraForDateIsStableWithinDay(t *testing.T) {
	morning := time.Date(2026, 12, 22, 0, 1, 0, 0, time.UTC)
	evening := time.Date(2026, 12, 22, 23, 59, 0, 0, time.UTC)
	if mantraForDate(morning) != mantraForDate(evening) {
		t.Fatal("mantra changed within the same day")
	}
}

func TestRandomMantraDoesNotRepeatInARow(t *testing.T) {
	b := &Bot{}
	last := ""
	for range 200 {
		m := b.randomMantra()
		if m == last {
			t.Fatalf("mantra repeated in a row: %q", m)
		}
		last = m
	}
}
