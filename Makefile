# What CI runs, in the same order. `make check` before every pull request.
.PHONY: check web server specs image run

check: web server specs

web:
	cd web && npm ci --no-fund --no-audit && npm run check && npm test

server:
	./scripts/check-go.sh

specs:
	OPENSPEC_TELEMETRY=0 npx --yes @fission-ai/openspec@1.14.0 validate --all --strict

image:
	docker build -t opentodoread .
	./scripts/check-image.sh opentodoread

# The built app on http://localhost:8080, with its data in ./.data.
run:
	cd web && npm run build
	OTR_DATA_DIR=.data OTR_PUBLIC_URL=http://localhost:8080 go run ./cmd/opentodoread
