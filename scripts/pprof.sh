#!/usr/bin/env bash
set -euo pipefail

mkdir -p .bench/pprof

echo "[1/3] CPU profile parser..."
go test ./internal/parser -run '^$' -bench BenchmarkParseLine -benchmem -cpuprofile .bench/pprof/parser.cpu.out -count=1

echo "[2/3] MEM profile parser..."
go test ./internal/parser -run '^$' -bench BenchmarkParseLine -benchmem -memprofile .bench/pprof/parser.mem.out -count=1

echo "[3/3] MEM profile pipeline..."
go test ./internal/pipeline -run '^$' -bench BenchmarkProcess -benchmem -memprofile .bench/pprof/pipeline.mem.out -count=1

echo "\nUse commands:"
echo "  go tool pprof -top .bench/pprof/parser.mem.out"
echo "  go tool pprof -alloc_space .bench/pprof/pipeline.mem.out"
echo "  go tool pprof -http=:8080 .bench/pprof/parser.mem.out"
