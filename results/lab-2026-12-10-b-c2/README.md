# Run `lab-2026-12-10-b-c2`: Design B with two workers

Second scaling block of Design B in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 4.4, #12 of the queue). Configuration C2: the workers of `pc-1424` and
`pc-1423` were paused with `scripts/node.sh pause`, so `pc-1415` and `pc-1416` serve searches.
Every MongoDB member keeps running, so the data layer is the same as in C4. The pair of
`lab-2026-12-10-a-c2`, with the same batch, `scaling-3`.

| | |
|---|---|
| Date | 2026-12-10, 19:29:06 (second 0) to 19:38:49 UTC |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-b-load`, after `b-c4` |
| Command | `scripts/block.sh scaling lab-2026-12-10-b-c2 pc-1426 scaling-3 deploy/cluster/lab-b.hosts`, on `pc-1426` |
| Settings | levels `1,25,100,200`, 3 repetitions, ramp 10 s, hold 30 s, warm-up 20 s at 25 clients |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Clients | Searches/s | Mean ms | p95 ms | Errors |
|---|---|---|---|---|
| 1 | 30.2 ± 0.2 | 32.9 | 51.1 | 0 % |
| 25 | **200.7 ± 2.5** | 124.4 | 203.3 | 0 % |
| 100 | 197.3 ± 1.0 | 506.8 | 814.6 | 0 % |
| 200 | 195.6 ± 4.4 | 1,022.0 | 1,647.0 | 0 % |

- **Practically the same as C4** (205.9 searches/s at 25 clients): with half the workers, the
  limit is still `boogle-pc-1427-mongo-1`, at 11.2–11.5 CPU cores at 200 clients
  (`resources.csv`). Each of the two workers uses under 1 core.
- **Batch `scaling-3` at 25 clients:** 35 of 35 books visible on both workers, freshness median
  1 ms, max 300 ms. Index throughput 23,691 postings/s. The probe sent 70 queries, with no errors.
- `k6 update` ends with exit 103: expected, `block.sh` stops it once the batch is visible.

## Files

As in `lab-2026-12-10-b-c4`.
