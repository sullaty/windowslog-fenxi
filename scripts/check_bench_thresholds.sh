#!/usr/bin/env bash
set -euo pipefail

REPORT_FILE="${1:-.bench/latest.txt}"
[ -f "$REPORT_FILE" ] || { echo "bench report not found: $REPORT_FILE"; exit 2; }

# 门槛（可按项目基线调整）
MAX_NS_OP_PARSE=3000
MAX_ALLOCS_PARSE=15
MIN_MBPS_PARSE=40

MAX_NS_OP_PIPE=20000000
MAX_ALLOCS_PIPE=40
MIN_MBPS_PIPE=400

parse_line=$(rg '^BenchmarkParseLine-\d+' "$REPORT_FILE" || true)
process_line=$(rg '^BenchmarkProcess-\d+' "$REPORT_FILE" || true)

[ -n "$parse_line" ] || { echo "missing BenchmarkParseLine line"; exit 2; }
[ -n "$process_line" ] || { echo "missing BenchmarkProcess line"; exit 2; }

parse_ns=$(awk '{print $(NF-5)}' <<<"$parse_line")
parse_allocs=$(awk '{print $(NF-1)}' <<<"$parse_line")
parse_mbps=$(awk '{print $NF}' <<<"$parse_line")

pipe_ns=$(awk '{print $(NF-5)}' <<<"$process_line")
pipe_allocs=$(awk '{print $(NF-1)}' <<<"$process_line")
pipe_mbps=$(awk '{print $NF}' <<<"$process_line")

fail=0

awk -v v="$parse_ns" -v m="$MAX_NS_OP_PARSE" 'BEGIN{exit !(v<=m)}' || { echo "FAIL Parse ns/op: $parse_ns > $MAX_NS_OP_PARSE"; fail=1; }
awk -v v="$parse_allocs" -v m="$MAX_ALLOCS_PARSE" 'BEGIN{exit !(v<=m)}' || { echo "FAIL Parse allocs/op: $parse_allocs > $MAX_ALLOCS_PARSE"; fail=1; }
awk -v v="$parse_mbps" -v m="$MIN_MBPS_PARSE" 'BEGIN{exit !(v>=m)}' || { echo "FAIL Parse MB/s: $parse_mbps < $MIN_MBPS_PARSE"; fail=1; }

awk -v v="$pipe_ns" -v m="$MAX_NS_OP_PIPE" 'BEGIN{exit !(v<=m)}' || { echo "FAIL Pipeline ns/op: $pipe_ns > $MAX_NS_OP_PIPE"; fail=1; }
awk -v v="$pipe_allocs" -v m="$MAX_ALLOCS_PIPE" 'BEGIN{exit !(v<=m)}' || { echo "FAIL Pipeline allocs/op: $pipe_allocs > $MAX_ALLOCS_PIPE"; fail=1; }
awk -v v="$pipe_mbps" -v m="$MIN_MBPS_PIPE" 'BEGIN{exit !(v>=m)}' || { echo "FAIL Pipeline MB/s: $pipe_mbps < $MIN_MBPS_PIPE"; fail=1; }

if [ "$fail" -eq 1 ]; then
  echo "Benchmark thresholds check failed"
  exit 1
fi

echo "Benchmark thresholds check passed"
