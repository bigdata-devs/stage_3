# Run `lab-2026-12-10-b-base`: Design B with one worker

Fourth scaling block, and fifth block, of Design B in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 4.4, #15 of the queue). Design B in the base configuration: one search worker,
`pc-1416`. The other three workers were paused with `scripts/node.sh pause` (`pc-1424` before
`b-c3`, then `pc-1423` and `pc-1415`), so their MongoDB members kept running.

| | |
|---|---|
| Date | 2026-12-10, 20:24:38 (second 0) to 20:34:24 UTC |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | `deploy/cluster/lab-b.hosts`; the deployment of `lab-2026-12-10-b-load`, after `b-c4`, `b-c2`, `b-f1` and `b-c3` |
| Command | `scripts/block.sh scaling lab-2026-12-10-b-base pc-1426 scaling-4 deploy/cluster/lab-b.hosts`, on `pc-1426` |
| Settings | levels `1,25,100,200`, 3 repetitions, ramp 10 s, hold 30 s, warm-up 20 s at 25 clients |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Clients | Searches/s | Mean ms | p95 ms | Errors |
|---|---|---|---|---|
| 1 | 29.2 ± 0.9 | 34.0 | 52.9 | 0 % |
| 25 | 188.8 ± 2.7 | 132.3 | 214.8 | 0 % |
| 100 | 185.2 ± 2.1 | 540.0 | 863.2 | 0 % |
| 200 | (22,078 answers/s) | — | — | **99.36 %** |

- Up to 100 clients the block matches `b-c4`, `b-c2` and `b-c3` (about 190–200 searches/s): the
  limit of Design B is the MongoDB primary of the lower shard on `pc-1427`, not the workers.
- **Batch `scaling-4` at 25 clients:** 35 of 35 books visible on `pc-1416`, freshness median 1 ms.

## The 200-client level: the only instance leaves the routing pool

At 200 clients, 99.36 % of the requests failed, in all three repetitions. The 22,078 answers/s are
fast refusals, not searches.

What the logs show:

- **Gateway (`pc-1427/boogle-pc-1427-nginx-1.txt.gz`):** 2,257,060 answers `503` with
  `request_time=0.000`, `served_by=-`, and the error `no live upstreams while connecting to
  upstream`; 81,194 answers `200`.
- **Routing pool:** the gateway logged 46 `[GATEWAY] routing membership` lines, alternating between
  `search_replicas=[]` and `search_replicas=[10.22.146.80:7000]` every 2–3 s. They appear only in
  the three 200-client levels (from 20:27:32, 20:30 and 20:33), and never in `b-c4`.
- **Consul (`pc-1416/boogle-pc-1416-consul-1.txt.gz`):** `Check is now critical:
  check=boogle-search-pc-1416-ready` at each exit from the pool.

The mechanism is a feedback loop:

1. The readiness probe of a Design B search instance queries MongoDB (`cmd/worker/health.go`:
   `datamart` and `published_index`). Its budget is 800 ms (`health.DefaultProbeBudget`). Consul
   checks it every 2 s with a 1 s timeout (`internal/consul/agent.go`).
2. At 200 clients each search takes about 1 s, so the probe's query does not answer in time. The
   check turns critical, and the gateway removes the only instance.
3. With an empty pool, the gateway refuses every request at once. The load on MongoDB falls, the
   next check passes, the instance comes back, and the 200 clients overload it again.

Likely cause of step 2, **not verified**: the worker does not set the MongoDB driver's pool size
(`internal/mongodb/client.go`), so it uses the driver default of 100 connections. With 200
concurrent searches, the probe's query waits for a free connection. This fits every scaling block
of Design B: with 100 clients and one worker, or 200 clients spread over two to four workers, no
worker has more than 100 concurrent searches, and the pool never changed.

## What it means for the report

- A limit of Design B: under overload, the readiness probe shares the MongoDB connections with the
  searches. An overloaded instance then looks unready, and with one instance the service oscillates
  between serving and refusing. Design A's probe checks the snapshot held in memory, so it cannot
  fail this way.
- What could change it, not tested: give the probe its own connection or a larger pool, or make
  the probe independent of the search load.
- The code was not changed during the experiments, so that Design B is the same in every run.

## Files

- `pc-1426/`: `block.txt`, the k6 outputs (`k6-*.csv`, `.json`, `.txt`), the control output of the
  batch, and the machine's logs and samples.
- One folder per machine: the docker logs, `status.txt`, `collect.txt`, `samples.csv`,
  `sampler-meta.txt` and `SHA256SUMS`.

## Large files

1 files (99 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-10` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-10 --pattern 'lab-2026-12-10-b-base.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-10-b-base/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-10-b-base/$path"; done
```

| File | MB |
|---|---|
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 99 |
