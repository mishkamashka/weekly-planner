# weekly-planner

Personal Telegram bot for weekly task planning.

## Configuration

Environment variables (set in `/etc/weekly-planner/env` on server, or `.env` locally):

```
BOT_TOKEN=<telegram bot token>
OWNER_TELEGRAM_ID=<your telegram user id>
DATABASE_PATH=bot.db       # optional, default: bot.db
ENERGY_SHEET_URL=<web app url ending in /exec>   # optional, energy check-ins stay in the DB without it
ENERGY_SHEET_TOKEN=<same value as ENERGY_TOKEN in the script>
```

## Energy check-in

The bot asks for mental and physical energy once a day and colors the day in the "energy check-in" tab of the "weekly check-ins" sheet. Set the time in ⚙️ Settings, send `off` to stop. 🔋 Energy or `/energy` starts a check-in at any time; once both answers are in, the bot does not ask again that day. ✖️ Cancel closes the check-in without saving anything.

On Sunday the bot sends a chart of the week. 📊 Report or `/report` offers a week, 2 weeks, a month or 3 months. Each report is compared with the period before it once both have at least 3 answered days.

The sheet side is an Apps Script shared with the weekly review form. `apps-script/Code.gs` is a copy, changes have to be pasted by hand:

1. Sheet → Extensions → Apps Script, replace the code with `apps-script/Code.gs`.
2. Project Settings → Script Properties: add `ENERGY_TOKEN` with a long random value.
3. Deploy → Manage deployments → Edit → New version → Deploy. Don't create a new deployment: the URL would change.

## Make commands

| Command | Description |
|---------|-------------|
| `make run` | Run locally in sandbox mode (no token or DB needed) |
| `make build` | Compile binary for current OS → `bin/bot` |
| `make build-linux` | Cross-compile for Linux amd64 → `bin/bot-linux` |
| `make backup SERVER=opc@<ip>` | Back up the server DB next to the original |
| `make deploy SERVER=opc@<ip>` | Build, upload binary + service file, reload and restart |
| `make tidy` | Tidy Go modules |
| `make clean` | Remove `bin/` |

Deploy example:
```sh
make deploy SERVER=opc@143.47.97.133
```

## Server layout (Oracle Cloud AMD Micro, OL9, Ashburn)

SSH: `ssh opc@143.47.97.133`

| Path | What |
|------|------|
| `/usr/local/bin/weekly-planner-bot` | binary |
| `/etc/systemd/system/weekly-planner.service` | systemd unit |
| `/etc/weekly-planner/env` | env config (BOT_TOKEN etc.) |
| `/var/lib/weekly-planner/bot.db` | SQLite database |
| `/var/lib/weekly-planner/bot.db-shm` | SQLite shared memory (WAL mode) |
| `/var/lib/weekly-planner/bot.db-wal` | SQLite WAL file |

## Service management

```sh
sudo systemctl status weekly-planner
sudo systemctl restart weekly-planner
sudo journalctl -u weekly-planner -f
```

## DB backup before touching anything

```sh
make backup SERVER=opc@143.47.97.133
```

Don't use plain `cp bot.db`: recent writes may still be in `bot.db-wal`. The copy is saved as `bot.db.bak-<date>` in the same folder.

To restore, stop the service, remove `bot.db-wal` and `bot.db-shm`, copy the backup over `bot.db`, start the service.
