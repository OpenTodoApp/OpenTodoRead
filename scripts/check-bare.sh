#!/usr/bin/env bash
# Starts the program where there is nothing but itself, as a user without rights: no /proc and no shell, as on shared web
# hosting. It needs sudo, for chroot.
#   scripts/check-bare.sh <opentodoread-linux-amd64>
set -euo pipefail
box=$(mktemp -d)
chmod 755 "$box"
install -m 755 "$1" "$box/opentodoread"
install -d -m 777 "$box/data"
bare() { sudo env -i PATH="$PATH" OTR_ADDR=127.0.0.1:8083 chroot --userspec=65534:65534 "$box" /opentodoread "$@"; }
bare &
trap 'sudo pkill -f "^/opentodoread$" || true; wait; sudo rm -rf "$box"' EXIT
for _ in $(seq 30); do
  bare healthcheck 2>/dev/null && echo "bare: starts without /proc" && exit 0
  sleep 1
done
echo "it does not start without /proc" >&2
exit 1
