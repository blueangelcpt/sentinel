#!/bin/sh
# Removes the Sentinel agent. Run as root.
set -eu
[ "$(id -u)" = 0 ] || { echo "Run this with sudo." >&2; exit 1; }
systemctl disable --now sentinel-agent.service sentinel-smart.service sentinel-gpu.service 2>/dev/null || true
rm -f /etc/systemd/system/sentinel-agent.service /etc/systemd/system/sentinel-smart.service /etc/systemd/system/sentinel-gpu.service /usr/local/lib/sentinel/sentinel-agent /etc/sentinel/sentinel-agent.json
rmdir /usr/local/lib/sentinel /etc/sentinel 2>/dev/null || true
rm -rf /var/lib/private/sentinel-agent
rm -f /var/lib/sentinel-agent
systemctl daemon-reload
echo "Removed."
