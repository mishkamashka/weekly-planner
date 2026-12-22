-- +goose Up
-- An empty reminder time means the reminder is off. The Sunday ping was
-- disabled in code before it became a setting, so keep it off.
UPDATE users SET sunday_time = '';

-- +goose Down
UPDATE users SET sunday_time = '18:00' WHERE sunday_time = '';
UPDATE users SET morning_time = '08:00' WHERE morning_time = '';
