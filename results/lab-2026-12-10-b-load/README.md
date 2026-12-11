# Run `lab-2026-12-10-b-load`: Design B deployed, and the base load

First run of Design B in the fifth lab session (`RUNBOOK.md`, "Fifth lab session (2026-12-10)",
steps 3 and 4.1–4.3). After Design A, every machine was brought down and cleaned, and Design B was
deployed from scratch with `deploy/cluster/lab-b.hosts`. Every Design B block of that day (`b-c4` …
`b-base`) runs on this deployment.

| | |
|---|---|
| Date | 2026-12-10, 18:59–19:05 UTC (Design B started at about 18:46) |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster file | `deploy/cluster/lab-b.hosts`, with `RESULTS_URL` on the laptop's address of that day, `10.195.11.252` |
| Machines | `docs/cluster/inventory.md`, session 2026-12-10 |
| Clocks | `clocks.txt` (chrony, read at 14:58–14:59 UTC); `node.sh status` gave a largest `offset_ms` of 1 between the shard members (`pc-1427/status.txt`) |
| Corpus | smoke set (20 books), then base set (1,000 books), from the mirror on `pc-1426` |

## Topology

| Machine | LAN IP | Kind | Roles | What runs there |
|---|---|---|---|---|
| `pc-1427` | 10.22.146.91 | infra | – | gateway, Consul server, Garage, `mongos`, a member of `boogle`, of `boogle-rs1` and of the config servers |
| `pc-1424` | 10.22.146.88 | worker | ingestion, indexing, search | worker, Consul agent, `mongos`, a member of `boogle` and of the config servers |
| `pc-1423` | 10.22.146.87 | worker | ingestion, indexing, search | worker, Consul agent, `mongos`, a member of `boogle` and of the config servers |
| `pc-1415` | 10.22.146.79 | worker | ingestion, indexing, search | worker, Consul agent, `mongos`, a member of `boogle-rs1` |
| `pc-1416` | 10.22.146.80 | worker | ingestion, indexing, search | worker, Consul agent, `mongos`, a member of `boogle-rs1` |
| `pc-1426` | 10.22.146.90 | loadgen | – | book mirror, Consul agent, `mongos`, `control` (one-shot) |

The postings are split at the term `lentement`: the lower half on the shard `boogle` (zone
`postings-lower`), the upper half on `boogle-rs1` (zone `postings-upper`), with the balancer off
(`docs/design_b.md`). Every machine also runs the resource sampler (`samples.csv`).

## Results

| Step | Control output (`pc-1426/`) | Result |
|---|---|---|
| Smoke load | `control-20261210T185910Z.txt` | 20 of 20 indexed, 0 failed, 4.025 s (4.97 books/s) |
| Base load | `control-20261210T185938Z.txt` | 1,000 of 1,000 indexed, 0 failed, **2 min 14.127 s (7.46 books/s)** |
| Index placement | `pc-1427/status.txt` | 3,071,518 postings on `boogle` and 2,921,308 on `boogle-rs1`: 5,992,826 in all |
| Query check | `control-20261210T190519Z.txt` | **29 of 29** expected answers, 0 mismatched, `books=1020` |

- **Threads per worker (§2.1):** each worker logs `ingest_workers=8 max_concurrent_updates=8
  gomaxprocs=8 num_cpu=8` at start.
- Design A's snapshot of the same 1,020 books held 6,140,987 postings (`lab-2026-12-10-a-load`),
  2.4 % more than Design B's collections. Both give the same 29 answers. Left for the analysis of
  the results.
- These are single loads, not benchmark figures: no warm-up and no repetitions (statement §4.1).

## What went wrong

- **The primary of `boogle-rs1`, the MongoDB member on `pc-1415`, crashed during the base load**,
  with no fault injected. At 19:01:12.724 WiredTiger stopped it with `encountered an
  illegal file format or internal value` on an index file, then `WT_PANIC` and a fatal assertion
  (`pc-1415/boogle-pc-1415-mongo-rs1-1.txt.gz`). Docker restarted the container (`restart:
  unless-stopped`); it recovered from its last checkpoint, came back at 19:01:14 and took the
  primary role back at 19:01:34 (its priority is 2). In between, `pc-1427`'s member of
  `boogle-rs1` was primary.
- **Effect on the load:** 2 index tasks that were writing to `boogle-rs1` at that moment (books
  66337 and 66426, on `pc-1415` and `pc-1416`) failed with `Write results unavailable`. `pc-1424`
  claimed them again at 19:01:43 and both ended `done`. They are the 2 `retried_tasks` that the
  reconciliations of the later Design B runs show before their own. No book was lost: the check
  gave 29 of 29 and every later reconciliation found all books intact.
- The same member crashed again in `lab-2026-12-11-b-load`, with a segmentation fault. Both times
  it was the same machine and the same container, during the base load. The cause is not known:
  it may be the machine or MongoDB itself. Left for the analysis of the results.

## Video

Scene 6 of `docs/video_script.md` (Design B deployed) was filmed during this run.

## Files

One folder per machine: the docker logs (one per MongoDB process), `status.txt`, `collect.txt`,
`samples.csv`, `sampler-meta.txt` and `SHA256SUMS`. `pc-1426/` also has the three control
outputs, and `pc-1427/status.txt` has the replica sets, the shards and the index placement.
