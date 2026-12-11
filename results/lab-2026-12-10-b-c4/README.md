# Run `lab-2026-12-10-b-c4`: Design B with four workers

First scaling block of Design B in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 4.4, #11 of the queue). Configuration C4: the four workers serve searches.
The pair of `lab-2026-12-10-a-c4`, with the same batch, `scaling-1`.

| | |
|---|---|
| Date | 2026-12-10, 19:12:15 (second 0) to 19:22:00 UTC |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-b-load`, right after it: 1,020 books |
| Command | `scripts/block.sh scaling lab-2026-12-10-b-c4 pc-1426 scaling-1 deploy/cluster/lab-b.hosts`, on `pc-1426` |
| Settings | levels `1,25,100,200`, 3 repetitions, ramp 10 s, hold 30 s, warm-up 20 s at 25 clients |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Clients | Searches/s | Mean ms | p95 ms | Errors |
|---|---|---|---|---|
| 1 | 30.2 ± 0.7 | 32.8 | 50.8 | 0 % |
| 25 | **205.9 ± 2.2** | 121.2 | 199.1 | 0 % |
| 100 | 202.1 ± 2.8 | 494.7 | 801.1 | 0 % |
| 200 | 201.7 ± 2.5 | 991.3 | 1,611.0 | 0 % |

- **Saturated from 25 clients on:** the searches per second stay at about 200 and the latency
  grows with the clients (Little's law gives 1.00). The capacity that keeps the p95 under 500 ms
  is 205.9 searches/s at 25 clients.
- **The limit is one MongoDB process on `pc-1427`.** At 200 clients, `boogle-pc-1427-mongo-1`
  (the primary of the shard `boogle`) uses 11.4 CPU cores of the machine's 12, and the machine
  12.0. Each worker uses under 1 core, and `pc-1415`, the primary of `boogle-rs1`, 1.0
  (`resources.csv`). Searches are read from the primaries.
- **Both halves are equally slow:** at 25 clients, searches whose words are all in the upper half
  (`boogle-rs1`) have a mean of 124.8 ms, and those in the lower half 116.2 ms (`summary.md`,
  "Latency by Design B shard"). So `pc-1427`'s member of `boogle` is not loaded only by the lower
  half of the postings. Left for the analysis of the results.
- **Batch `scaling-1` at 25 clients:** 35 of 35 books visible on the four workers, freshness
  median 4 ms, max 77 ms: in Design B a book is searchable as soon as it is indexed. Index
  throughput 19,122 postings/s. The probe sent 140 queries, with no errors.
- `k6 update` ends with exit 103: expected, `block.sh` stops it once the batch is visible.

## Files

- `pc-1426/`: `block.txt`, the k6 outputs (`k6-*.csv`, `.json`, `.txt`; the per-request
  `k6-*-raw.csv.gz`), the control output of the batch, and the machine's logs and samples.
- One folder per machine: the docker logs (one per MongoDB process), `status.txt`, `collect.txt`,
  `samples.csv`, `sampler-meta.txt` and `SHA256SUMS`.
- `clocks.txt`: the offsets of the session (see `lab-2026-12-10-b-load`).
