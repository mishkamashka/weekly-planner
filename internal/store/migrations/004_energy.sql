-- +goose Up
ALTER TABLE users ADD COLUMN energy_time TEXT NOT NULL DEFAULT '';

CREATE TABLE energy_checkins (
    id              INTEGER PRIMARY KEY,
    user_id         INTEGER NOT NULL REFERENCES users(id),
    checkin_date    TEXT NOT NULL,
    mental_rating   TEXT NOT NULL DEFAULT '',
    physical_rating TEXT NOT NULL DEFAULT '',
    sheet_synced    BOOLEAN NOT NULL DEFAULT 0,
    created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, checkin_date)
);

-- +goose Down
DROP TABLE energy_checkins;
ALTER TABLE users DROP COLUMN energy_time;
