# Run `lab-2026-12-09-a-f1`: F1 in Design A, killed late, no takeover observed

Third run of the rehearsal of 2026-12-09 (`RUNBOOK.md`, "Rehearsal lab session (2026-12-09)",
step 5). It is a fault block of Design A in C4: 25 clients search for 8 min, the batch `fault-1`
(20 books) is sent at second 59, and `pc-1424` is killed at second 60 and restored at second 180
(`DECISIONS.md` #28, point 6).

**What actually happened:** the kill came at second **116**, 56 s late, after the batch had
already settled. No task was in flight on `pc-1424`, so this run shows **no task takeover**. It
was repeated as `lab-2026-12-09-a-f1-2`, which is the valid F1 of the rehearsal. This run still
shows search availability and integrity through a one-node fault.

| | |
|---|---|
| Date | 2026-12-09, second 0 at 13:56:42 UTC; block to about 14:05 |
| Tag / commit | `lab-2026-12-09` / `8bc801a1d75db70e97f06d5aa1b4c7bbbfb9ca35` (every `*/collect.txt`) |
| Cluster | as in `lab-2026-12-09-a-load`, same deployment |
| Command | `scripts/block.sh fault lab-2026-12-09-a-f1 pc-1426 fault-1 pc-1424 deploy/cluster/lab.hosts`, on `pc-1426` |
| Fault induced | **process stop** of every container of `pc-1424` except the sampler (`docker kill`: worker, Consul agent, MongoDB member), by `scripts/fault.sh kill` run **by hand without `--at`**, at 13:58:38.044. Restored at 14:00:00.478, healthy at 14:00:06.672. Down 88.6 s. (`pc-1424/fault-pc-1424.txt`) |
| Declared limit | one machine is within Design A's limit (3); see `docs/design_a.md` |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

- **Availability:** no failed or timed-out search and no second without service. The gateway
  retried a few searches on another instance at the kill (`summary.md`, "Availability").
- **Routing:** the routing pool went from 4 to 3 instances 7.4 s after the kill, and back to 4
  5.8 s before `pc-1424` passed its health checks.
- **Integrity:** 1,075 books intact during and after the fault: none lost, corrupt, duplicated or
  stale.
- **Takeover:** the 15 retried tasks in the reconciliation are from the base load at 13:22
  (`lab-2026-12-09-a-load`), not from this fault. `block.sh` did not warn, because it read the
  cumulative count; fixed in `cc63811` (L5).
- **Batch `fault-1`:** 20 of 20 visible on every worker, freshness median 44.6 s, max 45.6 s.

## What went wrong

- **`scripts/fault.sh` was not executable** (mode `100644` in git): `Permission denied` on
  `pc-1424`, and the planned `--at 13:57:42` was missed. It was run by hand with `bash`. Fixed in
  `2f2c162` (L5).
- **`collect.sh send` was refused with HTTP 413** on `pc-1427` (gateway log 4.86 GB, 683 MB
  gzipped) and on the workers (about 1 GB each). The logs were gzipped by hand, and the results
  receiver on the laptop was raised to 2g for the session. Fixed for good in `9ebfb5b` (L5).

## Files

As in `lab-2026-12-09-a-levels`. `pc-1424/fault-pc-1424.txt` has the fault's times. The worker and
gateway logs are `.txt.gz`. They cover from each container's start, so they include the earlier
runs of the day.

## Large files

6 files (1,259 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-09` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-09 --pattern 'lab-2026-12-09-a-f1.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-09-a-f1/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-09-a-f1/$path"; done
```

| File | MB |
|---|---|
| `pc-1415/boogle-pc-1415-worker-1.txt.gz` | 118 |
| `pc-1416/boogle-pc-1416-worker-1.txt.gz` | 125 |
| `pc-1423/boogle-pc-1423-worker-1.txt.gz` | 126 |
| `pc-1424/boogle-pc-1424-worker-1.txt.gz` | 106 |
| `pc-1426/k6-fault-raw.csv.gz` | 101 |
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 683 |
