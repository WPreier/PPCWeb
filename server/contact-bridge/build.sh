#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
VER="$(tr -d '\r\n' < ../../VERSION 2>/dev/null || echo dev)"
go mod tidy
go build -ldflags "-X main.Version=${VER}" -o ppc-contact .
echo "built ./ppc-contact (${VER})"
./ppc-contact -version 2>/dev/null || true
