#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
# GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · see AUTHORS.md
set -eu
cd "$(dirname "$0")"
export CGO_ENABLED=0 GOPROXY=off
mkdir -p dist
for target in linux/amd64 windows/amd64 darwin/amd64 linux/arm64 darwin/arm64 windows/arm64; do
 export GOOS=${target%/*} GOARCH=${target#*/}
 name=grgpu
 if [ "$GOOS" = windows ];then name=grgpu.exe;fi
 go build -mod=vendor -trimpath -buildvcs=false -ldflags '-s -w' -o "dist/$GOOS-$GOARCH/$name" .
 echo "$target built"
done
