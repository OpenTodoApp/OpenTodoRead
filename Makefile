# What CI runs, in the same order. `make check` before every pull request.
.PHONY: check web server specs image run storybook proposal-shots ui-check ui-baselines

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

# The design workbench (primitives, foundations, proposals) on http://localhost:6006.
storybook:
	cd web && npm run storybook

# Shots of a design proposal for the maintainer to choose: make proposal-shots NAME=reader-look
proposal-shots:
	cd web && STORYBOOK_DISABLE_TELEMETRY=1 npm run build-storybook
	node scripts/proposal-shots.mjs $(NAME)

# The UI gates CI runs on every story (axe in light and dark, visual regression), in the pinned Playwright image.
ui-check:
	cd web && STORYBOOK_DISABLE_TELEMETRY=1 npm run build-storybook
	./scripts/ui-check/run.sh check

# Rewrites web/src/ui/__screenshots__ after a wanted change; commit the new images with it.
ui-baselines:
	cd web && STORYBOOK_DISABLE_TELEMETRY=1 npm run build-storybook
	./scripts/ui-check/run.sh baselines
