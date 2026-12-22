-- +goose Up
-- Assignments reference presets, so a used preset can't be removed.
ALTER TABLE presets ADD COLUMN deleted BOOLEAN NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE presets DROP COLUMN deleted;
