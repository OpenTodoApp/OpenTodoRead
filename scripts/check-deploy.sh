#!/usr/bin/env bash
# Checks every way to install Read in deploy/: each names an image that exists, only variables the server reads, port
# 8080 and /data, and parses as its platform reads it. A tool that is missing skips its check, except in CI.
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(jq -r .version web/package.json)
image=ghcr.io/opentodoapp/opentodoread
failed=0
wrong() { echo "$1" >&2; failed=1; }
have() {
  command -v "$1" >/dev/null && return
  [ -z "${CI:-}" ] || wrong "$1 is missing"
  return 1
}
mapfile -t files < <(find deploy compose.yaml coolify.yaml -type f \
  -not -path 'deploy/claude-plugin/*' -not -path 'deploy/observability/*' -not -name '*.png' -not -name '*.jpg' -not -path deploy/README.md)

# The stores that offer an update when the version changes name the release; every other template follows `latest`.
pinned='casaos|caprover|dokploy|easypanel|helm|homeassistant|runtipi|truenas|umbrel'
for file in "${files[@]}"; do
  want=latest
  [[ $file =~ ^deploy/($pinned)/ ]] && want=$version
  while read -r tag; do
    [ "$tag" = "$want" ] || wrong "$file names $image:$tag, not $want"
  done < <(grep -oE "$image:[A-Za-z0-9.]+" "$file" | cut -d: -f2)
  while read -r variable; do
    grep -q "\"$variable\"" cmd/opentodoread/settings.go || wrong "$file sets $variable, which the server does not read"
  done < <(grep -oE 'OTR_[A-Z_]+[A-Z]' "$file" | sort -u)
done
versions() {
  jq -r .version deploy/runtipi/opentodo-read/config.json deploy/dokploy/opentodo-read/meta.json
  sed -nE 's/^ *(version|appVersion): "?([0-9]+\.[0-9]+\.[0-9]+)"?$/\2/p' deploy/helm/opentodo-read/Chart.yaml \
    deploy/umbrel/umbrel-app.yml deploy/casaos/docker-compose.yml deploy/homeassistant/opentodo-read/config.yaml
  sed -nE "s/^ *defaultValue: '([0-9.]+)'$/\1/p" deploy/caprover/opentodo-read.yml
}
[ "$(versions | sort | uniq -c | xargs)" = "8 $version" ] || wrong "a template has another version than $version: $(versions | xargs)"

# Every template of a container serves port 8080 and keeps /data.
for folder in casaos caprover coolify cosmos dokploy easypanel fly helm podman portainer railway render runtipi synology \
  truenas umbrel unraid; do
  grep -rq 8080 "deploy/$folder" || wrong "deploy/$folder does not name port 8080"
  grep -rq /data "deploy/$folder" || wrong "deploy/$folder does not keep /data"
done

for file in "${files[@]}"; do
  case $file in *.json) jq -e . "$file" >/dev/null || wrong "$file is not JSON" ;; esac
done
if have python3; then
  python3 - deploy/fly/fly.toml deploy/dokploy/opentodo-read/template.toml deploy/unraid/opentodo-read.xml <<'PY' || wrong "TOML or XML"
import sys, tomllib, xml.etree.ElementTree
for name in sys.argv[1:]:
    with open(name, "rb") as f:
        tomllib.load(f) if name.endswith(".toml") else xml.etree.ElementTree.parse(f)
PY
fi
if have yq; then
  for file in "${files[@]}"; do
    case $file in *.yaml | *.yml) [[ $file == */templates/* ]] || yq . "$file" >/dev/null || wrong "$file is not YAML" ;; esac
  done
fi
if have docker; then
  for file in compose.yaml coolify.yaml deploy/coolify/opentodo-read.yaml deploy/{synology,truenas}/compose.yaml \
    deploy/casaos/docker-compose.yml deploy/dokploy/opentodo-read/docker-compose.yml deploy/runtipi/opentodo-read/docker-compose.yml; do
    # The platforms fill these in.
    AppID=read APP_DATA_DIR=/tmp OTR_SETUP_CODE=x SERVICE_URL_READ=x SERVICE_URL_OPENTODOREAD=x SERVICE_PASSWORD_SETUP=x \
      docker compose -f "$file" config -q || wrong "$file"
  done
fi
if have helm; then
  chart=deploy/helm/opentodo-read
  helm lint --strict --quiet "$chart" || wrong "$chart"
  for with in "" "--set ingress.enabled=true,ingress.tls[0].secretName=tls" "--set httpRoute.enabled=true,httpRoute.parentRefs[0].name=gateway" \
    "--set persistence.enabled=false,setupCode.generate=false"; do
    # shellcheck disable=SC2086 # the options are words
    helm template read "$chart" --kube-version 1.34.0 $with >/dev/null || wrong "$chart $with"
  done
fi
if have shellcheck; then shellcheck scripts/*.sh scripts/release/*.sh deploy/systemd/*.sh deploy/homeassistant/opentodo-read/run.sh || failed=1; fi
[ "$failed" = 0 ] && echo "deploy: every template is in order ($version)"
exit "$failed"
