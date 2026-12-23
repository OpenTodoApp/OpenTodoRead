#!/usr/bin/env bash
# This branch keeps main's database migrations as they are and only adds after them.
set -euo pipefail
cd "$(dirname "$0")/.."
git fetch -q --depth=1 origin "${1:-main}"
work=$(mktemp -d)
git worktree add -q --detach "$work/main" FETCH_HEAD
trap 'git worktree remove --force "$work/main"; rm -rf "$work"' EXIT
cp internal/store/migrations_test.go "$work/main/internal/store/"
export OTR_MAIN_MIGRATIONS=$work/migrations.json
check() { go test ./internal/store -run '^TestMigrationsAreOnlyAddedAtTheEnd$' -count=1; }
(cd "$work/main" && OTR_WRITE_MIGRATIONS=1 check >/dev/null)
check
