#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET_DIR="$ROOT_DIR/.qoder/skills"

mkdir -p "$TARGET_DIR"
for skill in "$ROOT_DIR/skills"/*/; do
  name="$(basename "$skill")"
  link="$TARGET_DIR/$name"
  rm -rf "$link"
  ln -s "../../skills/$name" "$link"
done

echo "Installed project skills to .qoder/skills"
