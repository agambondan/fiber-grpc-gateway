#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BIN_NAME=${BIN_NAME:-fgwgen}
VERSION=${VERSION:-0.1.0}
OUT_DIR=${OUT_DIR:-"$ROOT_DIR/dist"}
ARCH=${ARCH:-""}
DEB_TEMPLATE_DIR=${DEB_TEMPLATE_DIR:-"$ROOT_DIR/packaging/deb"}

if command -v dpkg >/dev/null 2>&1; then
  ARCH=${ARCH:-$(dpkg --print-architecture)}
else
  ARCH=${ARCH:-amd64}
fi

STAGING="$OUT_DIR/deb/${BIN_NAME}_${VERSION}"
rm -rf "$STAGING"
mkdir -p "$STAGING/DEBIAN" "$STAGING/usr/bin"

cd "$ROOT_DIR"
go build -o "$STAGING/usr/bin/$BIN_NAME" ./cmd/fgwgen

cat > "$STAGING/DEBIAN/control" <<CONTROL
Package: $BIN_NAME
Version: $VERSION
Section: utils
Priority: optional
Architecture: $ARCH
Maintainer: Generator Team <dev@example.com>
Description: Fiber gRPC Gateway project generator
CONTROL

if [[ -f "$DEB_TEMPLATE_DIR/postinst" ]]; then
  cp "$DEB_TEMPLATE_DIR/postinst" "$STAGING/DEBIAN/postinst"
  chmod 755 "$STAGING/DEBIAN/postinst"
fi

if [[ -f "$DEB_TEMPLATE_DIR/prerm" ]]; then
  cp "$DEB_TEMPLATE_DIR/prerm" "$STAGING/DEBIAN/prerm"
  chmod 755 "$STAGING/DEBIAN/prerm"
fi

mkdir -p "$OUT_DIR"
dpkg-deb --build "$STAGING" "$OUT_DIR/${BIN_NAME}_${VERSION}_${ARCH}.deb"

echo "Built: $OUT_DIR/${BIN_NAME}_${VERSION}_${ARCH}.deb"
