#!/bin/sh
# Runs the UI gates inside the pinned Playwright image, as CI does: `make ui-check`, or `make ui-baselines` to rewrite
# the baselines after a wanted change. Expects web/storybook-static to be built.
set -eu
cd "$(dirname "$0")/../.."
v=$(cat .playwright-version)
docker run --rm -v "$PWD:/repo" -w /repo "mcr.microsoft.com/playwright:v$v-noble" sh -ec "
  npm i -g -s playwright@$v @playwright/test@$v
  export NODE_PATH=\$(npm root -g)
  if [ '${1:-check}' = check ]; then node scripts/ui-check/a11y.mjs; fi
  cd scripts/ui-check
  playwright test -c playwright.config.ts $([ "${1:-check}" = baselines ] && echo --update-snapshots)
"
