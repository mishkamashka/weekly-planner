package bot

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

var mantras = []string{
	"What if it works out?",
	"What if everything will be great?",
	"What if you train for your goals and then actually achieve them?",
	"The real you is the version which is strong and confident",
	"What if today surprises you in the best way?",
	"What if you are closer than you think?",
	"What if it turns out to be easier than you expect?",
	"What if you already have everything you need to start?",
	"What if you let yourself enjoy it?",
	"What if you trusted yourself a little more today?",
	"What if this is exactly how progress feels?",
	"What if the next try is the one that works?",
	"You can do hard things, and you don't have to be calm for it.",
	"Your body gets stronger every time you let it rest.",
	"You don't have to feel ready to begin.",
	"Strong is something you practice, not something you wait for.",
	"You are allowed to take up space.",
	"Fear can come along, but it doesn't get to steer.",
	"Every small step counts, even the ones nobody sees.",
	"You have come a long way. Look back for a second.",
	"Breathe out. You've got this.",
	"Do what you're doing in the moment.",
	"Rest is part of the training.",
	"Be curious about today, not critical of it.",
	"The person you want to become is already in you.",
	"You can be proud of yourself before you reach the top.",
	"One bad day says nothing about where you are going.",
	"Good things are allowed to be simple.",
	"Your pace is the right pace.",
	"Confidence grows from trying, not from being sure.",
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

// randomMantra never returns the same mantra twice in a row.
func (b *Bot) randomMantra() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	m := mantras[rand.IntN(len(mantras))]
	for m == b.lastMantra && len(mantras) > 1 {
		m = mantras[rand.IntN(len(mantras))]
	}
	b.lastMantra = m
	return m
}

func (b *Bot) handleMantra(ctx context.Context, tg *tgbot.Bot, update *models.Update) {
	b.setState(update.Message.From.ID, stateIdle)
	tg.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "✨ " + b.randomMantra(),
	})
}
