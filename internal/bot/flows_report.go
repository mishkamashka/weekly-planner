package bot

import (
	"bytes"
	"context"
	"fmt"
	"image/color"
	"log/slog"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/mishkamashka/weekly-planner/internal/chart"
	"github.com/mishkamashka/weekly-planner/internal/store"
	"github.com/mishkamashka/weekly-planner/internal/week"
)

var (
	mentalColor   = color.RGBA{0x6a, 0x4c, 0xe2, 255}
	physicalColor = color.RGBA{0xd6, 0x45, 0x7f, 255}
)

// energyWeek holds level numbers (1 = Super Tired … 5 = Great, 0 = no answer)
// for Monday through Sunday.
type energyWeek struct {
	mental, physical [7]int
}

func newEnergyWeek(checkins []*store.EnergyCheckin) energyWeek {
	var w energyWeek
	for _, c := range checkins {
		date, err := time.Parse("2006-01-02", c.Date)
		if err != nil {
			slog.Error("invalid check-in date", "id", c.ID, "err", err)
			continue
		}
		day := week.DayIndex(date)
		w.mental[day] = energyLevel(c.MentalRating)
		w.physical[day] = energyLevel(c.PhysicalRating)
	}
	return w
}

func energyLevel(key string) int {
	for i, r := range energyRatings {
		if r.Key == key {
			return i + 1
		}
	}
	return 0
}

// answered counts the days with both ratings.
func (w energyWeek) answered() int {
	n := 0
	for d := range w.mental {
		if w.mental[d] > 0 && w.physical[d] > 0 {
			n++
		}
	}
	return n
}

// energySummary describes one line of the chart, e.g.
// "mostly Rested, best Thu, lowest Mon".
func energySummary(values [7]int) string {
	dayNames := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	days := make(map[int][]string)
	lowest, best := 0, 0
	for d, v := range values {
		if v == 0 {
			continue
		}
		days[v] = append(days[v], dayNames[d])
		if lowest == 0 || v < lowest {
			lowest = v
		}
		if v > best {
			best = v
		}
	}
	if best == 0 {
		return "no answers"
	}
	if lowest == best {
		return fmt.Sprintf("%s (%s)", energyRatings[best-1].Name, strings.Join(days[best], ", "))
	}

	common, tie := 0, false
	for v := lowest; v <= best; v++ {
		switch {
		case len(days[v]) > len(days[common]):
			common, tie = v, false
		case len(days[v]) > 0 && len(days[v]) == len(days[common]):
			tie = true
		}
	}
	overall := "mixed"
	if !tie {
		overall = "mostly " + energyRatings[common-1].Name
	}
	return fmt.Sprintf("%s, best %s, lowest %s",
		overall, strings.Join(days[best], ", "), strings.Join(days[lowest], ", "))
}

func energyReportText(w energyWeek, now time.Time) string {
	return fmt.Sprintf("📊 Energy, %s\n\n🧠 Mental: %s\n💪 Physical: %s\n\nAnswered %d of %d days",
		week.Label(now), energySummary(w.mental), energySummary(w.physical),
		w.answered(), week.DayIndex(now)+1)
}

func energyReportChart(w energyWeek, now time.Time) ([]byte, error) {
	levels := make([]chart.Level, len(energyRatings))
	for i, r := range energyRatings {
		levels[i] = chart.Level{Label: r.Name, Color: r.Color}
	}
	return chart.EnergyWeek("Energy, "+week.Label(now), levels, []chart.Series{
		{Name: "Mental", Color: mentalColor, Values: w.mental},
		{Name: "Physical", Color: physicalColor, Square: true, Values: w.physical},
	})
}

// sendEnergyReport sends the current week's chart. It returns false if there
// are no answers this week.
func (b *Bot) sendEnergyReport(ctx context.Context, telegramID int64) (bool, error) {
	user, err := b.store.GetOrCreateUser(telegramID, "")
	if err != nil {
		return false, fmt.Errorf("get user: %w", err)
	}
	loc, err := time.LoadLocation(user.Timezone)
	if err != nil {
		loc = time.UTC
	}
	// Not currentWeekMonday: on Sunday it already points to the next week.
	now := time.Now().In(loc)
	monday := week.Monday(now)
	checkins, err := b.store.GetCheckins(user.ID,
		monday.Format("2006-01-02"), monday.AddDate(0, 0, 6).Format("2006-01-02"))
	if err != nil {
		return false, fmt.Errorf("get check-ins: %w", err)
	}
	if len(checkins) == 0 {
		return false, nil
	}

	w := newEnergyWeek(checkins)
	png, err := energyReportChart(w, now)
	if err != nil {
		return false, fmt.Errorf("draw chart: %w", err)
	}
	if _, err := b.tg.SendPhoto(ctx, &tgbot.SendPhotoParams{
		ChatID:  telegramID,
		Photo:   &models.InputFileUpload{Filename: "energy.png", Data: bytes.NewReader(png)},
		Caption: energyReportText(w, now),
	}); err != nil {
		return false, fmt.Errorf("send photo: %w", err)
	}
	return true, nil
}

// SendWeeklyReport is the scheduled report. A week without answers is skipped.
func (b *Bot) SendWeeklyReport(ctx context.Context, telegramID int64) {
	if _, err := b.sendEnergyReport(ctx, telegramID); err != nil {
		slog.Error("send weekly report failed", "err", err)
	}
}

func (b *Bot) handleReport(ctx context.Context, tg *tgbot.Bot, update *models.Update) {
	telegramID := update.Message.From.ID
	b.setState(telegramID, stateIdle)
	sent, err := b.sendEnergyReport(ctx, telegramID)
	if sent {
		return
	}
	text := "No energy check-ins this week yet. Tap 🔋 Energy to add one."
	if err != nil {
		slog.Error("send report failed", "err", err)
		text = "⚠️ Couldn't make the report. Please try again."
	}
	tg.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   text,
	})
}
