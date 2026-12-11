# Run `lab-2026-12-10-a-f2`: F2 in Design A, two machines down at once

Second fault block of Design A in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 2.7, #8 of the queue). As `a-f1`, with the batch `fault-2` (20 books) and two
machines killed at second 60 and restored at second 180: `pc-1424` and `pc-1416`.

| | |
|---|---|
| Date | 2026-12-10, second 0 at 17:46:47 UTC; block from 17:44:48 to 17:56:28 |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-a-load`, after `a-f1` |
| Command | `scripts/block.sh fault lab-2026-12-10-a-f2 pc-1426 fault-2 pc-1424,pc-1416 deploy/cluster/lab.hosts`, on `pc-1426` |
| Fault induced | **process stop**, both started at **17:47:47.003** by `scripts/fault.sh kill ... --at`: on `pc-1424` its worker, Consul agent and MongoDB member; on `pc-1416` its worker and Consul agent. Both restored at 17:49:47.003; healthy at 17:49:52.487 (`pc-1416`) and 17:49:53.234 (`pc-1424`). Down 125.5 and 126.2 s (`*/fault-*.txt`) |
| Declared limit | two machines, one of them a MongoDB member, are within Design A's limit; see `docs/design_a.md` |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Window | Searches | Failed | Timed out | p95 ms | Stale answers |
|---|---|---|---|---|---|
| before the fault (60 s) | 1,451,093 | 0 | 0 | 1.3 | 0 |
| down (120 s) | 2,634,406 | 0 | 0 | 1.7 | 16,871 |
| recovering (6.2 s) | 148,821 | 0 | 0 | 1.4 | 0 |
| after (304 s) | 7,284,944 | 0 | 0 | 1.3 | 0 |

- **Availability:** no failed or timed-out search, and no second without service. The gateway
  retried 30 searches on another instance (19 first sent to `pc-1416`, 11 to `pc-1424`), in
  seconds 60, 66 and 180.
- **Routing**, from the gateway log (`pc-1427/boogle-pc-1427-nginx-1.txt.gz`, `[GATEWAY] routing
  membership`): 4 → 3 instances at 17:47:53.2 (6.2 s after the kill), 3 → 2 at 17:47:57.8
  (10.8 s), and back to 4 at 17:49:49.3, 3.9 s before the last machine passed its health checks.
  This run's gateway log has no membership line before the kill (each send covers only its own
  run), so the gateway column of `summary.md` takes the pool before the fault, 4, from the
  backends that answered searches through the gateway in the 30 s before the kill (added to
  `runreport` on 2026-12-11; it said "not recorded" before). Its "All back" (-5.853 s) is a 3 ms
  return to 4 instances at 17:49:47.381, before the lasting one at 17:49:49.3. The probe column
  tells the same story: 4 → 2, the first left 6.0 s and the second 11.0 s after the kill.
- **Takeover:** 7 index tasks that the two machines held were claimed again at 17:48:16.3–16.9,
  29 s after the kill: 5 by `pc-1415` and 2 by `pc-1423`. All ended `done`. With the 4 of `a-f1`,
  they are the 11 `retried_tasks` of the reconciliations (the count covers the whole database).
- **Integrity:** 1,200 books intact during and after the fault: none lost, corrupt, duplicated or
  stale.
- **Batch `fault-2`:** 20 of 20 visible on every worker. Freshness median 51.1 s, max 56.6 s. The
  probe sent 2,939 queries; its 71 errors were all queries to the two failed machines (48 to
  `pc-1416`, 23 to `pc-1424`).
- **Stale answers:** 16,871 in seconds 110 and 146, while the workers switched snapshots (as in
  `a-c4`). Left for the analysis of the results.

## Files

As in `lab-2026-12-10-a-f1`, with one `fault-*.txt` in each failed machine's folder.

## Large files

6 files (755 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-10` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-10 --pattern 'lab-2026-12-10-a-f2.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-10-a-f2/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-10-a-f2/$path"; done
```

| File | MB |
|---|---|
| `pc-1415/boogle-pc-1415-worker-1.txt.gz` | 82 |
| `pc-1416/boogle-pc-1416-worker-1.txt.gz` | 53 |
| `pc-1423/boogle-pc-1423-worker-1.txt.gz` | 82 |
| `pc-1424/boogle-pc-1424-worker-1.txt.gz` | 53 |
| `pc-1426/k6-fault-raw.csv.gz` | 97 |
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 387 |
