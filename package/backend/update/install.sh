#!/bin/sh
set -eu
parent=$1
work=$2
helper=$3
cd /
touch "$work/ready"
while kill -0 "$parent" 2>/dev/null; do sleep 0.2; done
trap 'rm -f -- "$0"' EXIT
"$helper" --apply-staged-maple-update
rm -rf -- "$work"
