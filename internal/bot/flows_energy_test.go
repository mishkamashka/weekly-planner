package bot

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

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

func TestEnergyKeyboardCallbacksParse(t *testing.T) {
	rows := energyKeyboard(energyPhysical, "2026-12-22").InlineKeyboard
	if len(rows) != 5 {
		t.Fatalf("got %d options, want 5", len(rows))
	}
	for i, row := range rows {
		data := row[0].CallbackData
		kind, date, rating, ok := parseEnergyCallback(data)
		if !ok || len(data) > 64 || kind != energyPhysical || date != "2026-12-22" || rating != energyRatings[i].Key {
			t.Errorf("bad callback %q", data)
		}
	}
}

func TestParseEnergyCallbackRejectsInvalid(t *testing.T) {
	for _, data := range []string{"en:m:2026-12-22", "en:x:2026-12-22:tired", "en:m:nope:tired", "en:m:2026-12-22:bored"} {
		if _, _, _, ok := parseEnergyCallback(data); ok {
			t.Errorf("accepted %q", data)
		}
	}
}
