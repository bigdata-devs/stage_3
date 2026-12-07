# Run `lab-2026-12-07-design-b`: Design B complete on five lab computers

First run of the second session of 2026-12-07 (`RUNBOOK.md`, "Fourth lab session", step 3). It is
the first deployment of **Design B** in the lab (`DECISIONS.md` #3):
- the index split by term across two shards, each a 3-member replica set;
- a config server replica set;
- one `mongos` on every machine;
- every search instance reading the shared index through its `mongos`.

It produces Design B's node-by-task matrix (statement §2.2) and its first load figures.

| | |
|---|---|
| Date | 2026-12-07, 10:47–11:20 UTC |
| Tag / commit | `lab-2026-12-07-2` / `d8c60a00332adf5c08d5896012753dc2c6a79d4f` (bundle built 2026-12-04T18:42:50Z) |
| Cluster file | `lab.hosts` in this folder (a copy of `deploy/cluster/lab-b.hosts` with the laptop's address of that day): `DESIGN=b` (`SEARCH_INDEX=datamart`, `POSTINGS_SPLIT_TERM=lentement`) |
| Machines | `docs/cluster/inventory.md`, session 2026-12-07 |
| Corpus | smoke set (20 books), then base set (1,000 books), from the laptop mirror |
| Laptop | eduroam Wi-Fi, `10.195.92.96`: bundle and results receiver (8090), mirror (8080) |

All five `collect.txt` name the tag above: this time the bundle deployed was the one the runbook
asked for.

These are single runs, not benchmark figures: no warm-up, no repetitions, no measurement window
(statement §4.1).

## Topology

Five physical computers, all Fedora Linux 44 with Docker 29.6.2 on the lab's wired network.

| Machine | LAN IP | Kind | Roles | MongoDB members | What else runs there |
|---|---|---|---|---|---|
| `pc-1427` | 10.22.146.91 | infra | – | `boogle`, `boogle-config`, `boogle-rs1` | gateway, Consul server, Garage, `mongos`, control (one-shot) |
| `pc-1424` | 10.22.146.88 | worker | ingestion, indexing, search | `boogle`, `boogle-config` | worker, Consul agent, `mongos` |
| `pc-1423` | 10.22.146.87 | worker | ingestion, indexing, search | `boogle`, `boogle-config` | worker, Consul agent, `mongos` |
| `pc-1415` | 10.22.146.79 | worker | ingestion, indexing, search | `boogle-rs1` (preferred primary) | worker, Consul agent, `mongos` |
| `pc-1416` | 10.22.146.80 | worker | ingestion, indexing, search | `boogle-rs1` | worker, Consul agent, `mongos` |

- **Service instances:** 4 of each service (ingestion, indexing, search), each on a different
  computer.
- **Data replicas:**
  - the index is split in two halves at the term `lentement`: `boogle` holds `MinKey -> lentement`
    (zone `postings-lower`), `boogle-rs1` holds `lentement -> MaxKey` (zone `postings-upper`);
  - each half has 3 copies, on 3 different computers;
  - the task list, the catalog and the rest of the datamart live on `boogle`, the primary shard,
    with 3 copies;
  - the shard map has 3 copies (`boogle-config`).
- Unlike Design A, no search instance holds an index of its own: each one reads both halves through
  the `mongos` of its machine.

## What was run

1. **Start-up.**
   - Every machine was cleaned of the first session's containers, volumes and networks.
   - Every machine fetched the bundle: `infra,data` on `pc-1427`, `worker,data` on the four
     workers. Every `lab_inventory.sh` line matched the cluster file.
   - `net_check.sh` from `pc-1427` reported all 21 ports `refused` and none `timeout`, including
     `mongo:27017` and `mongo-config:27019` on the three `data` machines and `mongo-rs1:27018` on
     the three `rs1` machines.
   - `node.sh data` on the five machines: 9 MongoDB members, all `Healthy`, all on new volumes.
   - `node.sh init pc-1427`: the three replica sets initiated, each with a primary; both shards
     added with their zones; `balancer enabled: false`.
   - `node.sh up` on `pc-1427`, then on the four workers.
2. **`node.sh status`:**
   - five Consul members `alive`;
   - each replica set with one `PRIMARY` and two `SECONDARY` members. `boogle-rs1` moved its primary
     from `pc-1427` to `pc-1415` at 10:49:07.840, a priority takeover;
   - the two chunks `MinKey -> lentement on boogle` and `lentement -> MaxKey on boogle-rs1`, with 0
     postings each;
   - the largest clock offset between shard members: **1 ms**;
   - the four workers in the routing pool. In Design B an empty index is already servable.
3. **Smoke load** (`pc-1427/control-20261207T110145Z.txt`): `indexed=20 failed=0` in 4.0 s.
4. **Expected answers** (`control-20261207T110330Z.txt`): `checked=29 mismatched=0 sets=[smoke]`.
   - There is nothing to wait for: a book is searchable as soon as its indexer has written it
     (`DECISIONS.md` #3, visibility rule).
   - Every answer has `index_version=""`, because Design B has no snapshots.
   - The gateway sent the 29 queries to the four workers in turn.
5. **Base load** (`control-20261207T110555Z.txt`):

   ```
   [CONTROL] run finished indexed=1000 skipped=0 failed=0 pending=0 elapsed=1m43.81s books_per_second=9.63
             ingest_step_total=6m26.205s ingest_step_avg=386ms index_step_total=52m16.724s index_step_avg=3.137s
   ```

6. **Expected answers with both sets** (`control-20261207T111119Z.txt`):
   `checked=29 mismatched=0 sets="[smoke base]" books=1020`.
7. **Index placement after the base load** (`node.sh status`, read on the screen; `pc-1427/status.txt`
   was taken a few minutes later and shows the same):

   | Shard | Machines | Postings | Share |
   |---|---|---|---|
   | `boogle` (`MinKey -> lentement`) | `pc-1427`, `pc-1424`, `pc-1423` | 3,071,518 | 50.02 % |
   | `boogle-rs1` (`lentement -> MaxKey`) | `pc-1427`, `pc-1415`, `pc-1416` | 3,069,469 | 49.98 % |

   The split term was chosen so that each half holds half of the base postings, and it does.
   The total, 6,140,987, is the posting count of Design A's snapshot 2 for the same 1,020 books
   (`lab-2026-12-07-design-a`).
8. **Results off the lab:** five machines accepted, every checksum matched, after one mistake (see
   below).

## Load compared with Design A (`lab-2026-12-07-design-a`)

Same day, same machines, same corpus, but different bundles and a single run each, so this is an
indication, not a paired comparison (statement §4.1).

| | Design A (replica set) | Design B (two shards) |
|---|---|---|
| Base load, 1,000 books | 71.7 s (13.9 books/s) | **103.8 s (9.6 books/s)** |
| Average ingest step | 404 ms | 386 ms |
| Average index step | 2.144 s | **3.137 s** |
| Last book to searchable by every instance | 36.7–38.6 s (quiet time, publish, load) | at once: no publication step |

- **Ingestion costs the same:** it writes to Garage and to the task list, which both designs share.
- **Indexing is about 50 % slower.** Each book writes its postings through `mongos` into both
  shards, and each shard waits for a majority of its three members. In Design A they go to one
  replica set.
- **Visibility is the other side of the trade-off:** in Design B a book is searchable as soon as it
  is indexed, while Design A needs ~37 s more to publish and load a snapshot.

## Node-by-task evidence (statement §2.2)

`scripts/node_task_matrix.sh results/lab-2026-12-07-design-b`, counted from the worker logs:

| Worker | Ingestion tasks | Indexing tasks | Publish tasks | Searches served | Example IDs |
|---|---|---|---|---|---|
| `pc-1415` | 276 | 264 | 0 | 15 | `ingest:1080`, `index:844`, `request_id=26670a39ecbc6641a36f5585deab05e9` |
| `pc-1416` | 275 | 253 | 0 | 15 | `ingest:521`, `index:1080`, `request_id=f78b5dadce95d8cc724dfe96ef14bcc7` |
| `pc-1423` | 242 | 245 | 0 | 14 | `ingest:43`, `index:1342`, `request_id=5671708b7612fb0f9d39a1e4290d73b8` |
| `pc-1424` | 227 | 258 | 0 | 14 | `ingest:1952`, `index:76`, `request_id=605c04ba685d749b0e3a18d9e56d75af` |

- **Totals:** 1,020 books ingested, none ingested but not indexed, and no task finished more than
  once.
- **Across machines:** 763 books were indexed on another machine than the one that ingested them.
- **No publish tasks:** Design B has none.
- **Every worker ingested, indexed and served searches** with the software and configuration of the
  bundle. The 58 searches are the two query checks (2 × 29). The gateway log
  (`pc-1427/boogle-pc-1427-nginx-1.txt`) has the same 58 `GET /search` lines.

## A mistake while collecting

The first `collect.sh send` round used wrong machine names on two computers:

- one machine sent as `pc-1423` (11:17:28) with no container logs. The real `pc-1423` sent at
  11:17:50 and replaced every file;
- `pc-1423` sent as `pc-1427` (11:17:30). It overwrote `collect.txt`, `status.txt` and `SHA256SUMS`
  of `pc-1427`'s folder. The logs already uploaded stayed, but the checksum list no longer named
  them.

`pc-1427` sent again with its own name at 11:20:21, from its local copy, which still held the four
control outputs. After that, every folder matched its checksums and every `collect.txt` names its
own `hostname`. `pc-1427/status.txt` and its logs are from 11:20, a few minutes after the run.

**Lesson:** check the prompt (`entrar@pc-14XX`) before running `send`. `collect.sh` could also
refuse a machine name that does not match `hostname`.

## Files

- One folder per machine: the docker logs of every container, `status.txt`, `collect.txt` (run,
  machine, tag, commit) and `SHA256SUMS`.
- `pc-1427/` also has the four control outputs.
- `lab.hosts`: the cluster file of the session, with the laptop's address of that day.
