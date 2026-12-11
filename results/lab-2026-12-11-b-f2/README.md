# Run `lab-2026-12-11-b-f2`: F2 in Design B, two machines down at once

Fault block of Design B in the reserve lab session (`RUNBOOK.md`, "Reserve lab session
(2026-12-11)", step 4). It replaces #16 of Thursday's queue, `lab-2026-12-10-b-f2`, which was not
run. 25 clients search for 8 min, the batch `fault-2` (20 books) is sent at second 59, and
`pc-1424` and `pc-1416` are killed at second 60 and restored at second 180. The pair of
`lab-2026-12-10-a-f2`.

| | |
|---|---|
| Date | 2026-12-11, second 0 at 09:48:01 UTC; block to about 09:56:19 |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-11-b-load`, right after it: 1,180 books, the index state Thursday's `b-f2` would have had. The four workers serve |
| Command | `scripts/block.sh fault lab-2026-12-11-b-f2 pc-1426 fault-2 pc-1424,pc-1416 deploy/cluster/lab-b.hosts`, on `pc-1426` |
| Fault induced | **process stop**, both started at **09:49:01.002–.003** by `scripts/fault.sh kill ... --at`: on `pc-1424` its worker, Consul agent, `mongos`, member of `boogle` and member of the config servers; on `pc-1416` its worker, Consul agent, `mongos` and member of `boogle-rs1`. Both restored at 09:51:01.003; healthy at 09:51:07.395 (`pc-1416`) and 09:51:07.547 (`pc-1424`) (`*/fault-*.txt`) |
| Declared limit | **at Design B's declared limit**: 2 of the 5 machines, one of each pair (`docs/design_b.md`, #3). Each replica set loses one member of three and keeps its majority. The members lost were secondaries, so no election took place |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Window | Searches | Failed | Timed out | p95 ms |
|---|---|---|---|---|
| before the fault (60 s) | 10,971 | 0 | 0 | 224.9 |
| down (120 s) | 21,363 | 0 | 0 | 233.5 |
| recovering (6.5 s) | 1,180 | 0 | 0 | 225.1 |
| after (306 s) | 54,263 | 0 | 0 | 229.5 |

- **Availability:** no failed or timed-out search, and no second without service. The gateway
  retried 18 searches on another instance (10 first sent to `pc-1416`, 8 to `pc-1424`), in seconds
  60, 65 and 180.
- **Routing**, from the gateway log: 4 → 3 → 2 instances at 09:49:06.1 and 09:49:07.9 (5.1 and
  6.9 s after the kill), and back to 4 at 09:51:06.0, 1.5 s before the last machine passed its
  health checks. (`summary.md` has no gateway column, for the reason given in
  `lab-2026-12-10-a-f2`.)
- **Takeover:** 9 index tasks held by the two machines were claimed again at 09:49:30, 29 s after
  the kill: 3 by `pc-1415` and 6 by `pc-1423`. All ended `done`. With the 3 of `b-load`, they are
  the 12 `retried_tasks` of the reconciliations.
- **Integrity:** 1,200 books intact during and after the fault: none lost, corrupt, duplicated or
  stale.
- **Batch `fault-2`:** 20 of 20 visible on every worker, freshness median 1 ms. The probe sent 127
  queries; its 47 errors were all queries to the two failed machines (27 to `pc-1416`, 20 to
  `pc-1424`).
- **Searches per second** at 25 clients: about 178–183 in every window. The limit is still
  `pc-1427`'s member of `boogle` (the machine at 11.9 CPU cores of 12), so losing two workers
  does not lower it.

## Files

As in `lab-2026-12-10-b-f1`, with one `fault-*.txt` in each failed machine's folder.
