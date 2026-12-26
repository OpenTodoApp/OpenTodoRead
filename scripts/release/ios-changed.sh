#!/usr/bin/env bash
# Says true when the iPhone app of a release tag is not the one of the release before it, and false when it is: the
# pages come from the server, so most releases leave the app as it was, and a new build would only take the place of
# one Apple is reviewing. Store texts and notes do not count. Without an earlier release it says true.
# A tag named in held-from-apple says false too, and the releases after it are compared with the last one not held.
#   scripts/release/ios-changed.sh v0.7.0
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
tag=$1
git rev-parse -q --verify "$tag^{commit}" >/dev/null || { echo "no such tag: $tag" >&2; exit 1; }
skip=(--exclude '*-rc.*')
while read -r held _; do
  [[ $held == v* ]] || continue
  if [ "$held" = "$tag" ]; then echo false; exit 0; fi
  skip+=(--exclude "$held")
done < <(git show "$tag:scripts/release/held-from-apple" 2>/dev/null || true)
last=$(git describe --tags --abbrev=0 --match 'v[0-9]*' "${skip[@]}" "$tag^" 2>/dev/null) || { echo true; exit 0; }
if git diff --quiet "$last" "$tag" -- mobile/ios ':(exclude)mobile/ios/store' ':(exclude,glob)mobile/ios/**/*.md'; then
  echo false
else
  echo true
fi
