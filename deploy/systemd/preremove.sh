#!/bin/sh
# Stops the service when the package goes, not on an update ("upgrade" from dpkg, 1 from rpm). The data stays.
case "${1:-}" in remove | 0) ;; *) exit 0 ;; esac
[ -d /run/systemd/system ] || exit 0
systemctl disable --now opentodoread.service
