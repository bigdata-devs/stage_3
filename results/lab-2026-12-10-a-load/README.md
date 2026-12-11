# Run `lab-2026-12-10-a-load`: Design A deployed, and the base load

First run of the fifth lab session (`RUNBOOK.md`, "Fifth lab session (2026-12-10)", steps 1 and
2.1–2.3). Design A is deployed on the six lab computers and loaded with the smoke and base sets.
Every scaling and fault block of Design A that day (`a-c4` … `a-f3`) runs on this deployment.

| | |
|---|---|
| Date | 2026-12-10, 15:11–15:26 UTC |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster file | `deploy/cluster/lab.hosts`, with `RESULTS_URL` on the laptop's address of that day, `10.195.11.252` (edited in the room before serving the bundle) |
| Machines | `docs/cluster/inventory.md`, session 2026-12-10 |
| Clocks | `clocks.txt`: all six within 0.008 ms of `pc-1426` (chrony, one source, read at 14:58–14:59 UTC) |
| Corpus | smoke set (20 books), then base set (1,000 books), from the mirror on `pc-1426` |

## Topology

| Machine | LAN IP | Kind | Roles | What runs there |
|---|---|---|---|---|
| `pc-1427` | 10.22.146.91 | infra, `data` | – | gateway, Consul server, Garage, MongoDB member |
| `pc-1424` | 10.22.146.88 | worker, `data` | ingestion, indexing, search | worker, Consul agent, MongoDB member |
| `pc-1423` | 10.22.146.87 | worker, `data` | ingestion, indexing, search | worker, Consul agent, MongoDB member |
| `pc-1415` | 10.22.146.79 | worker | ingestion, indexing, search | worker, Consul agent |
| `pc-1416` | 10.22.146.80 | worker | ingestion, indexing, search | worker, Consul agent |
| `pc-1426` | 10.22.146.90 | loadgen | – | book mirror, Consul agent, `control` (one-shot) |

Every machine also runs the resource sampler (`samples.csv`).

## Results

| Step | Control output | Result |
|---|---|---|
| Smoke load | `pc-1426/control-20261210T151119Z.txt` | 20 of 20 indexed, 0 failed, 3.017 s (6.63 books/s) |
| Base load | `pc-1426/control-20261210T151143Z.txt` | 1,000 of 1,000 indexed, 0 failed, **1 min 14.612 s (13.40 books/s)** |
| Snapshot | the four worker logs | snapshot 2 loaded by the four workers at 15:13:33–35: 1,020 books, 6,140,987 postings |
| Query check | `pc-1427/control-20261210T152550Z.txt` | **29 of 29** expected answers, 0 mismatched, every answer from `index_version=2` |

- No task needed a second attempt during the loads (no `attempt=2` in any worker log).
- **Threads per worker (§2.1):** each worker logs `ingest_workers=8 max_concurrent_updates=8
  gomaxprocs=8 num_cpu=8` at start (`[WORKER] concurrency`). The later blocks do not hold this
  line, because each send covers only its own run.
- These are single loads, not benchmark figures: no warm-up and no repetitions (statement §4.1).
  `runreport` does not apply: it reads experiment blocks (`block.txt`), and this run has none.

## What went wrong

- **The query check ran on `pc-1427` instead of `pc-1426`.** It is read-only and goes through
  the same gateway, so it checks the same thing. It was not run again on `pc-1426`, so as not
  to add load just before `a-c4`. `node.sh control` started its container on `pc-1427` with a
  network named `boogle-pc-1426_default`. That network was removed by hand and no container was
  left over. Its output is in `pc-1427/`, not `pc-1426/`.

## Video

Scenes 1–3 of `docs/video_script.md` come from this run. Scene 2 (Design A deployed, with its
routing pool) was filmed after the base load, not before it: in Design A the routing pool is empty
until the first snapshot is loaded.

## Files

One folder per machine: the docker logs, `status.txt`, `collect.txt`, `samples.csv`,
`sampler-meta.txt` and `SHA256SUMS`. `pc-1426/` also has the two load outputs, and `pc-1427/` the
query check.
