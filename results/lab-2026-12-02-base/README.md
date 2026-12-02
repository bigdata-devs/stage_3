# Run `lab-2026-12-02-base`: base load time and a full snapshot publication on the lab hardware

Second run of the session of 2026-12-02 (`RUNBOOK.md`, "Second lab session (2026-12-02)", step 3).
The base set (1,000 books) was loaded on top of `lab-2026-12-02-smoke`, on the same cluster without
restarting it. It measures:
- the time to load the base set on the five lab computers;
- the time to export and publish the full index snapshot of Design A on this hardware
  (`DECISIONS.md` #25).

| | |
|---|---|
| Date | 2026-12-02, 13:13–13:23 UTC |
| Tag / commit | `lab-2026-12-02` / `0f2452d84f0595fde549bdc0d66033b99b18b5e4` |
| Cluster file, machines, laptop | as in `lab-2026-12-02-smoke` (see its README) |
| Corpus | base set (1,000 books) on top of the smoke set: 1,020 books, from the laptop mirror on eduroam Wi-Fi |

These are single runs, not benchmark figures: no warm-up, no repetitions, no measurement window
(statement §4.1). They size the Phase 4 experiments.

## What was run

1. **Base load** from `pc-1427` (`pc-1427/control-20261202T131314Z.txt`):

   ```
   [CONTROL] ingest tasks submitted new=1000 already_listed=0 already_indexed=0
   [CONTROL] run finished indexed=1000 skipped=0 failed=0 pending=0 elapsed=37.94s books_per_second=26.36
             ingest_step_total=6m27.07s ingest_step_avg=387ms index_step_total=19m15.389s index_step_avg=1.155s
   ```

   1,000 books in **37.9 s (26.4 books/s)**, with no failure. On Javier's laptop the base set alone
   took about 6 minutes. The step totals add the time of every task across the four workers.
2. **Automatic publication of the full snapshot.** The load lasted less than T_max (2 min), so there
   was no intermediate publication, only one after the quiet time:

   | Time (UTC) | Node | Event |
   |---|---|---|
   | 13:13:52.922 | – | last index task done |
   | 13:14:03.755 | `pc-1423` | `[PUBLISH] publication requested task_id=publish:2 reason=quiet` (10.8 s later) |
   | 13:14:03.944 | `pc-1416` | `[TASKS] task claimed task_id=publish:2` |
   | 13:14:26.437 | `pc-1416` | `[PUBLISH] snapshot exported books=1020 postings=6140987 bytes=24742627 read_ms=21379 write_ms=1112` |
   | 13:14:26.922 | `pc-1416` | `[PUBLISH] snapshot uploaded and read back upload_ms=483` |
   | 13:14:26.923 | `pc-1416` | `[PUBLISH] snapshot published published_sequence=2 previous_sequence=1 sha256=94afe20a…` |

   - **Export:** 21.4 s to read the index from MongoDB, against 51 s on Javier's laptop; 1.1 s to
     write the 24.7 MB file; 0.5 s to upload it to Garage and read it back.
   - **The publish task** took 23.0 s from claim to done.
   - **The full index was published about 34 s after the last book was indexed:** 10.8 s of quiet
     time plus the 23 s task.
3. **Expected answers** with both sets (`control-20261202T132056Z.txt`):

   ```
   [CONTROL] query check finished checked=29 mismatched=0 sets="[smoke base]" books=1020
   ```

4. **Results off the lab**, as in the smoke run: 5 machines accepted, every checksum matched.

## Node-by-task evidence (statement §2.2)

Counted from the worker logs at the end of the session: `[TASKS] task done` lines with their
`task_id`, and `[HTTP] request` lines with `path=/search` and their `request_id`; every line carries
`node=`. The worker logs cover both runs of the session, so the counts include the smoke set.

| Worker | Ingestion tasks | Indexing tasks | Publish tasks | Searches served | Example IDs |
|---|---|---|---|---|---|
| `pc-1424` | 222 | 256 | 1 (`publish:1`) | 21 | `ingest:1080`, `index:43`, `request_id=a1117aac675634d43445762a5b14cb18` |
| `pc-1423` | 237 | 261 | 0 (submitted both) | 22 | `ingest:46`, `index:12407`, `request_id=75ea0d7af1492a49c362b4cab3be2946` |
| `pc-1415` | 304 | 251 | 0 | 22 | `ingest:10592`, `index:1952`, `request_id=767af2e8b1bdf966205ab53a8243aa24` |
| `pc-1416` | 257 | 252 | 1 (`publish:2`) | 22 | `ingest:844`, `index:1080`, `request_id=db82d641253dace4e24fe9c38c3e6d9f` |

- **Totals:** 1,020 ingestion tasks and 1,020 indexing tasks, one per book, each done by exactly one
  node: no book was ingested or indexed twice.
- **Across machines:** 790 of the 1,020 books were indexed on a different machine from the one that
  ingested them.
- **Every worker ingested, indexed and served searches** in this deployment, with the software and
  configuration of the bundle (statement §2.2). The 87 searches are the three query checks of the
  session (2 × 29 smoke, 29 smoke+base).

Example trace, book 4271:

| Time (UTC) | Node | Event |
|---|---|---|
| 13:13:20.283 | `pc-1415` | `[TASKS] task claimed task_id=ingest:4271` |
| 13:13:20.668 | `pc-1415` | `[INGESTION] book stored` |
| 13:13:20.673 | `pc-1415` | `[TASKS] task done task_id=ingest:4271` |
| 13:13:31.504 | `pc-1416` | `[TASKS] task claimed task_id=index:4271` |
| 13:13:32.699 | `pc-1416` | `[TASKS] task done task_id=index:4271` |

Example search, from the control through the gateway to the worker:

| Where | Line |
|---|---|
| control | `query matches request_id=a1117aac675634d43445762a5b14cb18 served_by=pc-1424 query=whale` |
| gateway (`pc-1427`) | `request_id=a1117aac… "GET /search?limit=20&q=whale" 200 upstream=10.22.146.88:7000 served_by=pc-1424` |
| worker (`pc-1424`) | `[HTTP] request request_id=a1117aac… method=GET path=/search status=200 duration_ms=5` |

## Gateway access log

`pc-1427/boogle-pc-1427-nginx-1.txt` has **87 `GET /search` lines for the 87 searches** of the
session. Its `[GATEWAY] routing membership` lines show the pool filling at start-up: empty at
12:55:41, then `pc-1424` at 12:57:37, `pc-1415` at 12:57:38, and `pc-1423` and `pc-1416` at 12:57:54.

## After the run

- **SSH between lab machines:** port 22 is open on the four workers, but `entrar` needs a key or a
  password. From `pc-1427`, `ssh entrar@10.22.146.88` gave
  `Permission denied (publickey,gssapi-keyex,gssapi-with-mic,password)`. The discovery trace and the
  chaos scripts need a key set up first.
- **Reboot of `pc-1415`** after `node.sh down`: `up 1 minute`, Docker 29.6.2, `~/boogle` and the volume
  `boogle-pc-1415_consul-data` still there.

## Files

As in `lab-2026-12-02-smoke`, collected after this run: `pc-1427/` has the control outputs of the
load (`control-20261202T131314Z.txt`) and of the query check (`control-20261202T132056Z.txt`).
