#!/bin/sh
# Installs the Sentinel server as a service of the current user. No root needed.
#   packaging/install-server.sh <folder> [address]
# folder   where the program and its database go; needs a few GB over time
# address  this computer's network address. Without it, only this computer can
#          open the dashboard and only its own agent can report.
set -eu
[ $# -ge 1 ] || { sed -n '2,7s/^# \{0,1\}//p' "$0"; exit 2; }
[ "$(id -u)" != 0 ] || { echo "Run this as your own user, not as root." >&2; exit 1; }
src=$(cd "$(dirname "$0")/.." && pwd)/build
[ -x "$src/sentinel-server" ] || { echo "Run ./build.sh first." >&2; exit 1; }
mkdir -p "$1"
dir=$(cd "$1" && pwd)
case $dir in *[[:space:]%]*) echo "Choose a folder without spaces or %." >&2; exit 1 ;; esac
addr=${2:-127.0.0.1}
chmod 700 "$dir"
systemctl --user stop sentinel-server.service 2>/dev/null || true
cp "$src/sentinel-server" "$dir/sentinel-server"
rm -rf "$dir/agents"
cp -R "$src/agents" "$dir/agents"
if [ ! -e "$dir/sentinel-server.json" ] || [ $# -ge 2 ]; then
	cat > "$dir/sentinel-server.json" <<JSON
{
	"dataDir": "$dir/data",
	"dashboard": { "listen": "$addr:8420" },
	"agents": { "listen": "$addr:8421" }
}
JSON
fi
unit=${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user
mkdir -p "$unit"
cat > "$unit/sentinel-server.service" <<UNIT
[Unit]
Description=Sentinel server
RequiresMountsFor=$dir
StartLimitIntervalSec=0

[Service]
WorkingDirectory=$dir
ExecStart=$dir/sentinel-server -config $dir/sentinel-server.json
Restart=always
RestartSec=5
NoNewPrivileges=yes
MemoryMax=1G

[Install]
WantedBy=default.target
UNIT
systemctl --user daemon-reload
systemctl --user enable sentinel-server.service
systemctl --user restart sentinel-server.service
sleep 2
systemctl --user --no-pager --lines=0 status sentinel-server.service
[ "$(loginctl show-user "$(id -un)" -p Linger --value 2>/dev/null)" = yes ] || echo "To start it before you sign in: loginctl enable-linger"
[ ! -e "$dir/data/setup-code.txt" ] || echo "Setup code: $(cat "$dir/data/setup-code.txt")"
