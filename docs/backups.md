# Backups

Read keeps copies of everything it knows, so that years of memory survive a broken disk, a bad update or a mistake.

## What the server does by itself

Once a day the server writes a backup to `backups/` in its data folder (`/data/backups` in the image) and keeps the
newest 7. `OTR_BACKUPS` sets how many (0 to 365; `0` turns the daily backup off). The public demo keeps none.

A backup is one file, `read-YYYYMMDD-HHMMSS.tar.gz`, readable only by the server's user (mode 0600). It holds:

- `manifest.json`: the app's version, the database's version, when it was made, and each file's size and SHA-256;
- `read.db`: a consistent copy of the database (SQLite `VACUUM INTO`, made while the server keeps working);
- `secrets/*.json`: the AI's keys, the OpenTodo token, the mailbox's password, the names
  and passwords of sources and the server's own keys.

The sounds made of articles (`sounds/`) are left out, as they are large and can be made again.

Because it holds the secrets, treat a backup like a password file.

## Copies elsewhere

A backup in the same volume does not survive the loss of that volume. Copy `/data/backups` somewhere else on a schedule,
with whatever you already use (restic, rsync, your host's volume backups). You can also:

- download one: open `/api/v1/backups/{name}` in a browser where you are signed in (it answers only a signed-in
  person, never a token; the app has no button for it yet);
- list them and make one now: `GET` and `POST /api/v1/backups`, MCP `list_backups` and `make_backup`, `otr backups`
  and `otr backup`;
- on the server, make one now: `docker exec <container> /opentodoread backup` (or `opentodoread backup` from the
  binary, with the same `OTR_DATA_DIR`).

## Restoring, and a drill

Restore with the server stopped: the database must not be in use.

```bash
docker stop read
docker run --rm -v read-data:/data ghcr.io/opentodoapp/opentodoread:latest restore /data/backups/read-20270101-030000.tar.gz
docker start read
```

From the binary: `OTR_DATA_DIR=/path/to/data opentodoread restore ARCHIVE`.

Restore checks the archive before it touches anything: the manifest must be Read's, every file must match its size and
checksum, and a backup from a newer version of the app is refused (update the app first). The database and the secrets
it replaces stay beside the new ones, named `*.before-restore-<time>`; delete them once all is well. At the next start
the server brings an older database up to its own version, as after any update.

Try it once before you need it: restore the newest backup into an empty folder with a second container on another port,
sign in, and look for something you kept last week.
