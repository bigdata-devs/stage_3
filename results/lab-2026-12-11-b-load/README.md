# Run `lab-2026-12-11-b-load`: Design B deployed again, loaded to Thursday's state

First run of the reserve lab session (`RUNBOOK.md`, "Reserve lab session (2026-12-11)", steps 1
and 3). Thursday's session ended before `b-f2` and `b-f3`, so on Friday Design B was deployed again
from empty machines and brought to the index state those two blocks would have had on Thursday:
the smoke and base sets, then the five update batches that Design B ran on Thursday, in the same
order. `b-f2`, `b-f3` and `b-f4` run on this deployment.

| | |
|---|---|
| Date | 2026-12-11, 09:32–09:40 UTC (Design B started at about 09:25) |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`): the same bundle as Thursday |
| Cluster file | `deploy/cluster/lab-b.hosts`, with `RESULTS_URL` on the laptop's address of that day, `10.195.34.124` |
| Machines | the same six as on Thursday (`lab-2026-12-10-b-load`), the same topology |
| Clocks | `clocks.txt`: all six within 0.003 ms of `pc-1426` (chrony, one source, read at 09:21–09:22 UTC); `node.sh status` gave a largest `offset_ms` of 1 between the shard members |
| Corpus | smoke set (20 books), base set (1,000 books), then the batches `scaling-1`, `scaling-3`, `fault-1`, `scaling-2` and `scaling-4` (160 books): 1,180 books |

## Results

| Step | Control output (`pc-1426/`) | Result |
|---|---|---|
| Smoke load | `control-20261211T093248Z.txt` | 20 of 20 indexed, 0 failed, 3.02 s (6.62 books/s) |
| Base load | `control-20261211T093309Z.txt` | 1,000 of 1,000 indexed, 0 failed, 1 min 49.838 s (9.10 books/s) |
| Query check | `control-20261211T093652Z.txt` | **29 of 29** expected answers, 0 mismatched, `books=1020` |
| `scaling-1` | `control-20261211T093823Z.txt` | 35 of 35 visible on the four workers, freshness median 4 ms |
| `scaling-3` | `control-20261211T093852Z.txt` | 35 of 35, freshness median 4 ms |
| `fault-1` | `control-20261211T093910Z.txt` | 20 of 20, freshness median 2 ms |
| `scaling-2` | `control-20261211T093929Z.txt` | 35 of 35, freshness median 6 ms |
| `scaling-4` | `control-20261211T093944Z.txt` | 35 of 35, freshness median 7 ms |
| Index placement | `pc-1427/status.txt` | 3,512,424 postings on `boogle` and 3,274,576 on `boogle-rs1`, with 1,180 books |

- Each batch ran alone, with no searches running, so its freshness is not comparable with the
  batches of the scaling blocks. It only brings the index to Thursday's state.
- **The base load is not a figure for the report:** Thursday's (`lab-2026-12-10-b-load`, 7.46
  books/s) is the one paired with Design A. This one ran faster, 9.10 books/s, on a fresh cluster.

## What went wrong

- **The primary of `boogle-rs1`, the MongoDB member on `pc-1415`, crashed again during the base
  load**, as on Thursday (`lab-2026-12-10-b-load`), with no fault injected. This time it was a
  segmentation fault, at 09:33:23.778 (`Got signal: 11`,
  `pc-1415/boogle-pc-1415-mongo-rs1-1.txt.gz`). `pc-1427`'s member became primary at 09:33:36.7.
  Docker restarted the container at 09:33:46, and it took the primary role back at 09:34:00.6.
- **Effect on the load:** 3 index tasks (books 21198, 22148 and 22215), claimed at 09:33:23–24 by
  `pc-1416` and `pc-1424`, waited 13 s for `boogle-rs1` and failed at 09:33:36.7 with `Write
  results unavailable`. They were claimed again at 09:34:54.9 by `pc-1416`, `pc-1424` and
  `pc-1415`, and all three ended `done`. They are the 3 `retried_tasks` that the reconciliations
  of `b-f2` show before their own. No book was lost: the check gave 29 of 29.

## Files

As in `lab-2026-12-10-b-load`. `pc-1426/` has the eight control outputs.
