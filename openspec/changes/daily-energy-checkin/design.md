## Context

The bot registers per-user cron entries in `internal/scheduler/scheduler.go` and edits times through the settings flow in `internal/bot/handlers.go`. The "weekly check-ins" sheet already has an Apps Script Web App (`doPost`/`doGet`) used by the weekly review form. See proposal.md for motivation and specs/energy-checkin/spec.md for behavior.

## Goals / Non-Goals

**Goals:**
- Reuse the existing cron and settings patterns.
- Never lose an answer because Google is unavailable.
- Make writes idempotent: writing a day again overwrites its two cells.

**Non-Goals:**
- No in-bot charts or stats, no import of past data, no per-user spreadsheets.

## Decisions

### Apps Script instead of a service account
The sheet belongs to a personal Google account and already has a deployed script, so a branch in its `doPost` needs no Google Cloud project, key file or Sheets API dependency. Apps Script can set cell backgrounds. Alternative considered: Sheets API v4 with a service account; rejected as more setup and code for the same result.

### Token
The Web App must be open to "Anyone" for the bot to reach it, so energy requests carry a token compared with the `ENERGY_TOKEN` script property. The token is never in the code. Requests without `type: "energy"` follow the old weekly review path, which stays as it was.

### Week label and column are computed in the bot
The bot sends `{type, token, week, day, mental, physical}`. The script only finds or appends the week's row and fills two cells. Changing the script needs a manual redeploy, so logic lives in Go where it is tested.

### Labels include month and year
Bare day ranges repeat: 2–8 Feb and 2–8 Mar 2026 would both be "2-8" and share a row. Labels are "2–8 Mar 2026", "30 Mar – 5 Apr 2026" or "28 Dec 2026 – 3 Jan 2027". Cells are written as plain text, because Sheets turned "27-2" in the training tab into a date.

### Local table first, then sync
`energy_checkins` holds one row per user and date with both ratings and `sheet_synced`. Both answers are saved before anything is sent. Rows with both ratings and `sheet_synced = 0` are sent right after the second answer, at startup and every 10 minutes. Without a configured URL they wait in the table.

`checkin_date` is TEXT: the SQLite driver converts DATE columns to timestamps.

### Date in callback data
Buttons use `en:m:<YYYY-MM-DD>:<rating>` and `en:p:<YYYY-MM-DD>:<rating>:<mental rating>`, so a tap after midnight counts for the day that was asked about, and no in-memory state is lost on restart. The mental answer is stored together with the physical one, so cancelling needs no rollback.

## Risks / Trade-offs

- **Script edits need a redeploy** → publish a new version of the existing deployment; a new deployment would change the URL the review form uses.
- **Weekly review endpoint stays without a token** → existing behavior, out of scope.
- **Parallel writes could add a week twice** → a script lock in Apps Script and a mutex around the bot's sync.
