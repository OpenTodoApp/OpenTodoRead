#!/usr/bin/env bash
# Moves everything that names a version to a new one: the app, the Claude plugin, the changelog and the templates that
# pin a release. scripts/check-deploy.sh fails when one was left behind.
#   scripts/release/prepare.sh 0.2.0
set -euo pipefail
cd "$(dirname "$0")/../.."
new=$1
[[ $new =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "not a version: $new" >&2; exit 1; }
old=$(jq -r .version web/package.json)
[ "$old" != "$new" ] || { echo "already $new" >&2; exit 1; }
(cd web && npm version "$new" --no-git-tag-version >/dev/null)
was=${old//./\\.} today=$(date -u +%F)
sed -i "s/\"version\": \"$was\"/\"version\": \"$new\"/" deploy/claude-plugin/opentodo-read/.claude-plugin/plugin.json
sed -i "s/^## Unreleased$/## Unreleased\n\n## $new - $today/" CHANGELOG.md
# The image, and a version of a line of its own (version: 1.2.3, "version": "1.2.3", defaultValue: '1.2.3').
grep -rlE "$was" deploy --include='*.y*ml' --include='*.json' --include=Dockerfile | grep -v claude-plugin | xargs sed -i -E \
  -e "s#(ghcr\.io/opentodoapp/opentodoread:)$was#\1$new#" \
  -e "s#^( *\"?(version|appVersion|defaultValue)\"?: *[\"']?)$was([\"']?,?)\$#\1$new\3#"
# Runtipi offers an update only when these grow.
config=deploy/runtipi/opentodo-read/config.json
jq --argjson now "$(date -u -d "$today" +%s)000" '.tipi_version += 1 | .updated_at = $now' "$config" >"$config.new" && mv "$config.new" "$config"
./scripts/check-deploy.sh
