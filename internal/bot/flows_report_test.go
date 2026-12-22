package bot

import (
	"bytes"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/mishkamashka/weekly-planner/internal/store"
)

func TestEnergySummary(t *testing.T) {
	tests := []struct {
		values [7]int
		want   string
	}{
		{[7]int{}, "no answers"},
		{[7]int{0, 4}, "Rested (Tue)"},
		{[7]int{1, 4, 4, 5, 0, 4, 3}, "mostly Rested, best Thu, lowest Mon"},
		{[7]int{2, 4}, "mixed, best Tue, lowest Mon"},
		{[7]int{2, 5, 5, 2, 5}, "mostly Great, best Tue, Wed, Fri, lowest Mon, Thu"},
	}
	for _, tt := range tests {
		if got := energySummary(tt.values); got != tt.want {
			t.Errorf("energySummary(%v) = %q, want %q", tt.values, got, tt.want)
		}
	}
}

func TestEnergyReport(t *testing.T) {
	sunday := time.Date(2026, 12, 27, 20, 0, 0, 0, time.UTC)
	w := newEnergyWeek([]*store.EnergyCheckin{
		{Date: "2026-12-21", MentalRating: "super_tired", PhysicalRating: "tired"},
		{Date: "2026-12-22", MentalRating: "rested", PhysicalRating: "rested"},
		{Date: "2026-12-23", MentalRating: "rested", PhysicalRating: "a_bit_tired"},
		{Date: "2026-12-25", MentalRating: "great", PhysicalRating: "a_bit_tired"},
		{Date: "2026-12-26", MentalRating: "a_bit_tired", PhysicalRating: "a_bit_tired"},
		{Date: "2026-12-27", MentalRating: "rested"},
	})
	want := "📊 Energy, 21–27 Dec 2026\n\n🧠 Mental: mostly Rested, best Fri, lowest Mon\n" +
		"💪 Physical: mostly A Bit Tired, best Tue, lowest Mon\n\nAnswered 5 of 7 days"
	if got := energyReportText(w, sunday); got != want {
		t.Errorf("text = %q, want %q", got, want)
	}

	data, err := energyReportChart(w, sunday)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	// CHART_OUT=/tmp/chart.png go test ./internal/bot saves the chart to look at.
	if path := os.Getenv("CHART_OUT"); path != "" {
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
