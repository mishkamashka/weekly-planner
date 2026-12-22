package week

import (
	"testing"
	"time"
)

func TestLabel(t *testing.T) {
	tests := map[string]string{
		"2026-02-02": "2–8 Feb 2026",
		"2026-03-02": "2–8 Mar 2026",
		"2026-03-08": "2–8 Mar 2026",
		"2026-04-01": "30 Mar – 5 Apr 2026",
		"2026-12-31": "28 Dec 2026 – 3 Jan 2027",
		"2027-01-03": "28 Dec 2026 – 3 Jan 2027",
	}
	for date, want := range tests {
		day, err := time.Parse("2006-01-02", date)
		if err != nil {
			t.Fatal(err)
		}
		if got := Label(day); got != want {
			t.Errorf("Label(%s) = %q, want %q", date, got, want)
		}
	}
}

func TestSundayBelongsToThePastWeek(t *testing.T) {
	sunday := time.Date(2026, 12, 27, 20, 0, 0, 0, time.UTC)
	if DayIndex(sunday) != 6 || Monday(sunday).Format("2006-01-02") != "2026-12-21" {
		t.Fatalf("index %d, monday %s", DayIndex(sunday), Monday(sunday))
	}
}
