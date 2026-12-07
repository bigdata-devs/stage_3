# Run `lab-2026-12-07-fault-b`: a shard primary and a worker lost during a load

Third run of the second session of 2026-12-07 (`RUNBOOK.md`, "Fourth lab session", step 5), on the
cluster of `lab-2026-12-07-design-b`, without restarting it. A rehearsal of the Phase 4 fault tests,
done by hand: `pc-1415` lost every container in the middle of a load of 200 books, while searches
went on.

In Design B, `pc-1415` is the interesting machine: a worker (ingestion, indexing, search) **and**
the primary of `boogle-rs1`, the shard that holds the upper half of the index.

| | |
|---|---|
| Date | 2026-12-07, 11:32:07–11:49:32 UTC |
| Tag / commit | `lab-2026-12-07-2` / `d8c60a00332adf5c08d5896012753dc2c6a79d4f` (see `*/collect.txt`) |
| Cluster, machines, laptop | as in `lab-2026-12-07-design-b` (see its README and its `lab.hosts`) |
| Index state before the fault | 1,020 books (smoke and base sets), in both shards |
| Load during the fault | the update set, 200 books (`control-20261207T113508Z.txt`) |
| Fault induced | **process stop**: `docker kill` of the four containers of `pc-1415` (worker, Consul agent, `mongos`, `boogle-rs1` member) at **11:35:16** UTC. The machine stayed up and connected. |
| Declared limit | one machine is within the limit: every shard keeps two of its three members (`DECISIONS.md` #3) |
| Restoration | `node.sh up pc-1415` at ~11:45:40, about 10 minutes after the kill |

## What was run

1. On `pc-1427`, a loop sent `GET /search?q=whale` through the gateway every ~0.2 s and wrote the
   start time, status and serving node of each answer to `pc-1427/searches.log`. It ran from
   11:32:07 until after the restoration:

   ```bash
   while true; do curl -s -m 3 -o /dev/null -w "$(date -u +%T.%3N) %{http_code} %header{x-served-by}\n" \
     "http://localhost:7003/search?q=whale"; sleep 0.2; done | tee -a ~/boogle/results/lab-2026-12-07-fault-b/searches.log
   ```

2. On `pc-1427`, the update load, launched without filtering its output (the lesson of
   `lab-2026-12-07-fault-a`).
3. On `pc-1415`, once the load passed `indexed=50`:
   `date -u +%T; docker kill $(docker ps -q --filter name=boogle-pc-1415-)`, which printed
   `11:35:16` and four container IDs.
4. Once the load finished, the expected answers with the three sets, with `pc-1415` still down.
5. `node.sh up pc-1415`, then `node.sh status pc-1427`.

## Timeline

| Time (UTC) | Where | Event |
|---|---|---|
| 11:35:08.250 | control | 200 ingest tasks submitted |
| 11:35:14.297 | control | `progress indexed=52` |
| 11:35:16 | `pc-1415` | its four containers killed |
| 11:35:16.076 | `searches.log` | last answer served by `pc-1415` |
| 11:35:16.699–16.701 | `pc-1423` | two index tasks fail: `Write results unavailable from 10.22.146.79:27018 ... Connection closed by peer`, `task will be retried retry_in=2s` |
| 11:35:16–11:35:18 | gateway | 3 requests tried `pc-1415` first and were retried on `pc-1416` (status `200`) |
| 11:35:17.310 | control | `progress indexed=82`: **no index task finishes for the next 10 s** |
| 11:35:21 | gateway | `[GATEWAY] routing membership` without `pc-1415` |
| 11:35:26.786 | `pc-1427` (`boogle-rs1`) | `Starting an election, since we've seen no PRIMARY in election timeout period` |
| 11:35:26.791 | `pc-1427` (`boogle-rs1`) | `Election succeeded, assuming primary role` |
| 11:35:27.360 | control | `progress indexed=96`: indexing resumes |
| 11:35:34.043–34.078 | `pc-1423`, `pc-1424` | the two failed tasks claimed again (`attempt=2`) and done |
| 11:35:40.770–46.563 | `pc-1416`, `pc-1423`, `pc-1424` | the 8 index tasks `pc-1415` held claimed again (`attempt=2`) after their lease ran out, and done |
| 11:35:47.479 | control | `run finished indexed=200 skipped=0 failed=0 pending=0 elapsed=39.253s` |
| 11:43:51.247 | control | `checked=29 mismatched=0 sets="[smoke base update]" books=1220`, served by `pc-1416`, `pc-1423` and `pc-1424` |
| 11:45:41 | gateway | `pc-1415` in the routing pool and out again in the same second (see below) |
| 11:45:47.521 | `pc-1415` | worker listening |
| 11:45:49 | gateway | `[GATEWAY] routing membership` with `pc-1415` |
| 11:45:49.184 | `searches.log` | first answer served by `pc-1415` again |
| 11:45:55.574 | `pc-1415` (`boogle-rs1`) | `Election succeeded`: priority takeover, `pc-1415` is the primary again |

## Search availability through the fault

| | |
|---|---|
| Searches sent | 4,848, from 11:32:07.403 to 11:49:31.718 |
| Answered `200` | 4,848 (100 %) |
| Failed or timed out | 0 |
| Longest gap between two answers | 0.281 s (the loop sends one every ~0.215 s) |
| Served while `pc-1415` was down (11:35:16.1–11:45:49) | 2,937: 979 `pc-1416`, 980 `pc-1423`, 978 `pc-1424` |
| Served by `pc-1415` | 479 in all, the last at 11:35:16.076 and the next at 11:45:49.184 |

- **No search failed, and none was slowed down noticeably,** not even during the 10 s without a
  primary in `boogle-rs1`. Searches read through `mongos` with
  `readPreference=primaryPreferred`, so with no primary they read from a secondary.
- **The gateway's retry on the next backend absorbed the dead instance** for the ~5 s it stayed in
  the pool.
- **Leaving took ~5 s,** as in `lab-2026-12-07-fault-a`: the Consul agent died with the worker, so
  Consul saw the node fail through gossip instead of a failing readiness check.
- **A stale `passing` state for an instant when `pc-1415` came back.**
  - Its Consul agent rejoined at about 11:45:41, before the worker was listening.
  - The gateway put `pc-1415` in the pool at 11:45:41 and took it out in the same second.
  - The cause: Consul's catalog still held the instance's check from before the kill, `passing`.
    The kill had only turned the node's `serfHealth` critical. When the agent rejoined,
    `serfHealth` passed again, so the gateway's template (`service "boogle-search"`, every check
    passing) took the instance until the agent synced its own check, which starts `critical`
    (`internal/consul/agent.go`).
  - The agent's own check reports `critical` from 11:45:43 until the worker listens. The server
    logs only warnings, so the sync itself is not in the logs.
  - One request in that second tried `pc-1415` first and was retried on `pc-1416` (`200`).
  - The instance joined for good at 11:45:49, two seconds after it started listening.

  It is the behaviour described in `DECISIONS.md` #18 ("Ampliación", 2026-12-05), and the gateway's
  retry covers it.

## Ingestion and indexing through the fault

- **All 200 books were ingested and indexed, each task exactly once:** 200 `task done` lines for
  `ingest:` and 200 for `index:` during the load, none repeated. `pc-1415` had done 57 ingest and 24
  index tasks before it was killed.
- **Writing stopped for 10 s, then resumed by itself.** Every book writes postings into both
  halves of the index, so while `boogle-rs1` had no primary no index task could finish.
  - MongoDB elects a new primary only after `electionTimeoutMillis`, 10 s by default, without
    hearing from the old one. Here: kill at 11:35:16, election at 11:35:26.8.
  - Searches were not affected, because they only read.
  - Design A has no such pause for searches or for indexing during a worker loss. A loss of its
    replica set primary was not tested.
- **10 index tasks were retried (`attempt=2`), for two reasons:**

  | Reason | Tasks | Claimed again |
  |---|---|---|
  | Held by `pc-1415` when it died: their lease ran out (30 s) | 8: `index:22372`, `39697`, `43880`, `46565`, `53078`, `55173`, `55234`, `59143` | 11:35:40–11:35:46, by the three surviving workers |
  | Failed on `pc-1423` when the `boogle-rs1` primary closed its connections | 2: `index:5593`, `56520` | 11:35:34, by `pc-1423` and `pc-1424` |

  The two failed tasks had `retry_in=2s` but were claimed again 17 s later. The queue hands out
  the task with the oldest `not_before` first, and a retry sets it to the time of the retry plus
  its wait, 11:35:18.7 here (`internal/mongodb/task_queue.go`, `Claim` and `Retry`). About 80 index
  tasks created between 11:35:09 and 11:35:14 were ahead of them: the last of those first attempts
  was claimed at 11:35:33.992, and the two retries at 11:35:34.043 and 11:35:34.078
  (`DECISIONS.md` #16).
- **The load took 39.3 s,** against ~20 s at the base load's rate (9.6 books/s): about 10 s of
  election and about 10 s of waiting for the expired leases at the end
  (`indexed=192` at 11:35:37, `indexed=200` at 11:35:47).

## Data integrity

- **29 of 29 with 1,220 books**, while `pc-1415` was still down: the answers include the 200 books
  loaded during the fault. No book is missing from any answer, and no book was counted twice (the
  totals match the expected answers).
- **Postings after the restoration:** 3,636,953 on `boogle` (51.6 %) and 3,413,544 on `boogle-rs1`
  (48.4 %), 7,050,497 in all. The update set falls a little more in the lower half. The split term
  was chosen with the base set.
- The reconciliation of PR #61 (lost, duplicated and stale work per book) is not in this bundle; it
  arrives with `lab-2026-12-09`.

`scripts/node_task_matrix.sh` gives misleading totals for this folder ("ingested but not indexed:
179"): `pc-1416`'s worker container was recreated during `lab-2026-12-07-discovery-b`, so its log
starts at 11:26 and misses its earlier tasks. The counts above come from the logs of the load
itself, which all four workers cover.

## Files

- `pc-1427/searches.log`: one line per search (UTC start time, status, serving node).
- `pc-1427/control-20261207T113508Z.txt` (the update load) and `control-20261207T114350Z.txt` (the
  expected answers).
- One folder per machine: the docker logs, `status.txt`, `collect.txt` and `SHA256SUMS`.
  - The logs of `pc-1415` cover both of its lives: until the kill, and from 11:45:41 on.
  - The election is in `pc-1427/boogle-pc-1427-mongo-rs1-1.txt` and the takeover in
    `pc-1415/boogle-pc-1415-mongo-rs1-1.txt`.
  - The gateway log, `pc-1427/boogle-pc-1427-nginx-1.txt`, covers the whole session. Its retries
    at 11:26:14–15 belong to `lab-2026-12-07-discovery-b`.
