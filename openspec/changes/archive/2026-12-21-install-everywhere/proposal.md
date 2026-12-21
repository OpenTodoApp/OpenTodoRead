## Why

pixari, 2026-12-21: install Read the way OpenTodo is installed, so that more people can. Read had Docker, Compose, Coolify
and bare binaries; OpenTodo has a template for each home server, panel and cloud, a Helm chart and packages.

## What Changes

- `deploy/`: a template for Umbrel, CasaOS, Unraid, TrueNAS, Synology, Runtipi, Cosmos, Home Assistant, Coolify, Dokploy,
  CapRover, Easypanel, Portainer, Podman, Render, Railway and Fly.io, and a Helm chart.
- Without Docker: `.deb` and `.rpm` with a sandboxed systemd service, a Homebrew formula with its service, Scoop, and the
  steps for Uberspace.
- One check for all of them (`scripts/check-deploy.sh`), and CI installs, updates and removes the `.deb`.
- The release attaches the packages, publishes the chart and updates the project's own stores;
  `make release-prepare` moves every version.
- `docs/install.md`: one page, one section per platform.

OpenTodo has a checker per platform and byte-identical copies for each store. One script that checks what matters to all
of them does the same work here with far less to keep.

Out of scope: a signed APT and RPM repository, and submitting to outside stores, which their owner does.

## Impact

- `deploy/`, `scripts/`, the CI and release workflows, docs. Nothing in the server, no dependency of the app: `nfpm`
  (MIT) is run by the release only.
