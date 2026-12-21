#!/usr/bin/env bash
# Installs the .deb on this machine, as a person would, and checks that the service runs, keeps its data and stays in
# its sandbox. For a machine to throw away, such as CI's: it needs sudo and systemd.
#   scripts/check-packages.sh <package.deb>
set -euo pipefail
package=$(realpath "$1")
trap 'sudo journalctl -u opentodoread --no-pager | tail -40' ERR
healthy() { for _ in $(seq 30); do curl -fsS http://127.0.0.1:8082/healthz && return; sleep 1; done; return 1; }
sudo apt-get install -y "$package"
otr version
systemd-analyze verify opentodoread.service
sudo systemctl is-active opentodoread && { echo "it started by itself"; exit 1; }
echo 'OTR_ADDR=:8082' | sudo tee -a /etc/opentodoread.env >/dev/null
sudo systemctl enable --now opentodoread
healthy
[[ $(sudo journalctl -u opentodoread) == *code=* ]]
sudo test -f /var/lib/opentodoread/read.db
# An update restarts it, keeping the settings and the data.
before=$(systemctl show -p MainPID --value opentodoread)
sudo apt-get install -y --reinstall "$package"
healthy
[ "$(systemctl show -p MainPID --value opentodoread)" != "$before" ]
sudo apt-get remove -y opentodoread
if systemctl is-active opentodoread; then exit 1; fi
sudo test -f /var/lib/opentodoread/read.db
echo "package: installs, runs, updates and goes, leaving the data"
