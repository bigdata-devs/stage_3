# Run `lab-2026-12-10-b-f1`: F1 in Design B, one machine down

First fault block of Design B in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 4.4, #13 of the queue). Before it, `pc-1424` and `pc-1423` were resumed with
`scripts/node.sh resume`, so the four workers serve. 25 clients search for 8 min, the batch
`fault-1` (20 books) is sent at second 59, and `pc-1424` is killed at second 60 and restored at
second 180 (`DECISIONS.md` #28). The pair of `lab-2026-12-10-a-f1`.

| | |
|---|---|
| Date | 2026-12-10, second 0 at 19:52:09 UTC; block from 19:50:09 to 20:00:26 |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-b-load`, after `b-c2` and the two resumes |
| Command | `scripts/block.sh fault lab-2026-12-10-b-f1 pc-1426 fault-1 pc-1424 deploy/cluster/lab-b.hosts`, on `pc-1426` |
| Fault induced | **process stop** of every container of `pc-1424` except the sampler: worker, Consul agent, `mongos`, its member of `boogle` and its member of the config servers, by `scripts/fault.sh kill ... --at`. Started **19:53:09.003**, restored at 19:55:09.003, healthy at 19:55:15.589. Down 126.6 s (`pc-1424/fault-pc-1424.txt`) |
| Declared limit | within Design B's declared limit: up to 2 of the 5 machines, without `pc-1427`, at most one of each pair (`docs/design_b.md`, #3). Both MongoDB members of `pc-1424` were secondaries, so no primary was lost |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Window | Searches | Failed | Timed out | p95 ms |
|---|---|---|---|---|
| before the fault (60 s) | 11,823 | 0 | 0 | 211.6 |
| down (120 s) | 22,744 | 0 | 0 | 218.8 |
| recovering (6.6 s) | 1,319 | 0 | 0 | 208.6 |
| after (306 s) | 56,869 | 0 | 0 | 218.8 |

- **Availability:** no failed or timed-out search, and no second without service. The gateway
  retried 9 searches on another instance, all first sent to `pc-1424`, in seconds 60 and 180.
- **Routing**, from the gateway log: 4 → 3 instances at 19:53:15.1 (6.1 s after the kill), and
  back to 4 at 19:55:13.3, 2.3 s before `pc-1424` passed its health checks.
- **Takeover:** 1 index task that `pc-1424` held (book 24967) was claimed again by `pc-1423` at
  19:53:38, 29 s after the kill, and ended `done`. The other 2 of the 3 `retried_tasks` are from
  `b-load` (the crash of `boogle-rs1`'s primary at 19:01).
- **Integrity:** 1,110 books intact during and after the fault: none lost, corrupt, duplicated or
  stale.
- **Batch `fault-1`:** 20 of 20 visible on every worker, freshness median 2 ms, max 42 ms. The
  probe sent 105 queries; its 25 errors were all queries to `pc-1424` while it was down.
- **Searches per second** at 25 clients: about 190–200, as in `b-c4`; the limit is still
  `pc-1427`'s member of `boogle` (11.9 CPU cores of the machine's 12).

## Video

Scene 7 of `docs/video_script.md` (a node fails in Design B) was filmed during this block:
- `pc-1427` with a phone, because in Design B its screen recorder would compete for CPU with the
  MongoDB process that limits the design;
- the screen recorder of `pc-1424` until it was killed at second 60;
- a clip on `pc-1423` of `grep attempt=2` in its worker log, recorded after the block.

## Files

As in `lab-2026-12-10-b-c4`, plus `pc-1424/fault-pc-1424.txt` with the fault's times and the
reconciliations `pc-1426/control-reconcile-during.txt` and `control-reconcile-after.txt`.
