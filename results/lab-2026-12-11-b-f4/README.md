# Run `lab-2026-12-11-b-f4`: Design B without the majority of `boogle` and of the config servers (limit test)

Optional fault block of the reserve lab session (`RUNBOOK.md`, "Fifth lab session (2026-12-10)",
step 4.6: "only on Friday if everything else is done"). It is a limit test beyond Design B's
declared limit: `pc-1424` and `pc-1423` are killed together, so the shard `boogle` and the config
servers keep one member of three each, both on `pc-1427`, and have no primary. 25 clients search
for 8 min; the machines are killed at second 60 and restored at second 180. It has no pair in
Design A.

| | |
|---|---|
| Date | 2026-12-11, second 0 at 10:29:48 UTC; block from 10:27:48 to 10:38:06 |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-11-b-load`, after `b-f3` and its recovery: 1,220 books, all indexed. The four workers serve |
| Command | `scripts/block.sh fault lab-2026-12-11-b-f4 pc-1426 fault-3 pc-1424,pc-1423 deploy/cluster/lab-b.hosts`, on `pc-1426` |
| Fault induced | **process stop**, both started at **10:30:48.003** by `scripts/fault.sh kill ... --at`: on each machine its worker, Consul agent, `mongos`, member of `boogle` and member of the config servers. Both restored at 10:32:48.003; healthy at 10:33:08.673 (`pc-1423`) and 10:33:08.771 (`pc-1424`), **20.7 s** after the restore (`*/fault-*.txt`) |
| Declared limit | **a limit test**: both machines of the pair `pc-1424`/`pc-1423` (`docs/design_b.md`, #3). The design expected search to keep answering from `pc-1427`'s secondaries, which had not been checked before this run |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Window | Searches | Failed | Timed out | p95 ms |
|---|---|---|---|---|
| before the fault (60 s) | 10,693 | 0 | 0 | 230.9 |
| down (120 s) | 28,536 | **8,935** (31 %) | 0 | 230.5 |
| recovering (20.8 s) | 10,902 | **8,625** (79 %) | 0 | 234.9 |
| after (292 s) | 50,406 | 0 | 0 | 235.3 |

- **Two outages of about 7 s, one when the majority was lost and one when it came back.**
  Seconds with no answered search: 70–78 and 190–196 (`summary.md`). Each ended with a burst of
  instant `503` answers (`no live upstreams`): 8,935 at 10:31:07 and 8,625 at 10:33:05.
- **First outage:** at 10:30:57.4, 9.4 s after the kill, `pc-1427`'s member of `boogle` stepped
  down from primary, and its member of the config servers 0.4 s later, because they had lost
  their majority. The routing pool went 4 → 3 → 2 → 1 → 0 instances between 10:30:53.5 and
  10:30:59.97, and stayed empty until 10:31:07.6.
- **In between, search answered as the design expected:** from 10:31:09 `pc-1415` and `pc-1416`
  were in the pool and served every search until the restore, reading `boogle` from `pc-1427`'s
  secondary (`primaryPreferred`) with the chunk ranges each `mongos` had cached.
- **Second outage:** after the restore, the config servers elected a primary at 10:32:57.2 and
  `boogle` at 10:33:05.4. The routing pool was empty from 10:32:59.1 to 10:33:05.6, and filled
  again 0.2 s after the election of `boogle`. At 10:33:06.8 the four instances were in the pool.
- **Correlation, not a verified cause:** in both outages the pool emptied around a change of
  primary, as in `lab-2026-12-11-b-f3`. Left for the analysis of the results, with the question of
  `lab-2026-12-10-b-base`: whether the readiness check fails while MongoDB is busy or electing.
- **Integrity:** 1,220 books intact during and after the fault: none lost, corrupt, duplicated or
  stale. The `retried_tasks` went from 27 to 21 because `-retry-failed` in `b-f3` started the 6
  failed tasks again from their first attempt.
- **Searches per second** while serving: about 165–180 at 25 clients, with `pc-1427` at 11.0 CPU
  cores of 12.

## What went wrong, as expected

- **The batch `fault-3` was refused** (`pc-1426/control-batch.txt`: `book 62905 is indexed`): its
  20 books were all in since `b-f3`. The RUNBOOK expected this: the block still measures the
  searches and the reconciliations. So this run shows nothing about ingestion or indexing without
  the majority of `boogle`, and the probe sent no queries.
- **`WARNING: no task was in flight on the failed machines`**: with no batch, no task could be
  taken over. Expected, so the block was not repeated.

## What went wrong, not expected

- **`pc-1416` switched itself off after the block.** It left the routing pool at 10:38:14, after
  the last reconciliation (10:38:05) and after the measured window, which ended at 10:38:00. Its
  samples stop at 10:37:58 and start again at 10:39:00 (`pc-1416/samples.csv`). It was switched
  on by hand; Docker restarted its containers with their logs, and it was back in the pool at
  10:39:03. Its send was done after that, so its files cover a few minutes after the restart.
  This does not affect any figure of this run.

## Files

As in `lab-2026-12-10-b-f1`, with one `fault-*.txt` in the folders of `pc-1424` and `pc-1423`.
