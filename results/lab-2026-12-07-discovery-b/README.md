# Run `lab-2026-12-07-discovery-b`: discovery and readiness-based routing in Design B

Second run of the second session of 2026-12-07 (`RUNBOOK.md`, "Fourth lab session", step 4), on the
cluster of `lab-2026-12-07-design-b`, without restarting it. It traces, in Design B, one search
instance joining the routing pool, leaving it when it becomes unavailable, and serving again after
it recovers (statement §3.3). A stream of searches went through the gateway the whole time.

| | |
|---|---|
| Date | 2026-12-07, 11:26:08–11:26:23 UTC |
| Tag / commit | `lab-2026-12-07-2` / `d8c60a00332adf5c08d5896012753dc2c6a79d4f` (see `*/collect.txt`) |
| Cluster, machines, laptop | as in `lab-2026-12-07-design-b` (see its README and its `lab.hosts`) |
| Index state | 1,020 books (smoke and base sets), in both shards |
| Instance traced | `pc-1416` (`boogle-search-pc-1416`, `10.22.146.80:7000`) |

`pc-1427/run.txt` says `commit=unknown tag=none`, because `~/boogle` on the lab machines is the
unpacked bundle, not a git checkout. The tag and the commit are in each machine's `collect.txt`.

## What was run

1. **SSH key.** `ssh -o BatchMode=yes entrar@10.22.146.80 hostname` on `pc-1427` printed `pc-1416`
   without asking anything: the key installed in the first session was still there.
2. `docker rm -f boogle-pc-1416-worker-1` on `pc-1416`. Its `boogle-rs1` member and its `mongos`
   kept running: the trace is about the search instance, not the shard.
3. `scripts/trace_discovery.sh` on `pc-1427`, with `NODE=pc-1416` and three actions sent by SSH:
   - join: `node.sh up pc-1416`, run in the background;
   - leave: `docker kill boogle-pc-1416-worker-1`;
   - recover: `docker start boogle-pc-1416-worker-1`.

## Results (`pc-1427/events.csv`, milliseconds after each action)

| Phase | Consul | Routing pool | First request served by `pc-1416` | Requests | Failed |
|---|---|---|---|---|---|
| **Join** (worker created and started) | registered +9; `passing` +2,518 | in +2,521 | +2,699 | 55 | 0 |
| **Leave** (worker killed) | `critical` +2,012 | out +2,015 | – | 34 | 0 |
| **Recover** (worker started again) | `passing` +2,027 | in +2,031 | +2,146 | 36 | 0 |

- **No request failed** in any phase: 125 searches, all `200`.
- **The gateway follows Consul within 4 ms** in every phase, as in Design A.
- **Readiness means "both shards can be read"** (`DECISIONS.md` #3). There is no index to load, so
  the instance is ready as soon as its first check passes. Joining took 2.5 s here, against 5.4 s in
  Design A, where the instance had to download and load snapshot 2 first.
- **Leaving took 2.0 s, against 0.55 s in `lab-2026-12-07-discovery-a`.** This is not a difference
  between the designs. The readiness check runs every 2 s (`CheckInterval` in
  `internal/consul/agent.go`) and fails at once against a dead process, so a kill is seen between 0
  and ~2 s later, depending on when it falls in the check's cycle.
- **The gateway retried 3 requests** while `pc-1416` was dead but still in the pool (11:26:14–15):
  they went to `upstream=10.22.146.80:7000, 10.22.146.87:7000` and were served by `pc-1423` with
  status `200`.
- The gateway log records the same changes (`[GATEWAY] routing membership`):
  - 11:26:10 with `pc-1416`;
  - 11:26:16 without it;
  - 11:26:20 with it again.

## Files

- `pc-1427/`, the trace:
  - `events.csv` (the table above);
  - `states.log` (each change of Consul state and routing pool, with the pool members);
  - `requests.log` (every request: start time, status, serving node, request ID);
  - `requests_summary.txt`;
  - `consul_checks_end.json` and `routing_end.conf` (the state at the end);
  - `actions.log` (the output of the three actions).
- One folder per machine: the docker logs, `status.txt`, `collect.txt` and `SHA256SUMS`. The worker
  log of `pc-1416` covers its container from the join onwards.
