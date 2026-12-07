# Run `lab-2026-12-07-design-a`: Design A complete on five lab computers

First run of the session of 2026-12-07 (`RUNBOOK.md`, "Third lab session (2026-12-07)", step 3). It
is the first deployment of **Design A complete** in the lab (`DECISIONS.md` #25, #26):
- the MongoDB replica set on three data machines;
- automatic snapshot publication;
- every search instance answering from the published snapshot in memory.

It produces the node-by-task matrix (statement §2.2) and the first load figures with the replica
set.

| | |
|---|---|
| Date | 2026-12-07, 09:02–09:26 UTC |
| Tag / commit | `lab-2026-12-03` / `93f3915ddfeabecae17a4b39bff249c2abea46c8` (bundle built 2026-12-02T17:15:17Z) |
| Cluster file | `lab.hosts` in this folder: `DESIGN=a` (`PUBLISH_QUIET=10s`, `PUBLISH_MAX_WAIT=2m`, `SEARCH_INDEX=snapshots`), three `data` machines |
| Machines | `docs/cluster/inventory.md`, session 2026-12-07 |
| Corpus | smoke set (20 books), then base set (1,000 books), from the laptop mirror |
| Laptop | eduroam Wi-Fi, `10.195.92.55`: bundle and results receiver (8090), mirror (8080) |

**Deployed tag.** The runbook says to deploy `lab-2026-12-07` (`a94601c`). The bundle deployed was
the one built on 2026-12-02 from `lab-2026-12-03` (`93f3915`), the parent of `a94601c`. The two
commits differ only in documentation:
- `PLAN.md`;
- `RUNBOOK.md`;
- the header comment of `deploy/cluster/lab.hosts`;
- one line of `deploy/design-a/README.md`.

The code, the images and the scripts are the same. The three runs of the session used this bundle.

These are single runs, not benchmark figures: no warm-up, no repetitions, no measurement window
(statement §4.1).

## Topology

Five physical computers, all Fedora Linux 44 with Docker 29.6.2 on the lab's wired network.

| Machine | LAN IP | Kind | Roles | `data` | What runs there |
|---|---|---|---|---|---|
| `pc-1427` | 10.22.146.91 | infra | – | yes | gateway, Consul server, Garage, MongoDB (preferred primary), control (one-shot) |
| `pc-1424` | 10.22.146.88 | worker | ingestion, indexing, search | yes | worker, Consul agent, MongoDB |
| `pc-1423` | 10.22.146.87 | worker | ingestion, indexing, search | yes | worker, Consul agent, MongoDB |
| `pc-1415` | 10.22.146.79 | worker | ingestion, indexing, search | no | worker, Consul agent |
| `pc-1416` | 10.22.146.80 | worker | ingestion, indexing, search | no | worker, Consul agent |

- **Service instances:** 4 of each service (ingestion, indexing, search), each on a different
  computer.
- **Data replicas:** the task list and the datamart have 3 copies (replica set `boogle`). The
  published snapshot is held once in Garage and once in the memory of each of the 4 search
  instances.

## What was run

1. **Start-up.**
   - Every machine was cleaned of the previous session's containers, volumes and networks.
   - Every machine fetched the bundle with its kinds.
   - `net_check.sh` from `pc-1427` reported every port `refused` and none `timeout`.
   - `node.sh data` ran on the three data machines, then `node.sh init` on `pc-1427`, then `up` on
     the five machines.

   `node.sh status` (`pc-1427/status.txt` shows its final state):
   - five Consul members `alive`;
   - `10.22.146.91:27017 PRIMARY` and two `SECONDARY` members;
   - an empty routing pool (`server 127.0.0.1:9 down`). That is expected: no search instance is
     ready before the first snapshot.
2. **Smoke load** (`pc-1427/control-20261207T090721Z.txt`): `indexed=20 failed=0` in 3.0 s.
3. **Snapshot 1, published by one worker at the request of another:**

   | Time (UTC) | Node | Event |
   |---|---|---|
   | 09:07:23.484 | – | last index task done |
   | 09:07:34.095 | `pc-1423` | `[PUBLISH] publication requested task_id=publish:1 reason=quiet` |
   | 09:07:34.837 | `pc-1416` | `[PUBLISH] snapshot exported books=20 postings=133200 read_ms=460` |
   | 09:07:34.926 | `pc-1416` | `[PUBLISH] snapshot published published_sequence=1 sha256=237cfec2…` |
   | 09:07:36.123–36.696 | all four | `[SEARCH] index snapshot loaded snapshot_sequence=1 books=20` |
   | 09:07:36–09:07:38 | gateway | the routing pool fills: `pc-1423`, `pc-1415`, `pc-1416`, `pc-1424` |

4. **Expected answers** (`control-20261207T091706Z.txt`): `checked=29 mismatched=0 sets=[smoke]`,
   every answer from `index_version=1`.
5. **Base load** (`control-20261207T091839Z.txt`):

   ```
   [CONTROL] run finished indexed=1000 skipped=0 failed=0 pending=0 elapsed=1m11.715s books_per_second=13.94
             ingest_step_total=6m43.941s ingest_step_avg=404ms index_step_total=35m44.001s index_step_avg=2.144s
   ```

6. **Snapshot 2:**

   | Time (UTC) | Node | Event |
   |---|---|---|
   | 09:19:50.785 | – | last index task done |
   | 09:20:02.097 | `pc-1423` | `publication requested task_id=publish:2 reason=quiet` (11.3 s later) |
   | 09:20:25.741 | `pc-1416` | `snapshot exported books=1020 postings=6140987 bytes=24742627 read_ms=22156 write_ms=1107` |
   | 09:20:26.225 | `pc-1416` | `snapshot uploaded and read back upload_ms=481` |
   | 09:20:26.231 | `pc-1416` | `snapshot published published_sequence=2 sha256=94afe20a…` |
   | 09:20:27.509–29.358 | all four | `index snapshot loaded snapshot_sequence=2 books=1020` |

   - **Every search instance served the full index 36.7–38.6 s after the last book was indexed:**
     11.3 s of quiet time, the 24.1 s publish task, then 1.3–3.1 s to download and load 24.7 MB.
   - **Both snapshots have the same SHA-256 as on 2026-12-02** (`237cfec2…`, `94afe20a…`): the same
     books give the same index, byte for byte.
7. **Expected answers with both sets** (`control-20261207T092434Z.txt`):
   `checked=29 mismatched=0 sets="[smoke base]" books=1020`.
8. **Results off the lab:** five machines accepted, every checksum matched.

## Cost of the replica set (compared with `lab-2026-12-02-base`)

The bundles differ (`lab-2026-12-02` had one `mongod` and no snapshot follower), so this is an
indication, not a paired comparison (statement §4.1).

| | 2026-12-02 (one `mongod`) | 2026-12-07 (replica set, `w: majority`) |
|---|---|---|
| Base load, 1,000 books | 37.9 s (26.4 books/s) | **71.7 s (13.9 books/s)** |
| Average index step | 1.155 s | 2.144 s |
| Average ingest step | 387 ms | 404 ms |
| Export read of the full index | 21.4 s | 22.2 s |
| Publish task | 23.0 s | 24.1 s |
| Last book to published snapshot | ~34 s | 35.4 s |

- **Indexing is about twice as slow.** Every write now waits until two of the three members, on two
  different computers, have it (`DECISIONS.md` #26). That is the price of losing no acknowledged
  write when one data machine fails.
- **Publication barely changes.** The export reads one consistent snapshot from one member.

## Node-by-task evidence (statement §2.2)

`scripts/node_task_matrix.sh results/lab-2026-12-07-design-a`, counted from the worker logs:

| Worker | Ingestion tasks | Indexing tasks | Publish tasks | Searches served | Example IDs |
|---|---|---|---|---|---|
| `pc-1415` | 211 | 262 | 0 | 15 | `ingest:10592`, `index:1080`, `request_id=6cb2e98574ce5e190e06d3cb088e4b25` |
| `pc-1416` | 291 | 255 | 2 | 15 | `ingest:43`, `index:11`, `publish:1`, `request_id=7d405d3f79031b42441feba0816ba24c` |
| `pc-1423` | 258 | 253 | 0 (requested both) | 14 | `ingest:201`, `index:844`, `request_id=cd01ed344ef0408c13ced556dc750667` |
| `pc-1424` | 260 | 250 | 0 | 14 | `ingest:1080`, `index:43`, `request_id=f980e764481f6d3ec0c2edcaa3394af1` |

- **Totals:** 1,020 books ingested, none ingested but not indexed, and no task finished more than
  once.
- **Across machines:** 777 books were indexed on another machine than the one that ingested them.
- **Every worker ingested, indexed and served searches** with the software and configuration of the
  bundle. The 58 searches are the two query checks (2 × 29). The gateway log
  (`pc-1427/boogle-pc-1427-nginx-1.txt`) has the same 58 `GET /search` lines.

## Files

- One folder per machine: the docker logs of every container, `status.txt`, `collect.txt` (run,
  machine, tag, commit) and `SHA256SUMS`.
- `pc-1427/` also has the four control outputs.
- `lab.hosts`: the cluster file of the session, with the laptop's address of that day.
