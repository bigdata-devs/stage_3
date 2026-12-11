# Run `lab-2026-12-10-a-f1`: F1 in Design A, one machine down

First fault block of Design A in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 2.7, #7 of the queue). Before it, `pc-1415`, `pc-1423` and `pc-1424` were
resumed with `scripts/node.sh resume`, so the four workers serve. 25 clients search for 8 min, the
batch `fault-1` (20 books) is sent at second 59, and `pc-1424` is killed at second 60 and restored
at second 180 (`DECISIONS.md` #28).

| | |
|---|---|
| Date | 2026-12-10, second 0 at 17:20:10 UTC; block from 17:18:10 to 17:29:51 |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-a-load`, after `a-base` and the three resumes |
| Command | `scripts/block.sh fault lab-2026-12-10-a-f1 pc-1426 fault-1 pc-1424 deploy/cluster/lab.hosts`, on `pc-1426` |
| Fault induced | **process stop** of the worker, Consul agent and MongoDB member of `pc-1424` (not its sampler), by `scripts/fault.sh kill ... --at`: started **17:21:10.002**, restored at 17:23:10.003, healthy at 17:23:16.221. Down 126.2 s (`pc-1424/fault-pc-1424.txt`) |
| Declared limit | one machine is within Design A's limit; see `docs/design_a.md` |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Window | Searches | Failed | Timed out | p95 ms | Stale answers |
|---|---|---|---|---|---|
| before the fault (60 s) | 1,440,316 | 0 | 0 | 1.3 | 0 |
| down (120 s) | 2,646,738 | 0 | 0 | 1.8 | 22,453 |
| recovering (6.2 s) | 154,976 | 0 | 0 | 1.3 | 0 |
| after (304 s) | 7,313,882 | 0 | 0 | 1.3 | 0 |

- **Availability:** no failed or timed-out search, and no second without service. The gateway
  retried 12 searches on another instance, all first sent to `pc-1424` (10.22.146.88), in
  seconds 60 and 180: the kill and the restore.
- **Routing:** the routing pool went from 4 to 3 instances 5.8 s after the kill, and back to 4
  5.8 s before `pc-1424` passed its health checks (`summary.md`, "Readiness and routing").
- **Takeover:** 4 index tasks that `pc-1424` held when it died were claimed again at
  17:21:39.2–39.8, 29 s after the kill (the lease is 30 s): 3 by `pc-1423` and 1 by `pc-1415`. All
  ended `done`. They are the 4 `retried_tasks` of both reconciliations.
- **Integrity:** 1,180 books intact during and after the fault: none lost, corrupt, duplicated or
  stale.
- **Batch `fault-1`:** 20 of 20 visible on every worker. Freshness median 49.1 s, max 55.6 s. The
  probe sent 4,204 queries; its 28 errors were all queries to `pc-1424` while it was down.
- **Stale answers:** 22,453 in seconds 108 and 144–145, while the workers switched snapshots (as in
  `a-c4`). Left for the analysis of the results.

## Video

Scene 5 of `docs/video_script.md` (a node fails in Design A) was filmed during this block:
- the screen recorder of `pc-1427`, with `scripts/watch_gateway.sh`;
- the screen recorder of `pc-1424` until it was killed at second 60;
- a clip on `pc-1415` of `grep attempt=2` in its worker log, showing the takeover.

## Files

As in `lab-2026-12-10-a-c4`, plus `pc-1424/fault-pc-1424.txt` with the fault's times and the
reconciliations `pc-1426/control-reconcile-during.txt` and `control-reconcile-after.txt`.

## Large files

6 files (757 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-10` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-10 --pattern 'lab-2026-12-10-a-f1.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-10-a-f1/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-10-a-f1/$path"; done
```

| File | MB |
|---|---|
| `pc-1415/boogle-pc-1415-worker-1.txt.gz` | 69 |
| `pc-1416/boogle-pc-1416-worker-1.txt.gz` | 75 |
| `pc-1423/boogle-pc-1423-worker-1.txt.gz` | 74 |
| `pc-1424/boogle-pc-1424-worker-1.txt.gz` | 53 |
| `pc-1426/k6-fault-raw.csv.gz` | 98 |
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 388 |
