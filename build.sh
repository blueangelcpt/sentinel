#!/bin/sh
# Builds the web console, the server and the agents into build/.
set -eu
cd "$(dirname "$0")"
[ -f env.sh ] && . ./env.sh
version=${VERSION:-0.4.1}
flags="-s -w -X sentinel/internal/model.Version=$version"
[ -d web/node_modules ] || (cd web && npm ci)
(cd web && npm run build)
find internal/webui/static -mindepth 1 ! -name .gitkeep -delete
cp -R web/dist/. internal/webui/static/
mkdir -p build/agents
for t in windows/amd64 linux/amd64 linux/arm64; do
	os=${t%/*} arch=${t#*/} ext=
	[ "$os" = windows ] && ext=.exe
	CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "$flags" -o "build/agents/$os-$arch/sentinel-agent$ext" ./cmd/sentinel-agent
done
CGO_ENABLED=0 go build -trimpath -ldflags "$flags" -o build/sentinel-server ./cmd/sentinel-server
echo "Built version $version in build/"
