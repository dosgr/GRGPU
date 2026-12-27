#!/bin/sh
set -eu
PREFIX=${PREFIX:-/usr/local}
DATADIR=${DATADIR:-/var/lib/grgpu-infra}
install -d "$PREFIX/bin" /etc/grgpu "$DATADIR"
install -m 0755 grgpu "$PREFIX/bin/grgpu"
install -m 0644 infra.example.json /etc/grgpu/infra.json
install -m 0644 grgpu-infra.service /etc/systemd/system/grgpu-infra.service
echo "Edit /etc/grgpu/infra.json, then: systemctl enable --now grgpu-infra"
echo "Uninstall: systemctl disable --now grgpu-infra; rm -f $PREFIX/bin/grgpu /etc/systemd/system/grgpu-infra.service"
