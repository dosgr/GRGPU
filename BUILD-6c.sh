#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
set -eu
cd "$(dirname "$0")"
export CGO_ENABLED=0 GOARCH=amd64 GOAMD64=v1 GOPROXY=off GOTOOLCHAIN=local
for GOOS in linux windows; do
 export GOOS
 ext=
 if [ "$GOOS" = windows ];then ext=.exe;fi
 out=dist/$GOOS-amd64
 mkdir -p "$out"
 go build -mod=vendor -trimpath -buildvcs=false -ldflags '-s -w' -o "$out/grgpu$ext" .
 go build -mod=vendor -trimpath -buildvcs=false -ldflags '-s -w' -o "$out/grgpu-station$ext" ./cmd/station
done
