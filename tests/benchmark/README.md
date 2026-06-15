# Benchmark targets

Reference host: Linux, 1 vCPU, 512 MB RAM, local SSD.

- Idle RSS below 64 MB.
- Loaded RSS below 200 MB.
- Sustain 100,000 jobs per day.
- Sustain a 50 no-op jobs/second burst for ten minutes without losing an
  acknowledged job.

Results must include Qlytt version, Go version, database filesystem, payload
size, worker concurrency, p50/p95/p99 latency, CPU, RSS, and database size.
