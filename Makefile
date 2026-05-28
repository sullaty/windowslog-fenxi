.PHONY: bench bench-pprof bench-check

bench:
	./scripts/bench.sh

bench-pprof:
	./scripts/pprof.sh

bench-check: bench
	./scripts/check_bench_thresholds.sh .bench/latest.txt
