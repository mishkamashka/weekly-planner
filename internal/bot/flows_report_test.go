package bot

import (
	"bytes"
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mishkamashka/weekly-planner/internal/store"
)

var testSunday = time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)

func TestWeekSummary(t *testing.T) {
	tests := []struct {
		levels []int
		want   string
	}{
		{[]int{0, 0, 0, 0, 0, 0, 0}, "no answers"},
		{[]int{0, 4, 0, 0, 0, 0, 0}, "Rested (Tue)"},
		{[]int{1, 4, 4, 5, 0, 4, 3}, "mostly Rested, best Thu, lowest Mon"},
		{[]int{2, 4, 0, 0, 0, 0, 0}, "mixed, best Tue, lowest Mon"},
	}
	for _, tt := range tests {
		if got := weekSummary(tt.levels); got != tt.want {
			t.Errorf("weekSummary(%v) = %q, want %q", tt.levels, got, tt.want)
		}
	}
}

func TestLongSummary(t *testing.T) {
	if got, want := longSummary([]int{4, 4, 0, 5, 2, 4}), "mostly Rested (Great 1, Rested 3, Tired 1)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := longSummary([]int{0, 0}); got != "no answers" {
		t.Errorf("got %q", got)
	}
}

func TestPeriodStart(t *testing.T) {
	wednesday := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	want := map[string]string{"1w": "2026-12-21", "2w": "2026-12-10", "1m": "2026-11-24", "3m": "2026-09-24"}
	for _, p := range reportPeriods {
		if got := p.start(wednesday).Format("2006-01-02"); got != want[p.Key] {
			t.Errorf("%s starts on %s, want %s", p.Key, got, want[p.Key])
		}
	}
}

func TestWeeklyReportText(t *testing.T) {
	monday := testSunday.AddDate(0, 0, -6)
	current := newEnergyDays([]*store.EnergyCheckin{
		{Date: "2026-12-20", MentalRating: "great", PhysicalRating: "great"}, // not this week
		{Date: "2026-12-21", MentalRating: "tired", PhysicalRating: "tired"},
		{Date: "2026-12-22", MentalRating: "rested", PhysicalRating: "a_bit_tired"},
		{Date: "2026-12-23", MentalRating: "rested", PhysicalRating: "a_bit_tired"},
		{Date: "2026-12-27", MentalRating: "great"},
	}, monday, 7)
	previous := energyDays{mental: []int{2, 2, 2, 0, 0, 0, 0}, physical: []int{3, 3, 2, 0, 0, 0, 0}}

	want := "📊 Energy, 21–27 Dec 2026\n\n🧠 Mental: mostly Rested, best Sun, lowest Mon\n" +
		"💪 Physical: mostly A Bit Tired, best Tue, Wed, lowest Mon\n\nAnswered 3 of 7 days\n\n" +
		"Compared to last week:\n🧠 higher ↑\n💪 about the same"
	if got := energyReportText(reportPeriods[0], testSunday, current, previous); got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}

	previous.mental[0], previous.physical[0] = 0, 0 // two answered days left
	if got := energyReportText(reportPeriods[0], testSunday, current, previous); strings.Contains(got, "Compared") {
		t.Errorf("compared with too few answers: %q", got)
	}
}

// CHART_DIR=/some/dir go test ./internal/bot saves the charts to look at.
func TestReportCharts(t *testing.T) {
	for _, p := range reportPeriods {
		days := energyDays{mental: make([]int, p.Days), physical: make([]int, p.Days)}
		rnd := rand.New(rand.NewPCG(1, 2))
		mental, physical := 3, 4
		for i := range p.Days {
			mental = min(5, max(1, mental+rnd.IntN(3)-1))
			physical = min(5, max(1, physical+rnd.IntN(3)-1))
			if i%17 == 3 { // a missed day
				continue
			}
			days.mental[i], days.physical[i] = mental, physical
		}
		data, err := energyReportChart(p, testSunday, days)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := png.Decode(bytes.NewReader(data)); err != nil {
			t.Fatal(err)
		}
		if text := energyReportText(p, testSunday, days, days); len([]rune(text)) > 1024 {
			t.Errorf("%s caption is over Telegram's limit: %d", p.Key, len([]rune(text)))
		}
		if dir := os.Getenv("CHART_DIR"); dir != "" {
			if err := os.WriteFile(filepath.Join(dir, p.Key+".png"), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}
