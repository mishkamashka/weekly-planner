package scheduler

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/mishkamashka/weekly-planner/internal/store"
)

// runJobs registers the user and fires every job once.
func runJobs(t *testing.T, morning, sunday, energy string) (sent map[string]int, presetsApplied bool) {
	t.Helper()
	db, err := store.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	u, err := db.GetOrCreateUser(1, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddPreset(u.ID, "Training", 1); err != nil {
		t.Fatal(err)
	}
	u.MorningTime, u.SundayTime, u.EnergyTime = morning, sunday, energy

	sent = make(map[string]int)
	s := New(db,
		func(context.Context, int64, string) { sent["sunday"]++ },
		func(context.Context, int64, int) { sent["morning"]++ },
		func(context.Context, int64) { sent["energy"]++ },
		func(context.Context) {},
	)
	if err := s.registerUser(u); err != nil {
		t.Fatal(err)
	}
	if got := len(s.entries[u.ID]); got != len(s.cron.Entries()) {
		t.Fatalf("tracked %d of %d jobs", got, len(s.cron.Entries()))
	}
	for _, e := range s.cron.Entries() {
		e.Job.Run()
	}
	tasks, err := db.GetDayTasks(u.ID, nextWeekMonday(), 1)
	if err != nil {
		t.Fatal(err)
	}
	return sent, len(tasks) == 1
}

func TestRemindersOff(t *testing.T) {
	sent, presets := runJobs(t, "", "", "")
	if len(sent) != 0 {
		t.Errorf("messages sent while off: %v", sent)
	}
	if !presets {
		t.Error("presets were not applied with the Sunday ping off")
	}
}

func TestRemindersOn(t *testing.T) {
	sent, presets := runJobs(t, "08:00", "18:00", "21:00")
	if sent["morning"] != 1 || sent["sunday"] != 1 || sent["energy"] != 1 {
		t.Errorf("sent = %v, want one of each", sent)
	}
	if !presets {
		t.Error("presets were not applied")
	}
}
