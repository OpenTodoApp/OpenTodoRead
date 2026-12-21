#!/usr/bin/env bash
# Makes a scale database (plan ci) with the store of the last release, then opens it with this checkout's code, as
# an upgrade does (TestScaleUpgrade). The generator's calls to the store are in internal/scale/person.go; for a release
# whose store differs, a copy of that file for it is in internal/scale/compat/. The first that builds is used.
set -euo pipefail
cd "$(dirname "$0")/.."
from=${1:-$(git describe --tags --abbrev=0 --match 'v*' origin/main 2>/dev/null || git describe --tags --abbrev=0 --match 'v*')}
old=$(mktemp -d)
data=${OTR_SCALE_DB:-$(mktemp -d)/data}
git worktree add --detach "$old" "$from" >/dev/null
trap 'git worktree remove --force "$old"' EXIT
built=""
cp -R internal/scale "$old/internal/scale"
for adapter in internal/scale/person.go internal/scale/compat/*.go.txt; do
  cp "$adapter" "$old/internal/scale/person.go"
  if (cd "$old" && go build -o /dev/null ./internal/scale/gen 2>/dev/null); then
    built=$adapter
    break
  fi
done
[ -n "$built" ] || { echo "no version of internal/scale builds against $from" >&2; exit 1; }
echo "making the database with the store of $from, through $built"
(cd "$old" && go run ./internal/scale/gen -plan ci -dir "$data")
mkdir -p web/dist && touch web/dist/.keep
OTR_SCALE_DB=$data OTR_SCALE_FROM=$from go test ./internal/server -run TestScaleUpgrade -count=1 -timeout 30m -v | tail -40
