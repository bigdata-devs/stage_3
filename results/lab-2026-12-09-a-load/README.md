# Run `lab-2026-12-09-a-load`: Design A deployed with the sixth computer, and the base load

First run of the rehearsal of 2026-12-09 (`RUNBOOK.md`, "Rehearsal lab session (2026-12-09)", step
3). It is the first deployment with the **sixth computer**, `pc-1426`, as the load generator
(`loadgen`, `DECISIONS.md` #22): it serves the book mirror and runs `control`, so the laptop only
serves the bundle and receives the results.

| | |
|---|---|
| Date | 2026-12-09, 13:19–13:28 UTC |
| Tag / commit | `lab-2026-12-09` / `8bc801a1d75db70e97f06d5aa1b4c7bbbfb9ca35` (bundle built 2026-12-08T12:21:14Z; every `*/collect.txt`) |
| Cluster file | `deploy/cluster/lab.hosts` as committed in `0902884` (`feat: add the sixth computer to the lab cluster files`): the tag's file plus the line `pc-1426 10.22.146.90 loadgen -`, without `MIRROR_URL`, and `RESULTS_URL` on the laptop's address of that day, `10.195.113.2`. Edited in the room before deploying. |
| Machines | `docs/cluster/inventory.md`, session 2026-12-09 |
| Clocks | `clocks.txt`: all six within 0.005 ms of `pc-1426` (chrony, one source) |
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

| Step | Control output (`pc-1426/`) | Result |
|---|---|---|
| Smoke load | `control-20261209T131917Z.txt` | 20 of 20 indexed, 0 failed, 3.016 s (6.63 books/s) |
| Base load | `control-20261209T132149Z.txt` | 1,000 of 1,000 indexed, 0 failed, **1 min 10.477 s (14.19 books/s)** |
| Snapshot | the four worker logs | snapshot 2 loaded by the four workers at 13:23:35–36: 1,020 books, 6,140,987 postings |
| Query check | `control-20261209T132807Z.txt` | **29 of 29** expected answers, 0 mismatched, every answer from `index_version=2`, served by the four workers |

- During the base load, 15 tasks (8 index, 7 ingest) needed a second attempt at 13:22:19–20, with
  no fault running. All ended `done`, and the check found every book. They show in the
  `retried_tasks` of the later runs of the same cluster (`a-f1`, `a-f1-2`). Why the first
  attempt was lost is left for the analysis of the results (A1 in `PLAN.md`).
- These are single loads, not benchmark figures: no warm-up and no repetitions (statement §4.1).
  `runreport` does not apply: it reads experiment blocks (`block.txt`), and this run has none.

## What went wrong

- **`node.sh control` could not write `dist/control` on `pc-1426`** (`Permission denied`). The
  sampler's bind mount `./dist/samples` had made Docker create `~/boogle/dist` as `root` on every
  machine. Fixed in the room with a `chown` through a container on the six machines, then the loads
  ran. Fixed for good in `f7c819c` (L5).

## Files

One folder per machine: the docker logs, `status.txt`, `collect.txt`, `samples.csv`,
`sampler-meta.txt` and `SHA256SUMS`. `pc-1426/` also has the three control outputs.
