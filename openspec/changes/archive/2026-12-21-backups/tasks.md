## 1. Backups

- [x] 1.1 `internal/backup`: make, list, prune, restore with checks (`TestMakeListPruneAndRestore`,
  `TestADamagedOrForeignArchiveIsRefused`)
- [x] 1.2 The daily backup and the routes, owner only, download for humans only, none on the demo (`TestBackups`,
  `TestNoBackupsOnTheDemo`); OpenAPI recorded (`make openapi`)
- [x] 1.3 MCP `list_backups`, `make_backup`; CLI `otr backups`, `otr backup` (`TestCLIRulesLaterLabels`); the skills
- [x] 1.4 `opentodoread backup`, `opentodoread restore`, `OTR_BACKUPS` (`TestBackupAndRestoreCommands`,
  `TestSettingsNamesEveryWrongOne`)
- [x] 1.5 `docs/backups.md`, README, Coolify guide, threat model
