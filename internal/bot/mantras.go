package bot

import (
	"context"
	"log/slog"
	"time"

	tgbot "github.com/go-telegram/bot"
)

var mantras = []string{
	"What if it works out?",
	"What if everything will be great?",
	"What if you train for your goals and then actually achieve them?",
	"The real you is the version which is strong and confident",
}

// mantraForDate walks through the list one entry per calendar day,
// so nothing repeats until every mantra has been shown.
func mantraForDate(t time.Time) string {
	date := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	days := int(date.Unix() / 86400)
	return mantras[days%len(mantras)]
}

// SendMantra sends the mantra of the day. The day of week is unused; it keeps
// the signature interchangeable with SendDayView as a morning message.
func (b *Bot) SendMantra(ctx context.Context, telegramID int64, _ int) {
	if _, err := b.tg.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID: telegramID,
		Text:   "✨ " + mantraForDate(time.Now()),
	}); err != nil {
		slog.Error("send mantra failed", "err", err)
	}
}
