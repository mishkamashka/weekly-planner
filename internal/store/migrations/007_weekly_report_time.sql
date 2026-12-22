-- +goose Up
-- The Sunday reminder became the weekly energy report, on by default.
UPDATE users SET sunday_time = '20:00' WHERE sunday_time = '';

-- +goose Down
UPDATE users SET sunday_time = '' WHERE sunday_time = '20:00';
