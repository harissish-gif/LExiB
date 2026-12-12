#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")"
mkdir -p dist
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags '-s -w -H windowsgui' -o dist/LexiB.exe .
printf '%s\n' 'Created dist/LexiB.exe (uses local data/).'
