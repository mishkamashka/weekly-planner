package store

// EnergyCheckin is one day's answers. A rating is empty until answered.
type EnergyCheckin struct {
	ID             int64
	Date           string // YYYY-MM-DD in the user's timezone
	MentalRating   string
	PhysicalRating string
}

func (s *Store) SetMentalRating(userID int64, date, rating string) error {
	_, err := s.db.Exec(
		`INSERT INTO energy_checkins (user_id, checkin_date, mental_rating) VALUES (?, ?, ?)
		 ON CONFLICT (user_id, checkin_date)
		 DO UPDATE SET mental_rating = excluded.mental_rating, sheet_synced = 0`,
		userID, date, rating,
	)
	return err
}

func (s *Store) SetPhysicalRating(userID int64, date, rating string) error {
	_, err := s.db.Exec(
		`INSERT INTO energy_checkins (user_id, checkin_date, physical_rating) VALUES (?, ?, ?)
		 ON CONFLICT (user_id, checkin_date)
		 DO UPDATE SET physical_rating = excluded.physical_rating, sheet_synced = 0`,
		userID, date, rating,
	)
	return err
}

// GetUnsyncedCheckins returns fully answered check-ins that are not in the
// sheet yet, oldest first.
func (s *Store) GetUnsyncedCheckins() ([]*EnergyCheckin, error) {
	return s.queryCheckins(
		`WHERE sheet_synced = 0 AND mental_rating != '' AND physical_rating != ''
		 ORDER BY checkin_date`,
	)
}

func (s *Store) queryCheckins(where string, args ...any) ([]*EnergyCheckin, error) {
	rows, err := s.db.Query(
		`SELECT id, checkin_date, mental_rating, physical_rating FROM energy_checkins `+where,
		args...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var checkins []*EnergyCheckin
	for rows.Next() {
		c := &EnergyCheckin{}
		if err := rows.Scan(&c.ID, &c.Date, &c.MentalRating, &c.PhysicalRating); err != nil {
			return nil, err
		}
		checkins = append(checkins, c)
	}
	return checkins, rows.Err()
}

// GetCheckins returns the user's check-ins between two dates, inclusive.
func (s *Store) GetCheckins(userID int64, from, to string) ([]*EnergyCheckin, error) {
	return s.queryCheckins(
		`WHERE user_id = ? AND checkin_date BETWEEN ? AND ? ORDER BY checkin_date`,
		userID, from, to,
	)
}

// MarkCheckinSynced does nothing if the ratings changed after c was read, so
// the newer answer is still sent.
func (s *Store) MarkCheckinSynced(c *EnergyCheckin) error {
	_, err := s.db.Exec(
		`UPDATE energy_checkins SET sheet_synced = 1
		 WHERE id = ? AND mental_rating = ? AND physical_rating = ?`,
		c.ID, c.MentalRating, c.PhysicalRating,
	)
	return err
}
