#!/usr/bin/env bash
# Format, vet, staticcheck, known vulnerabilities and tests of the server. CI runs this same file.
set -euo pipefail
cd "$(dirname "$0")/.."
# The app is built into the binary; without a build an empty folder is enough to compile.
mkdir -p web/dist && touch web/dist/.keep
unformatted=$(gofmt -l cmd internal web/*.go)
if [ -n "$unformatted" ]; then
  echo "Not formatted, run gofmt -w on: $unformatted" >&2
  exit 1
fi
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
# The race detector needs a C compiler; CI has one.
if [ "$(go env CGO_ENABLED)" = 1 ]; then go test -race ./...; else go test ./...; fi
