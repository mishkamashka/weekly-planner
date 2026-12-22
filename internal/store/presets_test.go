package store

import (
	"testing"
	"time"
)

func TestDeletePresetWithAssignments(t *testing.T) {
	s, u := newTestStore(t)
	for _, day := range []int{1, 3} {
		if _, err := s.AddPreset(u.ID, "Training", day); err != nil {
			t.Fatal(err)
		}
	}
	pastWeek := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	if n, err := s.ApplyPresetsForWeek(u.ID, pastWeek); err != nil || n != 2 {
		t.Fatalf("applied %d presets, err %v", n, err)
	}
	presets, err := s.GetPresets(u.ID)
	must(t, err)

	must(t, s.DeletePreset(presets[0].ID))

	presets, err = s.GetPresets(u.ID)
	must(t, err)
	if len(presets) != 0 {
		t.Fatalf("%d presets left after delete", len(presets))
	}
	if n, err := s.ApplyPresetsForWeek(u.ID, pastWeek.AddDate(0, 0, 7)); err != nil || n != 0 {
		t.Fatalf("deleted preset applied %d times, err %v", n, err)
	}

	// Past tasks stay in history and don't fall into the backlog.
	must(t, s.RestoreOverdueTasks(u.ID))
	var assigned int
	must(t, s.db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE status = 'assigned'`).Scan(&assigned))
	if assigned != 2 {
		t.Fatalf("%d past tasks still assigned, want 2", assigned)
	}

	// The same title can be added again.
	if _, err := s.AddPreset(u.ID, "Training", 1); err != nil {
		t.Fatal(err)
	}
	presets, err = s.GetPresets(u.ID)
	must(t, err)
	if len(presets) != 1 {
		t.Fatalf("got %d presets after adding again, want 1", len(presets))
	}
}
