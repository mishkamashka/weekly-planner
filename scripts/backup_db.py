"""Back up the bot's SQLite database next to the original.

Safe while the bot is running: the SQLite backup API includes recent writes
that are still in the WAL file, which a plain cp of bot.db misses.
Usage: python3 backup_db.py [path to bot.db]
"""
import os
import sqlite3
import sys
from datetime import datetime

path = sys.argv[1] if len(sys.argv) > 1 else "/var/lib/weekly-planner/bot.db"
if not os.path.isfile(path):
    sys.exit(f"no database at {path}")

backup = f"{path}.bak-{datetime.now():%Y%m%d-%H%M%S}"
if os.path.exists(backup):
    sys.exit(f"{backup} already exists")

source = sqlite3.connect(path)
copy = sqlite3.connect(backup)
try:
    source.backup(copy)
    check = copy.execute("PRAGMA integrity_check").fetchone()[0]
    if check != "ok":
        raise sqlite3.DatabaseError(check)
    tasks = copy.execute("SELECT COUNT(*) FROM tasks").fetchone()[0]
except sqlite3.Error as err:
    copy.close()
    os.remove(backup)
    sys.exit(f"backup failed: {err}")
print(f"{backup}: ok, {tasks} tasks")
