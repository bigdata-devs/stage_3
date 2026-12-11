# Run `lab-2026-12-10-a-f3`: F3 in Design A, three machines down at once

Third fault block of Design A in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 2.7, #9 of the queue). As `a-f1`, with the batch `fault-3` (20 books) and three
machines killed at second 60 and restored at second 180: `pc-1424`, `pc-1415` and `pc-1416`. Only
`pc-1423` keeps serving. Right after the block, the final check of Design A (step 2.8).

| | |
|---|---|
| Date | 2026-12-10, second 0 at 18:07:19 UTC; block from 18:05:20 to 18:16:56; final check at 18:18:32 |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-a-load`, after `a-f2` |
| Command | `scripts/block.sh fault lab-2026-12-10-a-f3 pc-1426 fault-3 pc-1424,pc-1415,pc-1416 deploy/cluster/lab.hosts`, on `pc-1426` |
| Fault induced | **process stop**, all three started at **18:08:19.002–.004** by `scripts/fault.sh kill ... --at`: on `pc-1424` its worker, Consul agent and MongoDB member; on `pc-1415` and `pc-1416` their worker and Consul agent. Restored at 18:10:19.002–.003; healthy at 18:10:24.440 (`pc-1415`), 24.541 (`pc-1416`) and 25.189 (`pc-1424`). Down about 126 s (`*/fault-*.txt`) |
| Declared limit | at Design A's declared limit: up to 3 of the 5 machines, without `pc-1427` and with at most one of `pc-1424` and `pc-1423` (`docs/design_a.md`, #26) |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Window | Searches | Failed | Timed out | p95 ms | Stale answers |
|---|---|---|---|---|---|
| before the fault (60 s) | 1,452,331 | 0 | 0 | 1.3 | 0 |
| down (120 s) | 1,982,408 | **2** | 0 | 3.6 | 5 |
| recovering (6.2 s) | 131,637 | **2** | 0 | 3.0 | 0 |
| after (304 s) | 7,290,386 | 0 | 0 | 1.3 | 0 |

- **Availability:** no second without service. 4 searches of 11.4 million failed, 2 in second 67
  and 2 in second 180; the gateway retried 71 others on another instance. With one worker left,
  the searches per second during the fault fell from about 24,200 to 16,500.
- **Routing**, from the gateway log: 4 → 3 → 2 → 1 instances at 18:08:26.2, 28.2 and 34.4 (7.2,
  9.2 and 15.4 s after the kill), and back to 4 at 18:10:21.96. (`summary.md` has no gateway
  column, for the reason given in `a-f2`.)
- **Takeover:** 9 index tasks held by the failed machines were claimed again by `pc-1423` at
  18:08:48.6–49.9, 29–30 s after the kill. All ended `done`. With those of `a-f1` and `a-f2`,
  they are the 20 `retried_tasks` of the reconciliations.
- **Integrity:** during the fault, 1,211 books intact and 9 `stale`: indexed, but not yet in the
  snapshot that `pc-1423` served (version 11). After the fault, 1,220 intact, snapshot 12. None
  lost, corrupt or duplicated.
- **Batch `fault-3`:** 20 of 20 visible on every worker. Freshness median 57.1 s, p95 67.3 s. The
  probe sent 1,834 queries; its 132 errors were all queries to the three failed machines.
- **Final check of Design A** (`pc-1426/control-20261210T181832Z.txt`): **29 of 29** expected
  answers with `books=1220`, every one from `index_version=12`.

## The 4 failed searches

All four are `503` answers of the gateway (`pc-1427/boogle-pc-1427-nginx-1.txt.gz`). The gateway
tries a search on at most two instances (`proxy_next_upstream_tries 2`), and here both tries
failed:

- **Second 67 (18:08:26), 2 searches:** both tries went to two of the killed machines,
  `pc-1424` and `pc-1416`, which were still in the routing pool 7 s after the kill.
- **Second 180 (18:10:19), 2 searches:** both tries went to restarted workers that had not loaded
  a snapshot yet. The restarted `pc-1415`, `pc-1416` and `pc-1424` entered the routing pool at
  18:10:19.34–.44, 0.2 s after their worker started. They loaded snapshot 12 only at
  18:10:20.8–20.9. In between, they refused 36 searches with `search refused: index not loaded
  yet`; the gateway retried most of them on another instance.

**Likely cause of the second case, not verified:** the restore restarts the stopped Consul agent
with its data directory, so the agent may restore the last state of the readiness check
(`passing`) instead of the `critical` state that a new registration starts with
(`internal/consul/agent.go`). Left for the analysis of the results.

## Files

As in `lab-2026-12-10-a-f1`, with one `fault-*.txt` in each failed machine's folder, and the
final check in `pc-1426/control-20261210T181832Z.txt`.

## Large files

6 files (714 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-10` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-10 --pattern 'lab-2026-12-10-a-f3.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-10-a-f3/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-10-a-f3/$path"; done
```

| File | MB |
|---|---|
| `pc-1415/boogle-pc-1415-worker-1.txt.gz` | 53 |
| `pc-1416/boogle-pc-1416-worker-1.txt.gz` | 53 |
| `pc-1423/boogle-pc-1423-worker-1.txt.gz` | 97 |
| `pc-1424/boogle-pc-1424-worker-1.txt.gz` | 53 |
| `pc-1426/k6-fault-raw.csv.gz` | 93 |
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 365 |
