#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: $0 <version>"
  echo "Example: $0 v0.2.0"
  exit 1
fi

VERSION="$1"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ARTIFACT_DIR="$ROOT_DIR/dist/$VERSION"

cd "$ROOT_DIR"

test -f sdk/android/gradlew
mkdir -p "$ARTIFACT_DIR"

ANDROID_HOME="${ANDROID_HOME:-$HOME/Library/Android/sdk}" \
  ./sdk/android/gradlew -p sdk/android clean test assembleRelease

(cd sdk/ios && swift test)

cp sdk/android/build/outputs/aar/yanhuang-android-sdk-release.aar "$ARTIFACT_DIR/yanhuang-android-sdk-$VERSION.aar"

(
  cd sdk
  zip -r "$ARTIFACT_DIR/yanhuang-ios-sdk-$VERSION.zip" ios/Package.swift ios/Sources ios/Tests ios/README.md
)

(
  cd "$ARTIFACT_DIR"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "yanhuang-android-sdk-$VERSION.aar" "yanhuang-ios-sdk-$VERSION.zip" > SHA256SUMS.txt
  else
    shasum -a 256 "yanhuang-android-sdk-$VERSION.aar" "yanhuang-ios-sdk-$VERSION.zip" > SHA256SUMS.txt
  fi
)

echo "Release artifacts are available in: $ARTIFACT_DIR"
