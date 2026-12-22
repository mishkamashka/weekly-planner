package store

import (
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) (*Store, *User) {
	t.Helper()
	s, err := New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Close() })
	u, err := s.GetOrCreateUser(1, "")
	if err != nil {
		t.Fatal(err)
	}
	return s, u
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func unsynced(t *testing.T, s *Store) []*EnergyCheckin {
	t.Helper()
	got, err := s.GetUnsyncedCheckins()
	must(t, err)
	return got
}

func TestCheckinIsReadyOnlyWithBothRatings(t *testing.T) {
	s, u := newTestStore(t)
	must(t, s.SetMentalRating(u.ID, "2026-12-22", "tired"))
	if got := unsynced(t, s); len(got) != 0 {
		t.Fatalf("half-answered check-in returned: %+v", got[0])
	}
	must(t, s.SetPhysicalRating(u.ID, "2026-12-22", "great"))
	got := unsynced(t, s)
	if len(got) != 1 || got[0].Date != "2026-12-22" || got[0].MentalRating != "tired" || got[0].PhysicalRating != "great" {
		t.Fatalf("unexpected check-ins: %+v", got)
	}
}

func TestMarkSyncedKeepsNewerAnswer(t *testing.T) {
	s, u := newTestStore(t)
	must(t, s.SetMentalRating(u.ID, "2026-12-22", "tired"))
	must(t, s.SetPhysicalRating(u.ID, "2026-12-22", "great"))
	sent := unsynced(t, s)[0]

	must(t, s.SetPhysicalRating(u.ID, "2026-12-22", "rested"))
	must(t, s.MarkCheckinSynced(sent))
	got := unsynced(t, s)
	if len(got) != 1 || got[0].PhysicalRating != "rested" {
		t.Fatalf("newer answer was lost: %+v", got)
	}

	must(t, s.MarkCheckinSynced(got[0]))
	if got := unsynced(t, s); len(got) != 0 {
		t.Fatal("check-in still unsynced")
	}
}

func TestEnergyTimeIsOffByDefault(t *testing.T) {
	s, u := newTestStore(t)
	if u.EnergyTime != "" {
		t.Fatalf("energy time = %q, want empty", u.EnergyTime)
	}
	must(t, s.UpdateEnergyTime(u.ID, "21:00"))
	u, err := s.GetUserByID(u.ID)
	must(t, err)
	if u.EnergyTime != "21:00" {
		t.Fatalf("energy time = %q", u.EnergyTime)
	}
}

func TestGetCheckinsIncludesBothEnds(t *testing.T) {
	s, u := newTestStore(t)
	for _, date := range []string{"2026-12-20", "2026-12-21", "2026-12-27", "2026-12-28"} {
		must(t, s.SetMentalRating(u.ID, date, "tired"))
	}
	got, err := s.GetCheckins(u.ID, "2026-12-21", "2026-12-27")
	must(t, err)
	if len(got) != 2 || got[0].Date != "2026-12-21" || got[1].Date != "2026-12-27" {
		t.Fatalf("got %d check-ins, want Monday and Sunday", len(got))
	}
}
