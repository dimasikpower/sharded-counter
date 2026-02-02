# Sharded Atomic Counter

A high-throughput, thread-safe HTTP counter in Go that minimizes contention using **sharded atomic counters** and **cache-line padding** to avoid false sharing.

Designed to demonstrate low-level performance awareness — even though it's not an HFT system, it applies the same principles used in high-frequency and high-load environments.

## ✨ Features

- **Sharded atomic counters** — reduces CPU cache contention under high concurrency.
- **Cache-line padding** — each counter is aligned to a 64-byte boundary to prevent false sharing.
- **Zero external dependencies** — uses only Go standard library.
- **Graceful shutdown** — handles SIGINT/SIGTERM correctly.
- **Benchmarked with `wrk`** — includes real-world performance metrics.

## 🚀 Quick Start

```bash
go run cmd/server/main.go
```

## Performance (WSL2 on Windows, Intel i7)

| Metric          | Value        |
|-----------------|--------------|
| Requests/sec    | ~39,000      |
| Avg Latency     | ~42 ms       |
| Connections     | 1000         |
| Threads         | 16           |

> Note: Performance is limited by WSL2 network overhead. On native Linux, expect >150k RPS.