package bot

import (
	"context"
	"image/color"
	"log/slog"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/mishkamashka/weekly-planner/internal/store"
)

const (
	energyMental   = "m"
	energyPhysical = "p"

	energyCancel = "en:cancel"
)

const (
	mentalQuestion   = "🧠 How is your <b>mental</b> energy today?"
	physicalQuestion = "💪 How is your <b>physical</b> energy today?"
)

type energyRating struct {
	Key   string
	Name  string
	Icon  string
	Color color.RGBA // same as in apps-script/Code.gs
}

var energyRatings = []energyRating{
	{"super_tired", "Super Tired", "🔴", color.RGBA{0xff, 0x00, 0x00, 255}},
	{"tired", "Tired", "🟠", color.RGBA{0xff, 0x99, 0x00, 255}},
	{"a_bit_tired", "A Bit Tired", "🟡", color.RGBA{0xff, 0xff, 0x00, 255}},
	{"rested", "Rested", "🟢", color.RGBA{0x00, 0xff, 0x00, 255}},
	{"great", "Great", "🔵", color.RGBA{0x00, 0xff, 0xff, 255}},
}

// EnergySheet is where completed check-ins are written.
type EnergySheet interface {
	WriteEnergy(ctx context.Context, date time.Time, mental, physical string) error
}

// SetEnergySheet enables writing check-ins to the sheet. Without it they are
// only stored in the database.
func (b *Bot) SetEnergySheet(s EnergySheet) {
	b.energySheet = s
}

func isEnergyRating(key string) bool {
	for _, r := range energyRatings {
		if r.Key == key {
			return true
		}
	}
	return false
}

type energyAnswer struct {
	Kind   string
	Date   string
	Rating string
	Mental string // the earlier mental answer, only with a physical one
}

// parseEnergyCallback parses en:m:<YYYY-MM-DD>:<rating> and
// en:p:<YYYY-MM-DD>:<rating>:<mental rating>. The mental rating is missing in
// questions sent before the cancel button existed: there it is already stored.
func parseEnergyCallback(data string) (energyAnswer, bool) {
	parts := strings.Split(data, ":")
	if len(parts) < 4 || parts[0] != "en" {
		return energyAnswer{}, false
	}
	a := energyAnswer{Kind: parts[1], Date: parts[2], Rating: parts[3]}
	switch {
	case a.Kind == energyMental && len(parts) == 4:
	case a.Kind == energyPhysical && len(parts) == 4:
	case a.Kind == energyPhysical && len(parts) == 5 && isEnergyRating(parts[4]):
		a.Mental = parts[4]
	default:
		return energyAnswer{}, false
	}
	if _, err := time.Parse("2006-01-02", a.Date); err != nil {
		return energyAnswer{}, false
	}
	return a, isEnergyRating(a.Rating)
}

// SendDailyEnergyPrompt starts today's check-in unless it is already completed.
func (b *Bot) SendDailyEnergyPrompt(ctx context.Context, telegramID int64) {
	user, err := b.store.GetOrCreateUser(telegramID, "")
	if err != nil {
		slog.Error("getOrCreateUser failed in SendDailyEnergyPrompt", "err", err)
		return
	}
	completed, err := b.isCheckinCompleted(user.ID, userToday(user))
	if err != nil {
		// Ask anyway: an extra question is better than a missed day.
		slog.Error("isCheckinCompleted failed", "err", err)
	}
	if completed {
		return
	}
	b.SendEnergyPrompt(ctx, telegramID)
}

func (b *Bot) isCheckinCompleted(userID int64, date string) (bool, error) {
	checkins, err := b.store.GetCheckins(userID, date, date)
	if err != nil || len(checkins) == 0 {
		return false, err
	}
	return checkins[0].MentalRating != "" && checkins[0].PhysicalRating != "", nil
}

// userToday returns today's date in the user's timezone.
func userToday(user *store.User) string {
	loc, err := time.LoadLocation(user.Timezone)
	if err != nil {
		loc = time.UTC
	}
	return time.Now().In(loc).Format("2006-01-02")
}

// SendEnergyPrompt starts today's check-in with the mental energy question.
func (b *Bot) SendEnergyPrompt(ctx context.Context, telegramID int64) {
	user, err := b.store.GetOrCreateUser(telegramID, "")
	if err != nil {
		slog.Error("getOrCreateUser failed in SendEnergyPrompt", "err", err)
		return
	}
	date := userToday(user)
	if _, err := b.tg.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:      telegramID,
		Text:        mentalQuestion,
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: mentalKeyboard(date),
	}); err != nil {
		slog.Error("send energy prompt failed", "err", err)
	}
}

// handleEnergy starts a check-in on demand. Answering again on the same day
// replaces the earlier answer.
func (b *Bot) handleEnergy(ctx context.Context, tg *tgbot.Bot, update *models.Update) {
	b.setState(update.Message.From.ID, stateIdle)
	b.SendEnergyPrompt(ctx, update.Message.From.ID)
}

func (b *Bot) handleEnergyCallback(ctx context.Context, tg *tgbot.Bot, update *models.Update) {
	defer tg.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})

	msg := update.CallbackQuery.Message.Message
	if msg == nil {
		return
	}
	if update.CallbackQuery.Data == energyCancel {
		tg.EditMessageText(ctx, &tgbot.EditMessageTextParams{
			ChatID:    msg.Chat.ID,
			MessageID: msg.ID,
			Text:      "Energy check-in cancelled.",
		})
		return
	}
	answer, ok := parseEnergyCallback(update.CallbackQuery.Data)
	if !ok {
		return
	}

	// The mental answer travels in the next buttons and is stored together with
	// the physical one, so cancelling leaves the day as it was.
	if answer.Kind == energyMental {
		tg.EditMessageText(ctx, &tgbot.EditMessageTextParams{
			ChatID:      msg.Chat.ID,
			MessageID:   msg.ID,
			Text:        physicalQuestion,
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: physicalKeyboard(answer.Date, answer.Rating),
		})
		return
	}

	user, err := b.store.GetOrCreateUser(update.CallbackQuery.From.ID, "")
	if err != nil {
		slog.Error("getOrCreateUser failed", "err", err)
		return
	}
	if answer.Mental != "" {
		if err := b.store.SetMentalRating(user.ID, answer.Date, answer.Mental); err != nil {
			slog.Error("setMentalRating failed", "err", err)
			return
		}
	}
	if err := b.store.SetPhysicalRating(user.ID, answer.Date, answer.Rating); err != nil {
		slog.Error("setPhysicalRating failed", "err", err)
		return
	}
	tg.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:    msg.Chat.ID,
		MessageID: msg.ID,
		Text:      "✅ Energy check-in saved.",
	})
	go b.SyncEnergy(context.Background())
}

// SyncEnergy writes completed check-ins that are not in the sheet yet. Failed
// ones stay in the database for the next call.
func (b *Bot) SyncEnergy(ctx context.Context) {
	if b.energySheet == nil {
		return
	}
	b.energySyncMu.Lock()
	defer b.energySyncMu.Unlock()

	checkins, err := b.store.GetUnsyncedCheckins()
	if err != nil {
		slog.Error("getUnsyncedCheckins failed", "err", err)
		return
	}
	for _, c := range checkins {
		date, err := time.Parse("2006-01-02", c.Date)
		if err != nil {
			slog.Error("invalid check-in date", "id", c.ID, "err", err)
			continue
		}
		if err := b.energySheet.WriteEnergy(ctx, date, c.MentalRating, c.PhysicalRating); err != nil {
			slog.Error("write energy to sheet failed, will retry", "date", c.Date, "err", err)
			return
		}
		if err := b.store.MarkCheckinSynced(c); err != nil {
			slog.Error("markCheckinSynced failed", "err", err)
		}
	}
}

func (b *Bot) saveEnergyTime(ctx context.Context, tg *tgbot.Bot, chatID, telegramID int64, t string) {
	t, ok := parseReminderTime(t)
	if !ok {
		tg.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID:    chatID,
			Text:      "Invalid format. Send time as <code>HH:MM</code>, e.g. <code>21:00</code>, or <code>off</code>.",
			ParseMode: models.ParseModeHTML,
		})
		b.setState(telegramID, stateSettingEnergyTime)
		return
	}
	user, err := b.store.GetOrCreateUser(telegramID, "")
	if err != nil {
		slog.Error("getOrCreateUser failed", "err", err)
		return
	}
	if err := b.store.UpdateEnergyTime(user.ID, t); err != nil {
		slog.Error("updateEnergyTime failed", "err", err)
		return
	}
	if b.sched != nil {
		b.sched.ReloadUser(user.ID)
	}
	tg.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:    chatID,
		Text:      reminderSetText("Energy check-in", t),
		ParseMode: models.ParseModeHTML,
	})
}
