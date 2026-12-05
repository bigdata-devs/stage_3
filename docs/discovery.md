# Discovery, Readiness and the Search Gateway

How workers join and leave the routing pool on their own (statement §3.3, `DECISIONS.md` #18).
Every worker registers each of its roles in **Consul** as it starts; Consul runs each role's
**readiness check**; **consul-template** renders the search instances whose check passes into the
**nginx** upstream of the gateway and reloads nginx when that set changes.

```mermaid
sequenceDiagram
    participant W as Worker (search role)
    participant C as Consul agent
    participant T as consul-template
    participant N as nginx (gateway)
    participant U as Client

    W->>C: PUT /v1/agent/service/register<br/>boogle-search-<node>, LAN IP:port, check
    loop every 2 s
        C->>W: GET /health/ready/search
        W-->>C: 200 ready / 503 not_ready
    end
    C-->>T: blocking query: passing set changed
    T->>T: render upstream search_replicas, log membership
    T->>N: SIGHUP (reload, no dropped connections)
    U->>N: GET /search?q=whale
    N->>W: GET /search?q=whale + X-Request-ID
    W-->>N: 200 + X-Served-By: <node>
    N-->>U: 200 + X-Request-ID, X-Served-By, X-Upstream
```

## Public API, internal endpoints and path translation

The gateway is the only public entry. It publishes the Search API on port 7003 and forwards
**without path translation**: the public route and the instance route are the same path.

| Public route (gateway `:7003`) | Instance endpoint (worker, search role) | Translation |
|---|---|---|
| `GET /search` | `GET /search` | none |
| `GET /search/filters` | `GET /search/filters` | none |
| `GET /books/{book_id}` | `GET /books/{book_id}` | none |
| `GET /swagger/search/*` | `GET /swagger/search/*` | none; deliberately exposed, it documents only the public API |
| anything else | — | `404 {"error":"not_found"}` at the gateway |

When no search instance is ready, or none answers within the retries, the gateway answers
`503 {"error":"no_ready_instance"}` with `Retry-After: 2`.

Internal endpoints never go through the gateway. They are reached directly on each worker's own
port, from the lab network only:

| Endpoint | Who calls it | Meaning |
|---|---|---|
| `GET /health/live` | operators, Docker | the process answers HTTP; always `200` |
| `GET /health/ready/{role}` | the Consul check of that role, Docker healthchecks | `200` when every dependency of the role is usable, else `503`; `404` for a role the worker does not run |
| `GET /health/ready` | operators | readiness of all the worker's roles together |
| `/ingest/*`, `/index/*`, `/swagger/{ingestion,indexing}/*` | operators, scripts | internal role APIs (`docs/api_inventory.md`) |

The gateway's own internal port, 8081, serves `GET /healthz` and `GET /routing` (the rendered
upstream, i.e. the effective routing membership). Compose publishes it on the loopback interface
only.

## What "ready" means per role

Readiness reflects whether the role can do its job **now**, not only whether the process runs.
Each check runs within an 800 ms budget, below the 1 s timeout Consul gives it.

| Role | Checks (`/health/ready/{role}` body lists each with `pass`/`fail` and detail) |
|---|---|
| search | `datamart` (ping MongoDB) and `published_index`: reads the version pointer and one document of both collections of the published version; the detail names the version a search would read. In Design A (`-search-index snapshots`, `DECISIONS.md` #25), the only check is `index_snapshot`: the rule below, with a detail that names the snapshot served, the latest one known, how far behind the instance is and why ([`docs/design_a.md`](design_a.md)). In Design B (`DECISIONS.md` #3) the checks are the same, and the unfiltered read of `postings_v<n>` reaches both shards, so an instance is ready only while both halves of the index can be read ([`docs/design_b.md`](design_b.md)) |
| ingestion | `datamart` (the task list) and `book_store` (the Garage bucket, or the local datalake folder) |
| indexing | `datamart` (the task list and the index) and `book_store` |

A worker that runs several roles registers one instance per role, each with its own check, so a
failing book store takes its ingestion instance out of the pool without touching its search
instance. Design A replaces the search `published_index` probe (`DECISIONS.md` #25): an
instance is ready when it has a verified index version loaded in memory and does not know of a
published version more than T seconds newer. If it cannot read the version pointer, it stays ready
with the last version it knew, and every response names the version it served
(`X-Index-Version`). The probe is one function per role (`cmd/worker/health.go`), so nothing else
changes.

On `SIGTERM` the worker turns every readiness answer into `503 draining`, deregisters its
instances, waits 3 s for the gateway to drop it, then drains its in-flight requests and stops.

## Registration

| Item | Value |
|---|---|
| Service name | `boogle-<role>`: `boogle-search`, `boogle-ingestion`, `boogle-indexing` |
| Instance ID | `boogle-<role>-<node>`; a worker restarted on the same node replaces its old entry |
| Address and port | `-advertise` (below) |
| Tags and meta | `role:<role>`, `node:<node>`; meta `node`, `roles` (all roles of the worker) |
| Check | HTTP `GET http://<advertise>/health/ready/<role>` every 2 s, timeout 1 s; a new instance starts `critical`, so it gets no traffic before its first pass |
| Reaping | an instance critical for 1 min is deregistered by Consul; a live worker re-registers within 10 s if its entry disappears (agent restart, reaping) |

Only `boogle-search` feeds the gateway. The other two roles register too, so the Consul catalog
records which node runs which role at any moment (evidence for the node-by-task matrix, §2.2).

Worker flags (`cmd/worker`):

| Flag | Meaning |
|---|---|
| `-consul` | URL of the Consul agent on this machine, e.g. `http://localhost:8500`. Empty (the default) disables registration: local runs and tests behave as before |
| `-advertise` | `host:port` other machines reach this worker at, required with `-consul`. **In the lab: the host's LAN IP and the published port, never a container IP** (`CLAUDE.md` §1). An empty host (`:7003`) takes the first non-loopback IPv4 address of the process, which inside a container is the container's address: valid only inside one compose project |

`CONSUL_HTTP_TOKEN`, when set, is sent as the ACL token.

## The gateway (`deploy/gateway`)

Image `boogle-engine/gateway`: `nginx:1.28-alpine` plus `consul-template` 0.43.1 as its
supervisor. consul-template watches the passing `boogle-search` instances with a blocking query,
renders `/etc/nginx/upstreams/search.conf`, logs one `[GATEWAY] routing membership` line per change
and sends nginx `SIGHUP`. The Consul address comes from `CONSUL_HTTP_ADDR`.

Between a crash and the failed check, nginx still sends requests to the dead instance. It retries
them on another instance when the connection is refused or not accepted within 1 s
(`proxy_next_upstream error timeout`, two tries), so the client does not see the gap. Slow searches
are not retried: the instance's own 15 s write timeout ends them before the gateway's 20 s read
timeout.

The opposite gap comes when a killed machine is brought back: for a few seconds the gateway can
route to its search instance before Consul knows it is not ready. The restarted Consul agent rejoins
the cluster first, and the catalog keeps the readiness check `passing` from before the kill until the
agent's first sync (seen in the E4c rehearsal of Design A, 2026-12-05: about 1000 failed searches in
3 s). In Design A the instance has no index version loaded yet and answers `503 index_not_loaded`;
the gateway retries that status on another instance too (`proxy_next_upstream ... http_503`), so the
client does not see this gap either. A Design B instance reads the shared index through MongoDB and
can answer at once.

## Request identifiers

nginx gives every request an ID (`$request_id`) and sends it as `X-Request-ID`. The worker keeps a
well-formed incoming ID (1-64 characters of `A-Za-z0-9._-`) or makes a new one, returns it with
`X-Served-By: <node>`, and logs one `[HTTP] request` line with `request_id`, `node`, `path`,
`status` and `duration_ms` (health probes are not logged). The gateway log line carries the same
`request_id` with `upstream=` and `served_by=`, so one request can be followed from the gateway
into the instance that served it. With `-search-index snapshots` (Design A, `DECISIONS.md` #25)
the worker also returns `X-Index-Version: <snapshot sequence>`, the version that answered, and the
gateway logs it as `index_version=` (empty in Design B).

## Local deployment (compose)

`docker compose up -d --build` starts a single development Consul agent (`consul agent -dev`, UI
and API on `127.0.0.1:8500`), the workers with `-consul http://consul:8500 -advertise :<port>`,
and the gateway as service `nginx`. `--scale search=N` adds or removes search instances while
everything runs.

```bash
curl -s localhost:8081/routing                                   # effective routing pool
curl -s localhost:8500/v1/health/checks/boogle-search            # Consul health of every instance
curl -si "localhost:7003/search?q=whale" | grep -i 'x-served-by\|x-request-id'
```

## Multi-machine deployment

Commands in [RUNBOOK.md](../RUNBOOK.md); decision in `DECISIONS.md` #20. Rehearsed on one computer
with the LAN address (infra plus two workers); not yet run on several machines.

- **One Consul server**, on the infrastructure machine (`deploy/compose.infra.yml`), started with
  `-server -bootstrap-expect 1`. That machine is outside the fault plan, so one server is enough:
  with three or five servers on worker machines, stopping two or three of them in a chaos test
  would leave Consul without a majority and freeze the registry.
- **One client agent per worker machine** (`deploy/compose.worker.yml`), with `-retry-join` to the
  server. Every agent runs with `-advertise <host LAN IP>` and publishes its gossip port (`8301`,
  tcp and udp); the server also publishes `8300` (RPC). The HTTP API stays inside each machine.
- Workers: `-consul http://consul:8500` (the agent of their own machine) and
  `-advertise <host LAN IP>:<published port>`. The agent runs the readiness checks against that
  address, so they go through the published port like the gateway's requests.
- Gateway: on the infrastructure machine, `CONSUL_HTTP_ADDR=consul:8500`, the server itself.

## Tracing a join, a leave and a recovery

`scripts/trace_discovery.sh` produces the evidence §3.3 asks for. With steady searches going
through the gateway, it makes one search instance join, become unavailable (`docker kill`, not a
graceful stop) and come back, and for each phase records in milliseconds after the action:

- `registered`, `consul_<state>`: when Consul's health state of the instance changed;
- `routing_in` / `routing_out`: when the gateway's rendered pool changed;
- `first_request_served`: the first request that instance answered after joining or recovering.

Output in `results/<run_id>/`:

| File | Content |
|---|---|
| `events.csv` | `phase,event,node,epoch_ms,ms_after_action`: the propagation times |
| `states.log` | every change of Consul state and routing pool, with the whole pool |
| `requests.log` | every request: time, status, serving node, request ID |
| `requests_summary.txt` | per phase: requests, failed ones, ones served by the traced instance |
| `gateway.log`, `search.log` | compose logs: membership lines, access lines with request IDs |
| `consul_checks_end.json`, `routing_end.conf`, `run.txt` | final state; commit and tag of the run |

Defaults drive the local compose stack. In the lab, run it on the gateway machine with `NODE` and
the three actions (`JOIN_CMD`, `LEAVE_CMD`, `RECOVER_CMD`) given explicitly; the header of the
script shows an example.
