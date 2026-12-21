#!/usr/bin/env bash
# Commits what stores.sh wrote to each of the project's stores, or opens a pull request where main takes only those. A
# store with nothing new gets nothing, and one that fails does not stop the others, so running it again is safe.
# PUBLISH_TOKEN writes to those repositories only, and travels in a header.
#   PUBLISH_TOKEN=… scripts/release/publish-stores.sh <version> <folder stores.sh wrote>
set -euo pipefail
version=$1 from=$(cd "$2" && pwd)
: "${PUBLISH_TOKEN:?is not set}"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
header="AUTHORIZATION: basic $(printf 'x-access-token:%s' "$PUBLISH_TOKEN" | base64 -w0)"
title="OpenTodo Read $version"

publish() {
  local repo=$1 rules branch open
  git -c http.extraheader="$header" clone -q --depth 1 "${PUBLISH_REMOTE:-https://github.com/OpenTodoApp}/$repo" "$work/$repo"
  cp -R "$from/$repo/." "$work/$repo/"
  cd "$work/$repo"
  git add -A
  if git diff --cached --quiet; then echo "$repo: nothing new"; return; fi
  git -c user.name="opentodo-packages[bot]" -c user.email="opentodo-packages[bot]@users.noreply.github.com" \
    commit -qm "$title"
  rules=$(GH_TOKEN=$PUBLISH_TOKEN gh api "repos/OpenTodoApp/$repo/rules/branches/main" --jq '.[].type')
  if ! grep -qx pull_request <<<"$rules"; then
    git -c http.extraheader="$header" push -q origin HEAD:refs/heads/main
    echo "$repo: published"
    return
  fi
  branch=opentodo-read-$version # only this script writes to it
  git -c http.extraheader="$header" push -q --force origin "HEAD:refs/heads/$branch"
  export GH_TOKEN=$PUBLISH_TOKEN
  open=$(gh pr list -R "OpenTodoApp/$repo" --head "$branch" --json url --jq '.[].url')
  [ -n "$open" ] || open=$(gh pr create -R "OpenTodoApp/$repo" --head "$branch" --base main --title "$title" \
    --body "From the release of OpenTodo Read $version, by \`scripts/release/publish-stores.sh\`. Merge it to publish.")
  echo "::notice::$repo waits for its pull request to be merged: $open"
}

failed=0
for folder in "$from"/*/; do
  repo=$(basename "$folder")
  # A process of its own keeps `set -e`, which a function called in a condition loses.
  (publish "$repo") &
  wait $! || { echo "::error::$repo was not updated"; failed=1; }
done
exit $failed
