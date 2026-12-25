## 1. Data and config

- [x] 1.1 Migration: `users.energy_time` (empty = off) and `energy_checkins`
- [x] 1.2 `internal/store/energy.go`: save a rating, list unsynced complete check-ins, mark synced; unit tests
- [x] 1.3 `ENERGY_SHEET_URL` and `ENERGY_SHEET_TOKEN` in config and README

## 2. Google Sheet

- [x] 2.1 `apps-script/Code.gs`: energy branch in `doPost` with token check; weekly review behavior unchanged
- [x] 2.2 `internal/sheets/`: client and week labels; unit tests for month and year boundaries, redirects and errors

## 3. Bot

- [x] 3.1 `internal/bot/flows_energy.go`: two questions, confirmation, sync with retry; unit tests
- [x] 3.2 Scheduler: daily prompt when `energy_time` is set, sync at startup and every 10 minutes
- [x] 3.3 Settings: show, change and switch off the energy check-in time
- [x] 3.4 Start a check-in on demand: 🔋 Energy button and `/energy`
- [x] 3.5 Allow `off` for the morning and Sunday reminders; presets are still applied on Sunday
- [x] 3.6 Skip the daily prompt when today's check-in is already completed
- [x] 3.7 Cancel button on both questions

## 4. Rollout

- [ ] 4.1 Owner pastes the script, sets `ENERGY_TOKEN`, publishes a new version of the existing deployment
- [ ] 4.2 Verify a real write to the "energy check-in" tab and that the weekly review form still saves
- [ ] 4.3 Back up the server DB, set env vars, deploy, answer a check-in end to end
