# Run `lab-2026-12-07-discovery-a`: discovery and readiness-based routing in Design A

Second run of the session of 2026-12-07 (`RUNBOOK.md`, "Third lab session (2026-12-07)", step 4),
on the cluster of `lab-2026-12-07-design-a`, without restarting it. It traces, in Design A, one
search instance joining the routing pool, leaving it when it becomes unavailable, and serving again
after it recovers (statement §3.3). A stream of searches went through the gateway the whole time.

| | |
|---|---|
| Date | 2026-12-07, 09:40:13–09:40:30 UTC |
| Tag / commit | `lab-2026-12-03` / `93f3915ddfeabecae17a4b39bff249c2abea46c8` (see `*/collect.txt`, and "Deployed tag" in `lab-2026-12-07-design-a`) |
| Cluster, machines, laptop | as in `lab-2026-12-07-design-a` (see its README and its `lab.hosts`) |
| Index state | snapshot 2 (1,020 books), already published |
| Instance traced | `pc-1416` (`boogle-search-pc-1416`, `10.22.146.80:7000`) |

`pc-1427/run.txt` says `commit=unknown tag=none`, because `~/boogle` on the lab machines is the
unpacked bundle, not a git checkout. The tag and the commit are in each machine's `collect.txt`.

## What was run

1. **SSH key.** `pc-1427` served its public key with `python3 -m http.server`, and `pc-1416` appended
   it to `~/.ssh/authorized_keys`. The first attempt failed with `curl: (7) Failed to connect`,
   because `pc-1416` asked before the server was listening. The second worked:
   `ssh -o BatchMode=yes entrar@10.22.146.80 hostname` printed `pc-1416`.
2. `node.sh down pc-1416` on `pc-1416`. Consul then listed only `pc-1415`, `pc-1423` and `pc-1424`.
3. `scripts/trace_discovery.sh` on `pc-1427`, with `NODE=pc-1416` and three actions sent by SSH:
   - join: `node.sh up pc-1416`, run in the background;
   - leave: `docker kill boogle-pc-1416-worker-1`;
   - recover: `docker start boogle-pc-1416-worker-1`.

## Results (`pc-1427/events.csv`, milliseconds after each action)

| Phase | Consul | Routing pool | First request served by `pc-1416` | Requests | Failed |
|---|---|---|---|---|---|
| **Join** (containers start, snapshot 2 downloaded and loaded) | registered +3,480; `passing` +5,364 | in +5,367 | +5,604 | 82 | 0 |
| **Leave** (worker killed) | `critical` +547 | out +550 | – | 23 | 0 |
| **Recover** (worker started, snapshot 2 loaded again) | `passing` +2,016 | in +2,019 | +2,177 | 39 | 0 |

- **No request failed** in any phase: 144 searches, all `200`.
- **Readiness follows the index state, not the process.** `pc-1416` was registered at +3.5 s but
  only turned `passing` at +5.4 s, once snapshot 2 was in memory. Only then did the gateway route
  to it.
- **The gateway follows Consul within 3 ms** in every phase: consul-template re-renders the pool on
  every health change.
- **Leaving took 0.55 s** from the kill, because the readiness check runs every 2 s and fails at
  once against a dead process.
- The gateway log records the same changes (`[GATEWAY] routing membership`):
  - 09:40:18 with `pc-1416`;
  - 09:40:22 without it;
  - 09:40:26 with it again.

  One request at 09:40:22 shows the gateway retrying on the next backend: it went to
  `upstream=10.22.146.80:7000, 10.22.146.87:7000` and was served by `pc-1423`.

On Linux, one probe loop of the trace is much shorter than the gaps above. The resolution note in
the script's header was written for Git Bash on Windows, where a loop takes 1–3 s.

## Files

- `pc-1427/`, the trace:
  - `events.csv` (the table above);
  - `states.log` (each change of Consul state and routing pool, with the pool members);
  - `requests.log` (every request: start time, status, serving node, request ID);
  - `requests_summary.txt`;
  - `consul_checks_end.json` and `routing_end.conf` (the state at the end);
  - `actions.log` (the output of the three actions).
- One folder per machine: the docker logs, `status.txt`, `collect.txt` and `SHA256SUMS`. The worker
  log of `pc-1416` covers its containers from the join onwards.
