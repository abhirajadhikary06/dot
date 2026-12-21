#!/bin/sh
# Builds build/dot.exe (amd64) and build/dot-arm64.exe (arm64).
#
# Default: no cgo, no C toolchain needed (Gio and the pen hook use only
# syscalls); the microphone is unavailable on these builds.
#
# With WINDOWS_AUDIO=1: dot.exe is built with cgo against the MinGW
# toolchain and the Windows Opus libraries in WINDOWS_PREFIX (default
# /tmp/win32), so it has microphone audio in live rooms. The arm64 binary
# always stays cgo-free (no microphone there yet).
set -eu
cd "$(dirname "$0")/.."
# The version the app reports (and compares with new releases).
VERSION=${VERSION:-$(git describe --tags --abbrev=0 2>/dev/null | sed 's/^v//')}
VERSION=${VERSION:-0.0.0}
mkdir -p build
go run ./tools/winres -version "$VERSION" # the icon and name Windows shows

LDFLAGS="-s -w -H windowsgui -X dot/internal/update.Version=${VERSION}"

if [ "${WINDOWS_AUDIO:-0}" = "1" ]; then
	# Microphone build: cgo with MinGW and the Windows Opus libraries.
	export CC=x86_64-w64-mingw32-gcc
	export PKG_CONFIG_PATH="${WINDOWS_PREFIX:-/tmp/win32}/lib/pkgconfig"
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="$LDFLAGS" -o build/dot.exe ./cmd/dot
else
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="$LDFLAGS" -o build/dot.exe ./cmd/dot
fi

CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -ldflags="$LDFLAGS" -o build/dot-arm64.exe ./cmd/dot
echo "Built build/dot.exe and build/dot-arm64.exe"
