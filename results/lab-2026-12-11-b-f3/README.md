# Run `lab-2026-12-11-b-f3`: F3 in Design B, three machines down (limit test)

Fault block of Design B in the reserve lab session (`RUNBOOK.md`, "Reserve lab session
(2026-12-11)", step 4). It replaces #17 of Thursday's queue. As `b-f2`, with the batch `fault-3`
(20 books) and three machines killed at second 60 and restored at second 180: `pc-1424`, `pc-1415`
and `pc-1416`. Only `pc-1423` keeps serving searches. Then the final check of Design B. The pair of
`lab-2026-12-10-a-f3`.

| | |
|---|---|
| Date | 2026-12-11, second 0 at 10:05:19 UTC; block from 10:03:19 to 10:13:37; final checks and recovery at 10:16:59–10:19:55 |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-11-b-load`, after `b-f2`: 1,200 books. The four workers serve |
| Command | `scripts/block.sh fault lab-2026-12-11-b-f3 pc-1426 fault-3 pc-1424,pc-1415,pc-1416 deploy/cluster/lab-b.hosts`, on `pc-1426` |
| Fault induced | **process stop**, all three started at **10:06:19.002–.003** by `scripts/fault.sh kill ... --at`: on `pc-1424` its worker, Consul agent, `mongos`, member of `boogle` and member of the config servers; on `pc-1415` and `pc-1416` their worker, Consul agent, `mongos` and member of `boogle-rs1`. Restored at 10:08:19.003; healthy at 10:08:29.298 (`pc-1415`), 29.392 (`pc-1416`) and 29.561 (`pc-1424`) (`*/fault-*.txt`) |
| Declared limit | **a limit test, beyond Design B's declared limit** (`docs/design_b.md`, #3): both members of the pair `pc-1415`/`pc-1416` are down, so `boogle-rs1` keeps one member of three, `pc-1427`'s, and has no primary. Its primary was `pc-1415`'s member |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Window | Searches | Failed | Timed out | p95 ms |
|---|---|---|---|---|
| before the fault (60 s) | 10,804 | 0 | 0 | 228.3 |
| down (120 s) | 20,572 | **2** | 0 | 242.0 |
| recovering (10.6 s) | 11,379 | **10,949** | 0 | 7,436.1 |
| after (302 s) | 51,649 | 0 | 0 | 238.9 |

- **While the three machines were down, search kept answering.** `pc-1423` read the upper half of
  the index from `pc-1427`'s secondary of `boogle-rs1`: Design B reads with `primaryPreferred`
  (`docs/design_b.md`, "Ready?"), so a shard without a primary can still be read. Only 2 searches
  failed, in second 67 (10:06:26): both gateway tries went to two of the killed machines, which
  were still in the routing pool, as in `lab-2026-12-10-a-f3`.
- **The outage came with the recovery: 6 s with no answered search** (seconds 183–188), then
  10,949 refusals in second 189. The routing pool emptied twice, from 10:08:21.8 to 23.8 and from
  10:08:26.6 to 28.5, and `pc-1423` left it too. The searches in flight waited up to 7.8 s, and at
  10:08:28 the gateway refused 10,949 at once (`no live upstreams`). From 10:08:28.5 the
  instances came back, and at 10:08:29.7 the four were in the pool.
- **Correlation, not a verified cause:** `boogle-rs1` had no primary from the kill until
  10:08:28.1, when `pc-1427`'s member won an election, about 9 s after the restore. The pool
  emptied while the restored members were rejoining, and was filled again right after that
  election. At 10:08:39.6 `pc-1415`'s member took the primary role back (priority 2), with no
  visible effect. Left for the analysis of the results, with the same question as in
  `lab-2026-12-10-b-base`: whether the readiness check fails while MongoDB is busy.
- **Routing during the fault:** 4 → 3 → 2 → 1 instances at 10:06:26.6, 27.7 and 30.7, 7.6–11.7 s
  after the kill.
- **Searches per second** while down: about 171, with `pc-1423` at 0.7 CPU cores and `pc-1427` at
  11.9 of 12: one worker is enough, the limit is still `pc-1427`.

## Integrity: 6 books indexed only after a manual retry

- **Takeover:** 15 index tasks needed more than one attempt: those in flight on the failed
  machines, and those that could not write to `boogle-rs1`. `pc-1423` ran 14 of them and the
  restored `pc-1424` one. 9 ended `done`, at 10:08:28–34, right after the election. **6 failed**:
  they used their 5 attempts (`-task-attempts`, default 5, with a backoff that doubles) while
  `boogle-rs1` had no primary, and the last ended at 10:08:19–23, before the election. All 6
  failed with `drop previous postings of book ...: Write results unavailable`.
- **During the fault** (reconcile at 10:07:54): 1,205 books intact and 15 `in_progress`; none lost.
- **After the fault** (10:13:36): 1,214 intact and **6 `failed`**: the books 11357, 61933, 62137,
  62364, 62905 and 67338. They are stored in Garage (`stored_books=1220`), not lost, but not in the
  index. The batch `fault-3` gave 14 of 20 visible, 6 failed.
- **Final check, as the block left it** (`pc-1426/control-20261211T101659Z.txt`): **11 of 29**
  expected answers differ, with `books=1220`. The answers lack those 6 books: for example `chapter
  xii` gives 598 results instead of 601, with the same first 20.
- **Recovery:** `control -retry-failed` (`pc-1426/control-20261211T101916Z.txt`, 10:19:17) offered
  the 6 failed tasks again; they were indexed in 2 s, 0 failed.
- **Final check after the recovery** (`pc-1426/control-20261211T101955Z.txt`): **29 of 29**, with
  `books=1220`.
- So: no book was lost, and no answer was wrong for the books it had; 6 books stayed out of the
  index until an operator retried them. The 27 `retried_tasks` of the last reconciliation are
  these 15, the 9 of `b-f2` and the 3 of `b-load`.
- The probe of the batch sent 138 queries; its 82 errors were all queries to the failed machines
  (47 to `pc-1424`, 35 to `pc-1416`).

## Files

As in `lab-2026-12-10-b-f1`, with one `fault-*.txt` in each failed machine's folder, and in
`pc-1426/` the three control outputs of the final check and the recovery.
