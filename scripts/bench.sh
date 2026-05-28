#!/usr/bin/env bash
set -euo pipefail

mkdir -p .bench

go test ./internal/parser ./internal/pipeline \
  -run '^$' \
  -bench . \
  -benchmem \
  -count=1 \
  -timeout=30m \
  | tee .bench/latest.txt

echo "\n[bench] output saved to .bench/latest.txt"
