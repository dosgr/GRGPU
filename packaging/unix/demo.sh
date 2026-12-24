#!/bin/sh
cd "$(dirname "$0")" || exit 1
printf 'Run two temporary loopback CPU peers for a local render test? [y/N] '
read -r answer
case "$answer" in Y|y) exec ./grgpu -dir data demo;; esac
