package bot

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/mishkamashka/weekly-planner/internal/store"
)

type fakeSheet struct {
	err    error
	writes []string
}

func (f *fakeSheet) WriteEnergy(_ context.Context, date time.Time, mental, physical string) error {
	if f.err != nil {
		return f.err
	}
	f.writes = append(f.writes, date.Format("2006-01-02")+" "+mental+" "+physical)
	return nil
}

func TestSyncEnergyRetriesAfterFailure(t *testing.T) {
	db, err := store.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	user, err := db.GetOrCreateUser(1, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetMentalRating(user.ID, "2026-12-22", "tired"); err != nil {
		t.Fatal(err)
	}
	if err := db.SetPhysicalRating(user.ID, "2026-12-22", "great"); err != nil {
		t.Fatal(err)
	}

	sheet := &fakeSheet{err: errors.New("google is down")}
	b := &Bot{store: db, energySheet: sheet}
	b.SyncEnergy(context.Background())

	sheet.err = nil
	b.SyncEnergy(context.Background())
	b.SyncEnergy(context.Background())
	if len(sheet.writes) != 1 || sheet.writes[0] != "2026-12-22 tired great" {
		t.Fatalf("writes = %v, want exactly one", sheet.writes)
	}
}

// countingClient answers every Telegram request with a sent message.
type countingClient struct{ requests int }

func (c *countingClient) Do(*http.Request) (*http.Response, error) {
	c.requests++
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"ok":true,"result":{"message_id":1}}`)),
	}, nil
}

func TestDailyEnergyPromptSkipsCompletedCheckin(t *testing.T) {
	db, err := store.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	user, err := db.GetOrCreateUser(1, "")
	if err != nil {
		t.Fatal(err)
	}
	client := &countingClient{}
	tg, err := tgbot.New("1:test", tgbot.WithSkipGetMe(), tgbot.WithHTTPClient(time.Second, client))
	if err != nil {
		t.Fatal(err)
	}
	b := &Bot{store: db, tg: tg}
	today := userToday(user)
	earlier := time.Now().AddDate(0, 0, -2).Format("2006-01-02")

	expect := func(step string, want int) {
		t.Helper()
		client.requests = 0
		b.SendDailyEnergyPrompt(context.Background(), 1)
		if client.requests != want {
			t.Errorf("%s: sent %d messages, want %d", step, client.requests, want)
		}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	must(db.SetMentalRating(user.ID, earlier, "tired"))
	must(db.SetPhysicalRating(user.ID, earlier, "tired"))
	expect("only an earlier day completed", 1)
	must(db.SetMentalRating(user.ID, today, "tired"))
	expect("one answer today", 1)
	must(db.SetPhysicalRating(user.ID, today, "great"))
	expect("both answers today", 0)

	client.requests = 0
	b.SendEnergyPrompt(context.Background(), 1)
	if client.requests != 1 {
		t.Errorf("on demand: sent %d messages, want 1", client.requests)
	}
}

func TestEnergyKeyboardCallbacksParse(t *testing.T) {
	rows := physicalKeyboard("2026-12-22", "super_tired").InlineKeyboard
	if len(rows) != 6 || rows[5][0].CallbackData != energyCancel {
		t.Fatalf("got %d rows, want 5 options and cancel", len(rows))
	}
	for i, row := range rows[:5] {
		data := row[0].CallbackData
		want := energyAnswer{energyPhysical, "2026-12-22", energyRatings[i].Key, "super_tired"}
		if got, ok := parseEnergyCallback(data); !ok || len(data) > 64 || got != want {
			t.Errorf("bad callback %q", data)
		}
	}
	if _, ok := parseEnergyCallback(mentalKeyboard("2026-12-22").InlineKeyboard[0][0].CallbackData); !ok {
		t.Error("mental callback rejected")
	}
}

func TestParseEnergyCallbackRejectsInvalid(t *testing.T) {
	for _, data := range []string{
		energyCancel, "en:m:2026-12-22", "en:x:2026-12-22:tired", "en:m:nope:tired", "en:m:2026-12-22:bored",
		"en:p:2026-12-22:tired:bored", "en:m:2026-12-22:tired:tired",
	} {
		if _, ok := parseEnergyCallback(data); ok {
			t.Errorf("accepted %q", data)
		}
	}
}

func TestCancelKeepsEarlierAnswers(t *testing.T) {
	db, err := store.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	user, err := db.GetOrCreateUser(1, "")
	if err != nil {
		t.Fatal(err)
	}
	client := &countingClient{}
	tg, err := tgbot.New("1:test", tgbot.WithSkipGetMe(), tgbot.WithHTTPClient(time.Second, client))
	if err != nil {
		t.Fatal(err)
	}
	b := &Bot{store: db, tg: tg}

	const date = "2026-12-22"
	tap := func(data string) {
		b.handleEnergyCallback(context.Background(), tg, &models.Update{CallbackQuery: &models.CallbackQuery{
			ID: "1", From: models.User{ID: 1}, Data: data,
			Message: models.MaybeInaccessibleMessage{Message: &models.Message{ID: 1, Chat: models.Chat{ID: 1}}},
		}})
	}
	expect := func(step, want string) {
		t.Helper()
		checkins, err := db.GetCheckins(user.ID, date, date)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if len(checkins) > 0 {
			got = checkins[0].MentalRating + " " + checkins[0].PhysicalRating
		}
		if got != want {
			t.Errorf("%s: stored %q, want %q", step, got, want)
		}
	}

	tap(mentalKeyboard(date).InlineKeyboard[1][0].CallbackData)
	tap(energyCancel)
	expect("cancelled first check-in", "")

	tap(physicalKeyboard(date, "tired").InlineKeyboard[4][0].CallbackData)
	expect("completed", "tired great")

	tap(mentalKeyboard(date).InlineKeyboard[0][0].CallbackData)
	client.requests = 0
	tap(energyCancel)
	expect("cancelled second check-in", "tired great")
	if client.requests != 2 {
		t.Errorf("cancel made %d requests, want an edit and a callback answer", client.requests)
	}

	tap("en:p:" + date + ":rested") // a question sent before the cancel button existed
	expect("old physical button", "tired rested")
}
