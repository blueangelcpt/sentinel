#!/bin/sh
# Installs or updates the Sentinel agent. Run as root.
# sentinel-agent reports to the server under its own restricted user. Two
# helpers without network access read what it may not: sentinel-smart (disk
# health, as root) and sentinel-gpu (load and memory of Intel graphics, with
# only the right to read performance counters).
set -eu
[ "$(id -u)" = 0 ] || { echo "Run this with sudo." >&2; exit 1; }
here=$(cd "$(dirname "$0")" && pwd)
install -d /usr/local/lib/sentinel
install -m 0755 "$here/sentinel-agent" /usr/local/lib/sentinel/sentinel-agent
install -d -m 0700 /etc/sentinel
if [ -e "$here/sentinel-agent.json" ]; then
	install -m 0600 "$here/sentinel-agent.json" /etc/sentinel/sentinel-agent.json
elif [ ! -e /etc/sentinel/sentinel-agent.json ]; then
	echo "sentinel-agent.json is missing from this package." >&2
	exit 1
fi
# The firmware's list of memory modules is for root only, and some computers have none.
dmi=/sys/firmware/dmi/tables/DMI
cat > /etc/systemd/system/sentinel-agent.service <<UNIT
[Unit]
Description=Sentinel agent (read-only hardware monitoring)
Wants=network-online.target
After=network-online.target

[Service]
ExecStart=/usr/local/lib/sentinel/sentinel-agent run -dir /var/lib/sentinel-agent -config \${CREDENTIALS_DIRECTORY}/config
LoadCredential=config:/etc/sentinel/sentinel-agent.json
$([ ! -e "$dmi" ] || echo "LoadCredential=dmi:$dmi")
DynamicUser=yes
StateDirectory=sentinel-agent
StateDirectoryMode=0700
Restart=always
RestartSec=5
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=read-only
PrivateTmp=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX AF_NETLINK
MemoryMax=200M

[Install]
WantedBy=multi-user.target
UNIT
cat > /etc/systemd/system/sentinel-smart.service <<'UNIT'
[Unit]
Description=Sentinel disk health helper (runs smartctl)

[Service]
ExecStart=/usr/local/lib/sentinel/sentinel-agent smart
RuntimeDirectory=sentinel-smart
Restart=always
RestartSec=30
CapabilityBoundingSet=CAP_SYS_RAWIO CAP_SYS_ADMIN
NoNewPrivileges=yes
PrivateNetwork=yes
RestrictAddressFamilies=AF_UNIX
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
DevicePolicy=closed
DeviceAllow=block-sd rw
DeviceAllow=block-blkext rw
DeviceAllow=char-nvme rw
MemoryMax=100M

[Install]
WantedBy=multi-user.target
UNIT
cat > /etc/systemd/system/sentinel-gpu.service <<UNIT
[Unit]
Description=Sentinel graphics helper (load and memory of Intel graphics)

[Service]
ExecStart=/usr/local/lib/sentinel/sentinel-agent gpu
RuntimeDirectory=sentinel-gpu
DynamicUser=yes
$(getent group render >/dev/null && echo SupplementaryGroups=render)
AmbientCapabilities=CAP_PERFMON
CapabilityBoundingSet=CAP_PERFMON
Restart=on-failure
RestartSec=30
NoNewPrivileges=yes
PrivateNetwork=yes
RestrictAddressFamilies=AF_UNIX
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
DevicePolicy=closed
DeviceAllow=char-drm r
MemoryMax=100M

[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable sentinel-smart.service
systemctl restart sentinel-smart.service
systemctl enable sentinel-gpu.service
systemctl restart sentinel-gpu.service
systemctl enable sentinel-agent.service
systemctl restart sentinel-agent.service
[ -x /usr/sbin/smartctl ] || echo "For disk health and temperatures, install the smartmontools package."
echo "Installed. This computer should appear on the dashboard within a few seconds."
