#!/usr/bin/env bash
# Starts an image as compose.yaml does, read-only and without privileges, and waits until it is healthy.
#   scripts/check-image.sh <image> [platform]
set -euo pipefail
box=$(docker run -d ${2:+--platform "$2"} --read-only --cap-drop ALL --security-opt no-new-privileges \
  -e OTR_PUBLIC_URL=http://127.0.0.1:8080 "$1")
trap 'docker rm -fv "$box" >/dev/null' EXIT
for _ in $(seq 30); do
  docker exec "$box" /opentodoread healthcheck && echo "${2:-image}: starts" && exit 0
  sleep 1
done
docker logs "$box"
exit 1
