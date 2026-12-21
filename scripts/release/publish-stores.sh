#!/usr/bin/env bash
# Commits what stores.sh wrote to each of the project's stores. A store with nothing new gets no commit, so running it
# again is safe. PUBLISH_TOKEN writes to those repositories only, and travels in a header.
#   PUBLISH_TOKEN=… scripts/release/publish-stores.sh <version> <folder stores.sh wrote>
set -euo pipefail
version=$1 from=$(cd "$2" && pwd)
: "${PUBLISH_TOKEN:?is not set}"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
header="AUTHORIZATION: basic $(printf 'x-access-token:%s' "$PUBLISH_TOKEN" | base64 -w0)"
for folder in "$from"/*/; do
  repo=$(basename "$folder")
  git -c http.extraheader="$header" clone -q --depth 1 "${PUBLISH_REMOTE:-https://github.com/OpenTodoApp}/$repo" "$work/$repo"
  cp -R "$folder". "$work/$repo/"
  cd "$work/$repo"
  git add -A
  if git diff --cached --quiet; then echo "$repo: nothing new"; continue; fi
  git -c user.name="opentodo-packages[bot]" -c user.email="opentodo-packages[bot]@users.noreply.github.com" \
    commit -qm "OpenTodo Read $version"
  git -c http.extraheader="$header" push -q origin HEAD
  echo "$repo: published"
done
