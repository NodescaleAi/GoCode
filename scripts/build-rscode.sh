#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RS_DIR="$ROOT/native/rscode"
UPSTREAM_DIR="$ROOT/upstream"

for tool in git cargo bun node npx zig; do
  command -v "$tool" >/dev/null 2>&1 || {
    echo "Missing required tool: $tool" >&2
    exit 1
  }
done

if [[ ! -f "$RS_DIR/native/Cargo.toml" ]]; then
  git -C "$ROOT" submodule update --init --recursive
fi

if [[ ! -d "$UPSTREAM_DIR/.git" ]]; then
  git clone --branch 1.151.0 --depth 1 https://github.com/microsoft/vscode "$UPSTREAM_DIR"
fi

(
  cd "$UPSTREAM_DIR"
  npx -y pnpm@12.26.0 install
  npx -y pnpm@12.26.0 run compile
)

if ! cargo gc --version >/dev/null 2>&1; then
  cargo install cargo-gc --version 0.2.0 --locked
fi

(
  cd "$RS_DIR"
  bun port/tools/build/build-exthost
  cd native
  VSCODE_SRC="$UPSTREAM_DIR" cargo gc build --release -p app
)

echo "Rust workbench built: $RS_DIR/native/target/release/rscode"
