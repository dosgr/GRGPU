#!/bin/sh
set -eu
cd "$(dirname "$0")"
exec ./grgpu -dir "${XDG_CONFIG_HOME:-$HOME/.config}/GRGPU-alpha6c-Lab" -open
