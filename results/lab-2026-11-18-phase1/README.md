# Run `lab-2026-11-18-phase1`: the common base on five lab computers

First deployment of Boogle Engine on the lab hardware: the Phase 1 common base (no Design A or B
yet), following `RUNBOOK.md`, "First lab session", levels 1 and 2.

| | |
|---|---|
| Date | 2026-11-18, 13:09–13:45 UTC |
| Tag / commit | `lab-2026-11-18` / `7a715c504973b40dcb0c442c4de2dd128a4e2617` |
| Cluster file | `deploy/cluster/lab.hosts` (committed with this run) |
| Machines | `docs/cluster/inventory.md`, session 2026-11-18 |
| Corpus | smoke set (20 books) and 12 books of the base set, from the laptop mirror |

## Topology

Five physical computers on the lab's wired network, all Fedora Linux 44 with Docker 29.6.2. The
load-generator laptop was on eduroam Wi-Fi and served the bundle (port 8090) and the book mirror
(port 8080).

| Machine | LAN IP | Kind | Roles | What runs there |
|---|---|---|---|---|
| `pc-1427` | 10.22.146.91 | infra | – | MongoDB, Garage, Consul server, gateway (nginx + consul-template) |
| `pc-1424` | 10.22.146.88 | worker | ingestion, indexing, search | Consul client agent, `cmd/worker` |
| `pc-1423` | 10.22.146.87 | worker | ingestion, indexing, search | Consul client agent, `cmd/worker` |
| `pc-1415` | 10.22.146.79 | worker | ingestion, indexing, search | Consul client agent, `cmd/worker` |
| `pc-1416` | 10.22.146.80 | worker | ingestion, indexing, search, then **search** only | Consul client agent, `cmd/worker` |

One worker process per machine. Supporting infrastructure is only on `pc-1427`. Its hardware
differs (i5-12400F, 31 GiB), and the four workers are identical (i7-9700, 15.5 GiB).

## What was run

All commands are in `RUNBOOK.md`.

1. **Network check.** `scripts/net_check.sh deploy/cluster/lab.hosts` on every machine before
   start-up: every port was `refused`, none `timeout`. The machines reach each other.
2. **Start-up.** `scripts/node.sh up` on `pc-1427`, then on each worker.
   `scripts/node.sh status pc-1427` (`pc-1427/status-pc-1427.txt`) shows:
   - the five Consul agents `alive`;
   - the four workers in the gateway's search pool.
3. **Smoke ingest from `pc-1427`.** The control output, copied from the terminal:

   ```
   [CONTROL] ingest tasks submitted new=20 already_listed=0 already_indexed=0
   [CONTROL] run finished indexed=20 skipped=0 failed=0 pending=0 elapsed=2.003s books_per_second=9.98
   ```

4. **Searches through the gateway** (`GET http://10.22.146.91:7003/search?q=alice`). `X-Served-By`
   named `pc-1415`, `pc-1416`, `pc-1423` and `pc-1424` in turn.
5. **Role change.** `pc-1416` was changed to `search` in `lab.hosts`, republished with
   `bundle.sh hosts`, then `fetch.sh` and `node.sh up pc-1416` were run on that machine. No source
   change and no new image were involved. Its new container starts with `roles=search`
   (`pc-1416/boogle-pc-1416-worker-1.txt`, 13:33:01).
6. **Second ingest from `pc-1427`**, 12 base books
   (`64720,54816,62923,4271,18465,63847,79865,48338,64086,12685,39710,61965`):

   ```
   [CONTROL] ingest tasks submitted new=12 already_listed=0 already_indexed=0
   [CONTROL] run finished indexed=12 skipped=0 failed=0 pending=0 elapsed=1.003s books_per_second=11.97
   ```

7. **Eight searches after the role change.** These requests were made from `pc-1423`. `pc-1416`
   still served two of them, for example `request_id=c86c823897ed695d6cfbe85c9a17104c`.
8. **Reboot check on `pc-1416`.** The machine was powered off and on (`uptime -p`: `up 1 minute`).
   Docker 29.6.2 was still installed, and `~/boogle` was still there.

The ingest/index rates above are not benchmark figures: there was no warm-up, no repetitions and
no measurement window.

## Node-by-task evidence (statement §2.2)

Derived from the worker logs (`task_id=` and `request_id=` on `[TASKS]` and `[HTTP] request`
lines; each line carries `node=`).

| Worker | Ingestion tasks | Indexing tasks | Searches served | Example IDs |
|---|---|---|---|---|
| `pc-1415` | 11 | 8 | 7 | `ingest:11`, `index:74`, `request_id=2825559edb4b289854cb88434cc0996d` |
| `pc-1424` | 11 | 5 | 6 | `ingest:26`, `index:43`, `request_id=c52ae2771ea63d941210f59cc450f11d` |
| `pc-1423` | 5 | 8 | 6 | `ingest:74`, `index:4271`, `request_id=30b060d05ca6d0b4dac7813670cb0a73` |
| `pc-1416` | 5 | 11 | 5 + 2 | `ingest:1080`, `index:26`, `request_id=2700bac1e040a4a2638323ddfe744cd0` |

- **Totals:** 32 ingestion tasks and 32 indexing tasks, one per book, each done by exactly one node.
- **No book was done twice:** no book was ingested or indexed by two nodes.
- **Across machines:** 21 of the 32 books were indexed on a different machine from the one that
  ingested them.
- **After the role change, `pc-1416` ran no ingestion or indexing task.**

Example trace, book 74 (`grep "book_id=74 "`):

| Time (UTC) | Node | Event |
|---|---|---|
| 13:15:09.657 | `pc-1423` | `[TASKS] task claimed task_id=ingest:74` |
| 13:15:09.949 | `pc-1423` | `[INGESTION] book stored` |
| 13:15:09.954 | `pc-1423` | `[TASKS] task done task_id=ingest:74` |
| 13:15:10.156 | `pc-1415` | `[TASKS] task claimed task_id=index:74` |
| 13:15:10.772 | `pc-1415` | `[TASKS] task done task_id=index:74` |

Search can then be served by any of the four workers.

## Routing membership

These lines come from `[GATEWAY] routing membership` in `pc-1427/boogle-pc-1427-nginx-1.txt`, one
line per change of the search pool that consul-template renders.

| Time (UTC) | Search pool | Event |
|---|---|---|
| 13:09:23 | empty | gateway started before any worker |
| 13:10:05 | `.88` | `pc-1424` joins |
| 13:10:23 | `.87 .88` | `pc-1423` joins |
| 13:10:56 | `.80 .87 .88` | `pc-1416` joins |
| 13:11:45 | `.79 .80 .87 .88` | `pc-1415` joins |
| 13:32:56 | `.79 .87 .88` | `pc-1416` leaves: its container is recreated by the role change |
| 13:33:03 | `.79 .80 .87 .88` | `pc-1416`, now `search` only, is back: worker ready at 13:33:01, pool updated about 2 s later |

This is incidental evidence that discovery and readiness work across machines. It is not the
traced join/leave/recover of statement §3.3: no searches were running during the change, so it
does not show whether any of them failed. That trace is done per design in Phases 2 and 3.

## Findings

- **Network is one-way.** The lab machines reach the laptop on eduroam Wi-Fi, so bundle, mirror and
  uploads work. The laptop cannot open connections into the lab network: a `curl` from the laptop to
  ports 7000, 7003 and 8099 on lab machines timed out. Any tool that must run on the laptop and call
  the cluster (load generator, chaos scripts) needs to account for this.
- **Collecting logs.** The files below were uploaded from each machine to a temporary HTTP receiver
  on the laptop (`curl -T`). This is not yet a script in the repository (`PLAN.md`).
- **Reboot.** One power cycle on one machine kept both Docker and the home folder
  (`DECISIONS.md` #9 updated). One observation only.
- **Not captured:**
  - Part of the gateway's access lines. `pc-1427/boogle-pc-1427-nginx-1.txt` has the 8 searches of
    13:42:59, each with its `request_id`, `upstream` and `served_by`. It does not have the 18
    searches the workers served between 13:16 and 13:20, before the gateway reloads of
    13:32:56 and 13:33:03. The most likely cause is the buffered access log (`buffer=64k
    flush=1s`): those lines were never written. The cause is not reproduced on the laptop. The
    access log is unbuffered since then (`deploy/gateway/nginx.conf`).
  - The body of the search responses (`-o /dev/null`).
  - The control output, which is copied above by hand from the terminal.

## Files

| Folder | Contents |
|---|---|
| `pc-1427/` | `docker logs` of consul, garage, mongo and nginx (gateway); `status-pc-1427.txt` (`node.sh status`) |
| `pc-14xx/boogle-pc-14xx-*.txt` | `docker logs` of the worker and Consul agent at the end of the session |
| `pc-14xx/logs-pc-14xx.txt` | worker log after the smoke ingest |
| `pc-14xx/logs-pc-14xx-2.txt` | worker log after the second ingest (`pc-1416`, `pc-1423`) |

`pc-1416`'s worker container was recreated by the role change. Its smoke-ingest history is only in
`logs-pc-1416.txt`.
