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

**Books and documents.** The originals of the files you brought in (books, PDFs) are not inside each archive. They are beside the
archives, in `backups/originals/`, each once however many backups need it: they never change, so seven backups of the same books
take the room of one. The manifest lists those its backup needs. A file there is named by its SHA-256, and goes when no backup
left needs it. On the same disk it is a hard link to the file in `/data/originals`, which takes no room; where links do not work it
is a copy. When an original is missing or damaged the backup is made all the same: the log says how many, and
`opentodoread backup` names them.

With [S3 storage](install.md#books-and-documents-in-s3) for the originals, a backup only names those that are there, and a restored server finds them again with the
same variables. Try a backup on a second server without those variables: two that share them clean the same folder.

The sounds made of articles (`sounds/`) are left out, as they are large and can be made again.

Because it holds the secrets, treat a backup like a password file.

## Copies elsewhere

A backup in the same volume does not survive the loss of that volume. Copy `/data/backups` somewhere else on a schedule,
with whatever you already use (restic, rsync, your host's volume backups).

**Copy the whole folder, with `originals/` in it.** An archive alone brings back every text, highlight and note, but not the
originals of books and PDFs. If you keep archives there for longer than the server does, let the copy add files and not delete
them (rsync without `--delete`): an old archive may need an original that the server no longer has.

You can also:

- download one, without the originals: open `/api/v1/backups/{name}` in a browser where you are signed in (it answers only a signed-in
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

The originals of books and documents come back too. Restore looks for each in the data folder's `originals/`, in `originals/`
beside the archive, and in the data folder's `backups/originals/`, and checks it against its SHA-256. If some are missing or
damaged, everything else is restored, and the command lists each with the title of its article. To put one back, copy the file with
that name into `originals/` in the data folder, or bring the same file in again in the app: it goes back to the article it had. A
restore removes nothing from `originals/`. While a `read.db.before-restore-<time>` is there, neither does the server.

Try it once before you need it: restore the newest backup into an empty folder with a second container on another port,
sign in, and look for something you kept last week.

## Coming from 0.11.0 or older: the originals move out of the database

Until 0.11.0 the originals were in the database, and so in every backup. After the update the server moves them to `originals/` by
itself, one at a time, while it works. Each leaves the database only when its copy has been read back and is the same, so a stop
halfway loses nothing: the next start goes on. An original moves only when its size and 256 MB more are free on the disk; otherwise
it stays where it is and opens as before, the log says so, and the server tries again each day. Backups from before still restore.

The database file does not get smaller by itself: it keeps the room and uses it for what comes next. Until the older backups go,
the disk holds more than before. To have the room back at once, when the log says the originals moved: make a backup, stop the
server, restore that backup (its copy of the database is compact), start the server, and delete `read.db.before-restore-<time>`
once all is well.
