#!/usr/bin/env bash
# Prints what CHANGELOG.md says about a version, with how to install it; fails when it says nothing.
#   scripts/release-notes.sh 0.1.0
set -euo pipefail
version=$1
notes=$(awk -v v="$version" '/^## /{on = ($2 == v); next} on' "$(dirname "$0")/../CHANGELOG.md")
[ -n "${notes//[[:space:]]/}" ] || { echo "CHANGELOG.md has nothing about $version" >&2; exit 1; }
# Relative links do not resolve in a release: they point at the tagged tree instead.
sed -E "s#\]\((\./)?([A-Za-z0-9_][^):]*)\)#](https://github.com/OpenTodoApp/OpenTodoRead/blob/v$version/\2)#g" <<<"$notes"
cat <<NOTES

---

**Install**

- Docker: \`docker run -d -p 8080:8080 -v read:/data ghcr.io/opentodoapp/opentodoread:$version\`, or the
  \`compose.yaml\` below: \`docker compose up -d\`. To update: \`docker compose pull && docker compose up -d\`.
- Debian, Ubuntu, Fedora: \`opentodoread_${version}_<arch>.deb\` or \`.rpm\` below, then
  \`sudo systemctl enable --now opentodoread\`.
- Everything else (Umbrel, Unraid, Kubernetes, Homebrew, Uberspace…):
  [the install guide](https://github.com/OpenTodoApp/OpenTodoRead/blob/v$version/docs/install.md).
- Binary: \`opentodoread-<os>-<arch>\` below, then \`OTR_DATA_DIR=./data ./opentodoread-<os>-<arch>\`.
- Command line: \`otr-<os>-<arch>\` below, then \`otr login https://your-server otr_…\`.

Verify downloads with \`sha256sum -c SHA256SUMS\`, and where they come from with
\`gh attestation verify <file> -R OpenTodoApp/OpenTodoRead\`.

OpenTodo Read is free and always will be. If it helps you, you can [sponsor it](https://github.com/sponsors/pixari) or
[buy a coffee](https://buymeacoffee.com/pixari).
NOTES
