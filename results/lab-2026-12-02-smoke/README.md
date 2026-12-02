# Run `lab-2026-12-02-smoke`: the common base, results collection and Design A publication

Second lab session, first of its two runs (`RUNBOOK.md`, "Second lab session (2026-12-02)", step 2).
It closes the parts of Phase 1 that had never run in the lab:
- taking the results off with `scripts/collect.sh`;
- checking the 29 expected answers through the gateway;
- checking that the gateway's access log has every search.

It also shows the Design A automatic snapshot publication (`DECISIONS.md` #25) across machines.
Search still read MongoDB in this bundle; the search instances did not load the snapshots yet.

| | |
|---|---|
| Date | 2026-12-02, 12:56–13:11 UTC |
| Tag / commit | `lab-2026-12-02` / `0f2452d84f0595fde549bdc0d66033b99b18b5e4` (bundle built 2026-11-30T19:57:43Z) |
| Cluster file | `deploy/cluster/lab.hosts` (committed with this run): `PUBLISH_QUIET=10s`, `PUBLISH_MAX_WAIT` default 2m |
| Machines | `docs/cluster/inventory.md`, session 2026-12-02 |
| Corpus | smoke set (20 books), from the laptop mirror |
| Laptop | eduroam Wi-Fi, `10.195.38.167`: bundle (8090), mirror (8080), results receiver (8090) |

## Topology

Same five physical computers and roles as on 2026-11-18. All run Fedora Linux 44 with Docker 29.6.2,
on the lab's wired network.

| Machine | LAN IP | Kind | Roles | What runs there |
|---|---|---|---|---|
| `pc-1427` | 10.22.146.91 | infra | – | MongoDB, Garage, Consul server, gateway, control (one-shot) |
| `pc-1424` | 10.22.146.88 | worker | ingestion, indexing, search | Consul client agent, `cmd/worker` |
| `pc-1423` | 10.22.146.87 | worker | ingestion, indexing, search | Consul client agent, `cmd/worker` |
| `pc-1415` | 10.22.146.79 | worker | ingestion, indexing, search | Consul client agent, `cmd/worker` |
| `pc-1416` | 10.22.146.80 | worker | ingestion, indexing, search | Consul client agent, `cmd/worker` |

## What was run

1. **Bundle.** `fetch.sh` on every machine (`infra` on `pc-1427`, `worker` on the rest). The laptop's
   IP had changed since 2026-11-18, so `lab.hosts` was corrected and republished with
   `bundle.sh hosts` before any machine fetched.
2. **Leftovers from 2026-11-18.** Every machine still had the Boogle containers and volumes of the
   previous session. Docker had restarted them on its own at boot (`restart: unless-stopped`), with
   the old images, and `pc-1427` still had the old datamart. They were all removed (containers,
   volumes and networks named `boogle-`) before start-up. See "Findings".
3. **Network check** from `pc-1427`: every port `refused`, none `timeout`.
4. **Start-up.** `node.sh up` on `pc-1427` (12:56), then on the four workers. `pc-1427/status.txt`
   has the result of `node.sh status`:
   - five Consul agents `alive`;
   - the four workers in the gateway's search pool.
5. **Smoke ingest** from `pc-1427` (`pc-1427/control-20261202T130101Z.txt`):

   ```
   [CONTROL] run finished indexed=20 skipped=0 failed=0 pending=0 elapsed=2.004s books_per_second=9.98
   ```

6. **Automatic publication.** The rule ran on all four workers, and only one task was submitted.
   `pc-1423` submitted it and `pc-1424` ran it:

   | Time (UTC) | Node | Event |
   |---|---|---|
   | 13:01:03.495 | – | last index task done |
   | 13:01:13.754 | `pc-1423` | `[PUBLISH] publication requested task_id=publish:1 reason=quiet` (10.3 s later) |
   | 13:01:14.274 | `pc-1424` | `[PUBLISH] snapshot exported books=20 postings=133200 bytes=531382 read_ms=451 write_ms=28` |
   | 13:01:14.300 | `pc-1424` | `[PUBLISH] snapshot published published_sequence=1 sha256=237cfec2…` |

   The SHA-256 is the one the same image produced on Javier's laptop (`DECISIONS.md` #25).
7. **Expected answers through the gateway**, twice (`control-20261202T130551Z.txt`,
   `control-20261202T130755Z.txt`):

   ```
   [CONTROL] query check finished checked=29 mismatched=0 sets=[smoke] books=20
   ```

   The 58 searches were spread over the four workers: `pc-1415` 15, `pc-1416` 15, `pc-1423` 14,
   `pc-1424` 14.
8. **Results off the lab.** `collect.sh send lab-2026-12-02-smoke <machine>` ran on the five machines,
   and `collect.sh accept` on the laptop: 5 machines accepted, every checksum matched.

## Gateway access log

`pc-1427/boogle-pc-1427-nginx-1.txt` has **58 `GET /search` lines for the 58 searches**, each with
its `request_id`, `upstream` and `served_by`. The gap of 2026-11-18 (lines lost to the buffered
access log) does not happen any more with the unbuffered log.

## Findings

- **Lab disks are not wiped on reboot.** All five machines kept the containers, volumes and images of
  2026-11-18, and Docker restarted those containers at boot. `pc-1415` was rebooted at the end of the
  session (`uptime -p`: `up 1 minute`) and kept Docker, `~/boogle` and its Consul volume. Every
  session must start by removing the previous session's `boogle-` containers, volumes and networks
  (`DECISIONS.md` #9). An "empty replacement node" in a chaos test has to be emptied on purpose.
- The laptop's eduroam IP changes between sessions: check it before publishing `lab.hosts`.

## Files

| Folder | Contents |
|---|---|
| `pc-1427/` | `docker logs` of consul, garage, mongo and nginx (gateway); `status.txt` (`node.sh status`); the three control outputs; `collect.txt` |
| `pc-14xx/` | `docker logs` of the worker and its Consul agent; `status.txt`; `collect.txt` |

Every folder has `SHA256SUMS`, checked by `collect.sh accept`.
