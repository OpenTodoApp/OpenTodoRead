#!/bin/sh
# An update restarts the service if it runs. A first install starts nothing: the owner does, when they want.
[ -d /run/systemd/system ] || exit 0
systemctl daemon-reload
systemctl try-restart opentodoread.service
