# Run `lab-2026-12-10-b-c3`: Design B with three workers

Fourth Design B block of the fifth lab session (`RUNBOOK.md`, "Fifth lab session (2026-12-10)",
step 4.4, #14 of the queue). Configuration C3: after `b-f1`, which ran with the four workers, the
worker of `pc-1424` was paused with `scripts/node.sh pause`, so `pc-1423`, `pc-1415` and `pc-1416`
serve searches. Every MongoDB member keeps running. The pair of `lab-2026-12-10-a-c3`, with the
same batch, `scaling-2`.

| | |
|---|---|
| Date | 2026-12-10, 20:10:21 (second 0) to 20:20:02 UTC |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-b-load`, after `b-f1` |
| Command | `scripts/block.sh scaling lab-2026-12-10-b-c3 pc-1426 scaling-2 deploy/cluster/lab-b.hosts`, on `pc-1426` |
| Settings | levels `1,25,100,200`, 3 repetitions, ramp 10 s, hold 30 s, warm-up 20 s at 25 clients |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Clients | Searches/s | Mean ms | p95 ms | Errors |
|---|---|---|---|---|
| 1 | 29.5 ± 0.2 | 33.6 | 52.9 | 0 % |
| 25 | **194.0 ± 3.5** | 128.7 | 209.9 | 0 % |
| 100 | 189.8 ± 2.8 | 527.8 | 848.5 | 0 % |
| 200 | 189.7 ± 0.5 | 1,055.3 | 1,699.0 | 0 % |

- **Again limited by `boogle-pc-1427-mongo-1`**, at 11.3–11.4 CPU cores at 200 clients
  (`resources.csv`); each worker uses under 1 core. The searches per second are about 3–6 %
  below C4 and C2. The index holds 55 more books than in `b-c4` (the batches `scaling-3` and
  `fault-1` came in between), which may explain part of it.
- **Batch `scaling-2` at 25 clients:** 35 of 35 books visible on the three workers, freshness
  median 2 ms, max 119 ms. Index throughput 29,363 postings/s. The probe sent 105 queries, with no
  errors.
- `k6 update` ends with exit 103: expected, `block.sh` stops it once the batch is visible.

## Files

As in `lab-2026-12-10-b-c4`.
