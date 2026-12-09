# Run `lab-2026-12-09-a-f1-2`: F1 in Design A, the repeat, with takeover

Repeat of `lab-2026-12-09-a-f1` (`RUNBOOK.md`, "If something fails": a fault block with no task in
flight is repeated once as `<run_id>-2`). It is a fault block of Design A in C4: 25 clients search
for 8 min, the batch `fault-2` (20 books, a new one, since `fault-1` was already in) is sent at
second 59, and `pc-1424` is killed at second 60 and restored at second 180 (`DECISIONS.md` #28,
point 6). This is **the valid F1 of the rehearsal**.

| | |
|---|---|
| Date | 2026-12-09, second 0 at 14:34:23 UTC; block to about 14:43 |
| Tag / commit | `lab-2026-12-09` / `8bc801a1d75db70e97f06d5aa1b4c7bbbfb9ca35` (every `*/collect.txt`) |
| Cluster | as in `lab-2026-12-09-a-load`, same deployment. Before it, `pc-1424` was paused and resumed once to rehearse `node.sh pause` (about 14:33). |
| Command | `scripts/block.sh fault lab-2026-12-09-a-f1-2 pc-1426 fault-2 pc-1424 deploy/cluster/lab.hosts`, on `pc-1426` |
| Fault induced | **process stop** of every container of `pc-1424` except the sampler (worker, Consul agent, MongoDB member), by `scripts/fault.sh kill ... --at`: planned 14:35:23.000, started **14:35:23.003**. Restored at 14:37:23.003, healthy at 14:37:29.245. Down 126.2 s. (`pc-1424/fault-pc-1424.txt`) |
| Declared limit | one machine is within Design A's limit (3); see `docs/design_a.md` |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Window | Searches | Failed | Timed out | p95 ms | Stale answers |
|---|---|---|---|---|---|
| before the fault (60 s) | 1,440,146 | 0 | 0 | 1.3 | 0 |
| down (120 s) | 2,700,293 | 0 | 0 | 1.6 | 11,346 |
| recovering (6.2 s) | 154,696 | 0 | 0 | 1.3 | 0 |
| after (304 s) | 7,218,808 | 0 | 0 | 1.4 | 0 |

- **Availability:** no failed or timed-out search and no second without service. The gateway
  retried searches on another instance in seconds 60 and 180, the kill and the restore.
- **Routing:** the routing pool went from 4 to 3 instances **5.46 s** after the kill, and back to 4
  5.8 s before `pc-1424` passed its health checks.
- **Takeover:** 8 index tasks that `pc-1424` held when it died were claimed again at 14:35:52.6,
  29 s after the kill (the lease is 30 s), by `pc-1415` (3) and `pc-1416` (5). All ended `done`.
  The other 15 retried tasks in the reconciliation are from the base load at 13:22.
- **Integrity:** 1,095 books intact during and after the fault: none lost, corrupt, duplicated or
  stale.
- **Batch `fault-2`:** 20 of 20 visible on every worker, 77 s after the kill (it waited for the
  lease). Freshness median 45.9 s, max 46.9 s. The probe got 21 errors, probably its queries to
  `pc-1424` while it was down. This is left for A1.
- **Stale answers:** 11,346 answers from an older snapshot than one already served, in seconds
  104–105 and 136–137, while the workers switched snapshots. Left for the analysis of the results
  (A1 in `PLAN.md`).

## What went wrong

- Nothing new: `fault.sh` was made executable on `pc-1424` by hand before the run (`chmod +x`).
  The sends were gzipped by hand as in `a-f1` (gateway log 7.4 GB).

## Files

As in `lab-2026-12-09-a-levels`. `pc-1424/fault-pc-1424.txt` has the fault's times. The gateway and
worker logs cover from each container's start, so they include the earlier runs of the day. The
four worker logs arrived uncompressed and were gzipped on the laptop after `accept`.
`SHA256SUMS` still lists the uncompressed file: check them with `gzip -cd <file>.gz | sha256sum`.

## Large files

6 files (1,950 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-09` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-09 --pattern 'lab-2026-12-09-a-f1-2.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-09-a-f1-2/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-09-a-f1-2/$path"; done
```

| File | MB |
|---|---|
| `pc-1415/boogle-pc-1415-worker-1.txt.gz` | 195 |
| `pc-1416/boogle-pc-1416-worker-1.txt.gz` | 202 |
| `pc-1423/boogle-pc-1423-worker-1.txt.gz` | 202 |
| `pc-1424/boogle-pc-1424-worker-1.txt.gz` | 161 |
| `pc-1426/k6-fault-raw.csv.gz` | 102 |
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 1,089 |
