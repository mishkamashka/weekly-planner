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

const (
	// minDaysToCompare is how many answers both periods need for a comparison.
	minDaysToCompare = 3
	// sameLevelMargin is the difference between average levels that is still
	// reported as "about the same".
	sameLevelMargin = 0.3
)

type reportPeriod struct {
	Key      string
	Name     string
	Previous string
	Days     int
	Bucket   int // days averaged into one point of the chart
	LabelGap int // a label under every LabelGap-th point
}

// The first period is the one sent on Sunday.
var reportPeriods = []reportPeriod{
	{Key: "1w", Name: "Week", Previous: "last week", Days: 7, Bucket: 1, LabelGap: 1},
	{Key: "2w", Name: "2 weeks", Previous: "the previous 2 weeks", Days: 14, Bucket: 1, LabelGap: 2},
	{Key: "1m", Name: "Month", Previous: "the previous month", Days: 30, Bucket: 1, LabelGap: 5},
	{Key: "3m", Name: "3 months", Previous: "the previous 3 months", Days: 91, Bucket: 7, LabelGap: 2},
}

// start returns the first day of the period. A week is the current Monday to
// Sunday, longer periods end today.
func (p reportPeriod) start(today time.Time) time.Time {
	if p.Days == 7 {
		return week.Monday(today)
	}
	return today.AddDate(0, 0, 1-p.Days)
}

// energyDays holds level numbers (1 = Super Tired … 5 = Great, 0 = no answer)
// for consecutive days.
type energyDays struct {
	mental, physical []int
}

func newEnergyDays(checkins []*store.EnergyCheckin, from time.Time, days int) energyDays {
	e := energyDays{mental: make([]int, days), physical: make([]int, days)}
	for _, c := range checkins {
		date, err := time.Parse("2006-01-02", c.Date)
		if err != nil {
			slog.Error("invalid check-in date", "id", c.ID, "err", err)
			continue
		}
		if i := int(date.Sub(from).Hours() / 24); i >= 0 && i < days {
			e.mental[i] = energyLevel(c.MentalRating)
			e.physical[i] = energyLevel(c.PhysicalRating)
		}
	}
	return e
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
func (e energyDays) answered() int {
	n := 0
	for d := range e.mental {
		if e.mental[d] > 0 && e.physical[d] > 0 {
			n++
		}
	}
	return n
}

// averageLevel ignores days without an answer. It returns 0 if there are none.
func averageLevel(levels []int) float64 {
	sum, n := 0, 0
	for _, l := range levels {
		if l > 0 {
			sum += l
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return float64(sum) / float64(n)
}

// mostCommonLevel returns "mostly Rested", or "mixed" if there is a tie.
func mostCommonLevel(levels []int) string {
	counts := make([]int, len(energyRatings)+1)
	for _, l := range levels {
		counts[l]++
	}
	common, tie := 1, false
	for l := 2; l < len(counts); l++ {
		switch {
		case counts[l] > counts[common]:
			common, tie = l, false
		case counts[l] == counts[common]:
			tie = true
		}
	}
	if tie {
		return "mixed"
	}
	return "mostly " + energyRatings[common-1].Name
}

// weekSummary names the days, e.g. "mostly Rested, best Thu, lowest Mon".
func weekSummary(levels []int) string {
	dayNames := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	days := make(map[int][]string)
	lowest, best := 0, 0
	for d, l := range levels {
		if l == 0 {
			continue
		}
		days[l] = append(days[l], dayNames[d])
		if lowest == 0 || l < lowest {
			lowest = l
		}
		if l > best {
			best = l
		}
	}
	if best == 0 {
		return "no answers"
	}
	if lowest == best {
		return fmt.Sprintf("%s (%s)", energyRatings[best-1].Name, strings.Join(days[best], ", "))
	}
	return fmt.Sprintf("%s, best %s, lowest %s",
		mostCommonLevel(levels), strings.Join(days[best], ", "), strings.Join(days[lowest], ", "))
}

// longSummary counts days per level, e.g.
// "mostly Rested (Great 3, Rested 12, Tired 2)".
func longSummary(levels []int) string {
	var parts []string
	for l := len(energyRatings); l >= 1; l-- {
		n := 0
		for _, v := range levels {
			if v == l {
				n++
			}
		}
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", energyRatings[l-1].Name, n))
		}
	}
	if len(parts) == 0 {
		return "no answers"
	}
	return fmt.Sprintf("%s (%s)", mostCommonLevel(levels), strings.Join(parts, ", "))
}

func compareLevels(current, previous []int) string {
	diff := averageLevel(current) - averageLevel(previous)
	switch {
	case diff > sameLevelMargin:
		return "higher ↑"
	case diff < -sameLevelMargin:
		return "lower ↓"
	default:
		return "about the same"
	}
}

func energyReportText(p reportPeriod, today time.Time, current, previous energyDays) string {
	from := p.start(today)
	summary, passed := longSummary, p.Days
	if p.Days == 7 {
		summary, passed = weekSummary, week.DayIndex(today)+1
	}
	text := fmt.Sprintf("📊 Energy, %s\n\n🧠 Mental: %s\n💪 Physical: %s\n\nAnswered %d of %d days",
		week.RangeLabel(from, from.AddDate(0, 0, p.Days-1)),
		summary(current.mental), summary(current.physical), current.answered(), passed)
	if current.answered() >= minDaysToCompare && previous.answered() >= minDaysToCompare {
		text += fmt.Sprintf("\n\nCompared to %s:\n🧠 %s\n💪 %s", p.Previous,
			compareLevels(current.mental, previous.mental), compareLevels(current.physical, previous.physical))
	}
	return text
}

func energyReportChart(p reportPeriod, today time.Time, current energyDays) ([]byte, error) {
	levels := make([]chart.Level, len(energyRatings))
	for i, r := range energyRatings {
		levels[i] = chart.Level{Label: r.Name, Color: r.Color}
	}

	from := p.start(today)
	points := p.Days / p.Bucket
	labels := make([]string, points)
	mental, physical := make([]float64, points), make([]float64, points)
	for i := range points {
		first := i * p.Bucket
		mental[i] = averageLevel(current.mental[first : first+p.Bucket])
		physical[i] = averageLevel(current.physical[first : first+p.Bucket])
		if i%p.LabelGap == 0 {
			format := "2 Jan"
			if p.Days == 7 {
				format = "Mon"
			}
			labels[i] = from.AddDate(0, 0, first).Format(format)
		}
	}

	title := "Energy, " + week.RangeLabel(from, from.AddDate(0, 0, p.Days-1))
	if p.Bucket > 1 {
		title += ", weekly average"
	}
	return chart.Energy(title, levels, labels, []chart.Series{
		{Name: "Mental", Color: mentalColor, Values: mental},
		{Name: "Physical", Color: physicalColor, Values: physical},
	})
}

// sendEnergyReport sends the chart for the period. It returns false if the
// period has no answers.
func (b *Bot) sendEnergyReport(ctx context.Context, telegramID int64, p reportPeriod) (bool, error) {
	user, err := b.store.GetOrCreateUser(telegramID, "")
	if err != nil {
		return false, fmt.Errorf("get user: %w", err)
	}
	loc, err := time.LoadLocation(user.Timezone)
	if err != nil {
		loc = time.UTC
	}
	// Not currentWeekMonday: on Sunday it already points to the next week.
	y, m, d := time.Now().In(loc).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)

	load := func(from time.Time) (energyDays, bool, error) {
		checkins, err := b.store.GetCheckins(user.ID,
			from.Format("2006-01-02"), from.AddDate(0, 0, p.Days-1).Format("2006-01-02"))
		return newEnergyDays(checkins, from, p.Days), len(checkins) > 0, err
	}
	from := p.start(today)
	current, found, err := load(from)
	if err != nil {
		return false, fmt.Errorf("get check-ins: %w", err)
	}
	if !found {
		return false, nil
	}
	previous, _, err := load(from.AddDate(0, 0, -p.Days))
	if err != nil {
		return false, fmt.Errorf("get previous check-ins: %w", err)
	}

	png, err := energyReportChart(p, today, current)
	if err != nil {
		return false, fmt.Errorf("draw chart: %w", err)
	}
	if _, err := b.tg.SendPhoto(ctx, &tgbot.SendPhotoParams{
		ChatID:  telegramID,
		Photo:   &models.InputFileUpload{Filename: "energy.png", Data: bytes.NewReader(png)},
		Caption: energyReportText(p, today, current, previous),
	}); err != nil {
		return false, fmt.Errorf("send photo: %w", err)
	}
	return true, nil
}

// SendWeeklyReport is the scheduled report. A week without answers is skipped.
func (b *Bot) SendWeeklyReport(ctx context.Context, telegramID int64) {
	if _, err := b.sendEnergyReport(ctx, telegramID, reportPeriods[0]); err != nil {
		slog.Error("send weekly report failed", "err", err)
	}
}

func (b *Bot) handleReport(ctx context.Context, tg *tgbot.Bot, update *models.Update) {
	b.setState(update.Message.From.ID, stateIdle)
	tg.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        "📊 Which period?",
		ReplyMarkup: reportKeyboard(),
	})
}

func (b *Bot) handleReportCallback(ctx context.Context, tg *tgbot.Bot, update *models.Update) {
	defer tg.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})

	telegramID := update.CallbackQuery.From.ID
	key := strings.TrimPrefix(update.CallbackQuery.Data, "rp:")
	for _, p := range reportPeriods {
		if p.Key != key {
			continue
		}
		sent, err := b.sendEnergyReport(ctx, telegramID, p)
		if sent {
			return
		}
		text := "No energy check-ins in this period yet. Tap 🔋 Energy to add one."
		if err != nil {
			slog.Error("send report failed", "period", p.Key, "err", err)
			text = "⚠️ Couldn't make the report. Please try again."
		}
		tg.SendMessage(ctx, &tgbot.SendMessageParams{ChatID: telegramID, Text: text})
		return
	}
}
