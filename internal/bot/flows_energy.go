package bot

import (
	"context"
	"image/color"
	"log/slog"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const (
	energyMental   = "m"
	energyPhysical = "p"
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

// parseEnergyCallback parses en:<m|p>:<YYYY-MM-DD>:<rating>.
func parseEnergyCallback(data string) (kind, date, rating string, ok bool) {
	parts := strings.Split(data, ":")
	if len(parts) != 4 || parts[0] != "en" {
		return "", "", "", false
	}
	kind, date, rating = parts[1], parts[2], parts[3]
	if kind != energyMental && kind != energyPhysical {
		return "", "", "", false
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return "", "", "", false
	}
	return kind, date, rating, isEnergyRating(rating)
}

// SendEnergyPrompt starts today's check-in with the mental energy question.
func (b *Bot) SendEnergyPrompt(ctx context.Context, telegramID int64) {
	user, err := b.store.GetOrCreateUser(telegramID, "")
	if err != nil {
		slog.Error("getOrCreateUser failed in SendEnergyPrompt", "err", err)
		return
	}
	loc, err := time.LoadLocation(user.Timezone)
	if err != nil {
		loc = time.UTC
	}
	date := time.Now().In(loc).Format("2006-01-02")
	if _, err := b.tg.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:      telegramID,
		Text:        mentalQuestion,
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: energyKeyboard(energyMental, date),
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

	kind, date, rating, ok := parseEnergyCallback(update.CallbackQuery.Data)
	msg := update.CallbackQuery.Message.Message
	if !ok || msg == nil {
		return
	}
	user, err := b.store.GetOrCreateUser(update.CallbackQuery.From.ID, "")
	if err != nil {
		slog.Error("getOrCreateUser failed", "err", err)
		return
	}

	if kind == energyMental {
		if err := b.store.SetMentalRating(user.ID, date, rating); err != nil {
			slog.Error("setMentalRating failed", "err", err)
			return
		}
		tg.EditMessageText(ctx, &tgbot.EditMessageTextParams{
			ChatID:      msg.Chat.ID,
			MessageID:   msg.ID,
			Text:        physicalQuestion,
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: energyKeyboard(energyPhysical, date),
		})
		return
	}

	if err := b.store.SetPhysicalRating(user.ID, date, rating); err != nil {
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
