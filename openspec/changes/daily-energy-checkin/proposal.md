## Why

The bot has no way to track how you're actually feeling day to day. A daily energy check-in gives a lightweight, low-friction way to log mental and physical energy separately, building a longitudinal record in a spreadsheet you can eyeball or chart later.

## What Changes

- New daily scheduled ping (own time, configurable per user, off until set) that asks the user to rate **today's mental energy** and then **today's physical energy**.
- Each rating is a 5-option inline-keyboard choice: Super Tired, Tired, A Bit Tired, Rested, Great.
- After both ratings the day is filled with a background color in the existing "weekly check-ins" Google Sheet:
  - One tab, "energy check-in", with two Mon–Sun blocks side by side: mental on the left, physical on the right. Rows are calendar weeks labeled with month and year (e.g. "2–8 Mar 2026").
  - 5-step scale red → orange → yellow → green → cyan, the same colors as the "training" tab.
- Writes go through the Google Apps Script Web App already bound to that sheet, protected by a shared token. No Google Cloud project or service account.
- Unanswered check-ins are dropped: no backfill, no nagging.
- Settings gain an energy check-in time that can also be switched off.

## Capabilities

### New Capabilities
- `energy-checkin`: daily scheduled prompt for mental/physical energy rating, stored locally and mirrored to a Google Sheet as color-coded cells.

### Modified Capabilities
(none)

## Impact

- **New code**: `internal/sheets/` (Apps Script client), `internal/bot/flows_energy.go`, `internal/store/energy.go`, a scheduler job; `apps-script/Code.gs` (copy of the sheet's script).
- **DB migration**: `users.energy_time`, new `energy_checkins` table.
- **Config**: `ENERGY_SHEET_URL` and `ENERGY_SHEET_TOKEN`.
- **Manual setup**: paste the updated script, set the `ENERGY_TOKEN` script property, publish a new version of the existing deployment.
- The weekly review form uses the same Web App URL and must keep working unchanged.
