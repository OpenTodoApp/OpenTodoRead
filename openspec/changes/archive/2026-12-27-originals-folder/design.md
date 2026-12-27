# Design

Measured with made-up data, 210 MB in five files, in SQLite's own shell: a backup went from 212 MB to 2 MB. The database file
stayed at 214 MB.

**The folder.** `<data>/originals/<sha-256>`, 0600 in a 0700 folder. A name is only ever the hash, 64 hexadecimal digits, never the
name the file came with. A file is written under a temporary name, synced and renamed, so one with its final name is whole. It is
there before its row is.

**Moving what is in the database.** After the start, in the background, one original at a time:

1. write the file and sync it;
2. read it back and compare its SHA-256;
3. only then delete its parts from the database, in one transaction.

- *It stops halfway* (a crash, an update, no power): the original is still in the database, or in both places. The next start goes on
  from there. What is left to move is what still has parts, so nothing has to remember how far it got.
- *The disk is nearly full:* an original moves only when its size and 256 MB more are free. Otherwise it stays in the database, where
  it opens as before. The log says so once, and the move is tried again each day.
- *An original in the database does not match its hash:* it stays there and the log names the article.
- *Someone is reading:* the folder is looked at first, then the database, so an original opens at every moment of the move.

**The space in the database file.** SQLite keeps the freed pages for what comes next: the file does not grow, but does not shrink
either. So the disk needs room for one more copy of the originals during the move. It gets back more as the older backups go, one a
day. Compacting the file (`VACUUM`) needs the whole of it again, in memory with Read's settings, and stops every write meanwhile, so
the server does not do it by itself. The copy in a backup is compact: whoever wants the space back makes a backup and restores it.
`docs/backups.md` says how.

**Backups.** The archive is the database and the secrets, as today. Its manifest also lists the originals it needs, each with its
hash and size, read from the copy of the database and not from the one in use. They are put in `backups/originals/` before the
archive gets its name, so there is no archive without them.

- On the same disk it is a hard link, which takes no space, and a copy where links do not work. A file here is never written to
  again, so a link is as good as a copy against a deletion or a bad update. Against a broken disk neither is, which is why
  `docs/backups.md` asks for a copy elsewhere.
- An original that cannot be found does not stop the backup: the log says how many, the backup command names them, and the
  manifest lists them all the same.
- An original not moved yet is in the database, so it is in the archive, and the manifest does not list it.

**Removing an original.**

- From `originals/`: in the sweep, when no article has had it for a day, counted while the server runs (a restart counts anew, so a file
  may stay longer and never goes sooner). Not while a
  `read.db.before-restore-*` is there, because going back to that database would need it.
- From `backups/originals/`: after the old archives go, when no archive left lists it. If the manifest of one of them cannot be read,
  nothing is removed that time.
- An archive that the person copied elsewhere may need an original that is gone from here. So the copy elsewhere should add files and
  not delete them, and the guide says so.

**Restoring.** The archive is checked as today, before anything is touched. Then each original its manifest lists is looked for in
`originals/`, in `originals/` beside the archive, and in `backups/originals/`, and checked against its hash. One that is missing or
damaged does not stop the restore, because the texts, the highlights and the memory are in the database: the command names each, with
its title, and says where to put it. A restore deletes nothing from `originals/`.

**Going back to an older version.** The schema does not change, so the version before opens the database: texts, search and highlights
are all there. It does not know the folder, so the originals already moved do not open there and the pictures in books are blank,
and the backups it makes do not have those originals. Nothing is lost: with the new version again, they open. What was brought in
meanwhile moves then. The alternative is a migration, which would make the older version refuse to start; a way back with less is better
than none.

This is so for this change alone. The release it goes out in also has `one-library`, whose migration 0.9.0 does not open, so
the way back there is the backup made before updating.

**The demo.** It takes no files, so its visitors' copies of the database have no originals to miss.
