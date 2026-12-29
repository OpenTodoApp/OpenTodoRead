# Tasks

## 1. The folder

- [x] 1.1 New originals are written to `originals/` and read from there, with the database as the second place (`TestOriginals`)
- [x] 1.2 A missing original has its own error, and the same file brings it back (`TestOriginalMissing`)
- [x] 1.3 The sweep removes what no article has, after a day, and not beside a `before-restore` database (`TestSweepOriginals`)

## 2. The move

- [x] 2.1 One at a time: written, read back, then deleted from the database (`TestMoveOriginals`)
- [x] 2.2 Stopped after each of its steps and started again, nothing is lost (`TestMoveStopped`)
- [x] 2.3 With no room, or with one that does not match its hash, the original stays and opens (`TestMoveNoRoom`, `TestMoveDamaged`)

## 3. Backups

- [x] 3.1 Each original once beside the archives, by a link or a copy; the manifest lists them (`TestBackupOriginals`)
- [x] 3.2 They go with the last archive that needs them, and none goes when a manifest cannot be read (`TestPruneOriginals`)
- [x] 3.3 Restore puts them back, and names the missing and the damaged (`TestRestoreOriginals`)
- [x] 3.4 A backup from before the change restores and moves (`TestRestoreOlder`)

## 4. Going back, and what is written

- [x] 4.1 By hand, with made-up files: 0.9.0, then this version, then 0.9.0, then this version; originals open at the end
- [x] 4.2 `docs/backups.md` (copies elsewhere, restoring, the space back), `docs/install.md`, what MCP and `otr` say of a backup
- [x] 4.3 The threat model: the folder, names that are only a hash, files checked on restore
- [x] 4.4 The changelog, with what going back to 0.9.0 means; S4 in the architecture review
