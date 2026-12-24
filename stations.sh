#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
set -eu
export CGO_ENABLED=0 GOPROXY=off
mkdir -p dist/stations
for t in linux/amd64 windows/amd64 darwin/amd64 linux/arm64 darwin/arm64 windows/arm64 windows/386 linux/386 linux/arm linux/riscv64 freebsd/amd64 openbsd/amd64 netbsd/amd64 linux/mipsle freebsd/arm64; do
 export GOOS=${t%/*} GOARCH=${t#*/}
 ext=""
 if [ "$GOOS" = windows ];then ext=.exe;fi
 go build -mod=vendor -trimpath -buildvcs=false -ldflags '-s -w' -o "dist/stations/GRGPU-Station-$GOOS-$GOARCH$ext" ./cmd/station
 echo "$t OK"
done
