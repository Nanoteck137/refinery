#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/../.."

run_luma() {
  if [ -n "${LUMA:-}" ]; then
    "$LUMA" "$@"
  else
    nix run github:nanoteck137/luma -- "$@"
  fi
}

run_luma icon branding/refinery/source.svg \
  --name refinery \
  --gradient '#fde68a@0.097,#d97706@0.669,#78350f@0.944' \
  --gradient-angle 45 \
  --shape circle \
  --padding 16 \
  --fg-color '#fffbeb' \
  --shadow \
  --modules web,ui \
  --output dist/refinery-icons \
  --zip=false \
  --clean

cp dist/refinery-icons/web/favicon.ico web/static/favicon.ico
cp dist/refinery-icons/web/apple-touch-icon.png web/static/apple-touch-icon.png
cp dist/refinery-icons/web/icon-192.png web/static/icon-192.png
cp dist/refinery-icons/web/icon-192-maskable.png web/static/icon-192-maskable.png
cp dist/refinery-icons/web/icon-512.png web/static/icon-512.png
cp dist/refinery-icons/web/icon-512-maskable.png web/static/icon-512-maskable.png
cp dist/refinery-icons/ui/refinery.svg branding/refinery/icon.svg
cp dist/refinery-icons/ui/refinery-512.png branding/refinery/icon-512.png

echo "Wrote web icons to web/static and branding assets to branding/refinery"
