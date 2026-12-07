# Run `lab-2026-12-07-fault-a`: one worker killed while searches go on (incomplete)

Third run of the session of 2026-12-07 (`RUNBOOK.md`, "Third lab session (2026-12-07)", step 5).
The plan was to kill `pc-1415` in the middle of loading the update set (200 books) while searches
went on: a rehearsal of the Phase 4 one-node fault (statement §5.1).

**What actually happened:** the load never started, and `pc-1415` was killed with only searches
running. This run shows search availability through a one-node fault. It does **not** show
ingestion or indexing through one, so it does not count as the §5.1 one-node scenario. That moves
to the Phase 4 fault tests.

| | |
|---|---|
| Date | 2026-12-07, 09:44:20–09:55:35 UTC |
| Tag / commit | `lab-2026-12-03` / `93f3915ddfeabecae17a4b39bff249c2abea46c8` (see `*/collect.txt`, and "Deployed tag" in `lab-2026-12-07-design-a`) |
| Cluster, machines, laptop | as in `lab-2026-12-07-design-a` (see its README and its `lab.hosts`) |
| Index state | snapshot 2 (1,020 books) during the whole run |
| Fault induced | **process stop**: `docker kill boogle-pc-1415-worker-1 boogle-pc-1415-consul-1` on `pc-1415` at **09:46:50** UTC. The machine stayed up and connected. |
| Declared limit | one worker without data is within the limit (`DECISIONS.md` #26) |

## What was run

1. On `pc-1427`, a loop sent `GET /search?q=whale` through the gateway every 0.2 s and wrote the time,
   status, serving node and `X-Index-Version` of each answer to `pc-1427/searches.log`.
2. On `pc-1427`, the update load was launched with `node.sh control`.
3. On `pc-1415`, about 3 s later, the worker and its Consul agent were killed.
4. The load never reported `run finished`, and the terminal showed errors that were not copied. The
   run was stopped, and the logs were collected with `pc-1415` still down.

## Why the load did not run

- No worker claimed any task after the base load: the last `[TASKS] task claimed` line in the four
  worker logs is at 09:19:44.
- There is no control output in `pc-1427/`. `node.sh control` saves one whenever the control
  finishes, so the command failed before reaching the control.
- The command ended in `| grep "run finished"`, which hid every error line. The most likely cause is
  a bad paste into the terminal.

**Lesson:** load commands in the fault tests are launched without filtering their output.

## Search availability through the fault

| | |
|---|---|
| Searches sent | 3,284, from 09:44:20.757 to 09:55:35.156 |
| Answered `200` | 3,284 (100 %), all from `index_version=2` |
| Failed, timed out or stale | 0 |
| Served by `pc-1415` | 183, the last at 09:46:50.345 |
| Served by the others | 1,035 `pc-1416`, 1,033 `pc-1423`, 1,033 `pc-1424` |

Timeline:

| Time (UTC) | Where | Event |
|---|---|---|
| 09:46:50 | `pc-1415` | worker and Consul agent killed |
| 09:46:50.345 | `searches.log` | last answer served by `pc-1415` |
| 09:46:51–09:46:53 | gateway | 3 requests tried `pc-1415` first and were retried on `pc-1416` (`upstream=10.22.146.79:7000, 10.22.146.80:7000`, status `200`) |
| 09:46:55 | gateway | `[GATEWAY] routing membership` without `pc-1415` |
| end of run | Consul | `pc-1415 ... failed` (`pc-1427/status.txt`) |

- **No search failed.** In the ~5 s before `pc-1415` left the pool, the gateway's retry on the next
  backend absorbed the dead instance.
- **Leaving took ~5 s here, against 0.55 s in `lab-2026-12-07-discovery-a`.** This time the Consul
  agent died with the worker, so its readiness check could not report `critical`. Consul saw the
  node as failed through gossip instead, which is slower.
- **No recovery was traced:** `pc-1415` was not brought back before collecting.

## Files

- `pc-1427/searches.log`: one line per search (UTC time, status, serving node, index version).
- One folder per machine: the docker logs, `status.txt`, `collect.txt` and `SHA256SUMS`. The logs of
  `pc-1415` end at the kill.
