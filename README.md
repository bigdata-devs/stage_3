# Boogle Engine — Stage 3: a distributed search cluster

Boogle Engine is the search engine of the *Big Data* course (ULPGC, Grado en Ciencia e Ingeniería de
Datos). It crawls books from Project Gutenberg, builds an inverted index and answers keyword
searches. Stage 3 runs it on a cluster of physical lab computers, in **two architecturally different
distributed designs**, and compares them under load and under controlled node failures:

- **Design A — full local index copies.** Every search instance holds the whole inverted index in
  memory, loaded from versioned snapshots that a `publish` task exports to the shared object store.
- **Design B — a partitioned index.** The index lives in a sharded MongoDB cluster, split by term in
  two shards of three members; every search reads it through the `mongos` router of its computer.

In both, every worker can ingest, index and search, instances are discovered with Consul, and an
nginx gateway routes searches only to the instances that are ready. **We recommend Design A for the
tested workload**: with four workers it served 33,781 searches/s within a 500 ms p95 guarantee
against 206 for Design B, and kept serving with three of its five computers down; Design B makes a
new book searchable in milliseconds instead of about a minute.

| | |
|---|---|
| **Report** | [`docs/report/report.pdf`](docs/report/report.pdf) (LaTeX source in [`docs/report/`](docs/report/)) |
| **Demonstration video** | [`[Stage 3] Search Engine Project – bigdata-devs (ULPGC)`](https://youtu.be/PJhArROMlWI), unlisted on YouTube, 5 min 34 s; its scenes and the runs they show are in the report's table "Video scenes" (section 4.9) |
| **Assignment statement** | [`docs/assignment/stage_3_instructions.md`](docs/assignment/stage_3_instructions.md) |
| **Results** | one folder per run in [`results/`](results/); A vs B tables in [`docs/analysis/`](docs/analysis/), figures in [`docs/figures/`](docs/figures/) |

## Results at a glance

From the paired runs of 2026-12-10 and 2026-12-11 (the report has every figure with its run ID).

| Measure | Design A | Design B | Source |
|---|---|---|---|
| Capacity with p95 ≤ 500 ms and < 1 % errors, 4 workers | 33,781 ± 462 searches/s | 206 ± 2 searches/s | [`scaling.md`](docs/analysis/scaling.md) |
| CPU cores per 1,000 searches/s | 0.47 | 69 | [`scaling.md`](docs/analysis/scaling.md) |
| Freshness of a new book (median) | 44–57 s | 1–4 ms | [`scaling.md`](docs/analysis/scaling.md) |
| 1 or 2 computers down | no failed search | no failed search | [`faults.md`](docs/analysis/faults.md) |
| 3 computers down | 4 failed of the 2.1 million searches while down and recovering (within its limit) | 6 s without service (limit test) | [`faults.md`](docs/analysis/faults.md) |
| Books lost after any fault | none | none | [`faults.md`](docs/analysis/faults.md) |
| Index memory per search instance | ~285 KB per book | none | [`corpus_scale.md`](docs/analysis/corpus_scale.md) |

The recommendation, its trade-offs, limits and what would change it: [`docs/analysis/recommendation.md`](docs/analysis/recommendation.md).

## Repository structure

### Services

All application services are **one binary**, `cmd/worker`, whose roles are configuration
(`-roles`, set per computer in the cluster file): any worker can ingest, index and search
(`DECISIONS.md` #13).

| Service | Entry point | What it does | API |
|---|---|---|---|
| Ingestion | `cmd/worker -roles ingestion` | claims `ingest:<id>` tasks, downloads the book from the mirror, stores it in Garage with a completion marker and its SHA-256, submits `index:<id>` | [`api/ingestion/`](api/ingestion/) |
| Indexing | `cmd/worker -roles indexing` | claims `index:<id>` tasks, writes the book's postings and metadata to MongoDB; in Design A also runs the `publish:<n>` task that exports the index snapshot | [`api/indexing/`](api/indexing/) |
| Search | `cmd/worker -roles search` | answers `/search`, `/books/{id}` and `/search/filters`: from memory in Design A (`-search-index snapshots`), from sharded MongoDB in Design B (`-search-index datamart`) | [`api/search/`](api/search/) |
| Control Module | `cmd/control` | submits ingest tasks to the shared task list and waits for them; checks expected answers, measures freshness, reconciles integrity ([`docs/control.md`](docs/control.md)) | — |
| Gateway | `deploy/gateway/` | nginx + consul-template: the only public entry (`:7003`), routes to ready search instances ([`docs/discovery.md`](docs/discovery.md)) | public Search API |
| Tools | `cmd/corpus`, `cmd/runreport` | the corpus (select, fetch, verify, serve the mirror, expected answers); one experiment block's `timeline.csv`, `summary.md` and `resources.csv` | — |

### Hexagonal architecture

Every use case lives in a core package that declares the interfaces it needs in its `ports.go`; every
technology sits behind an adapter; the composition roots in `cmd/*/main.go` wire them. The full map of
driving and driven ports is in [`docs/architecture.md`](docs/architecture.md#code-structure-hexagonal-layout).

| Layer | Folders |
|---|---|
| **Model** | `internal/models` (book, metadata, digest, filters, index input, errors), `internal/indexer` (tokenizer and metadata parser) |
| **Ports** | `ports.go` of each core: `internal/ingestion`, `indexing`, `search`, `tasks`, `control`, `indexpublisher`, `corpus`, `crawler`, `datalake`, `objectstore` |
| **Domain (cores)** | `internal/ingestion`, `internal/indexing`, `internal/search`, `internal/tasks` (claim, lease, retry), `internal/control`, `internal/indexpublisher` (Design A publication), `internal/oracle` (expected answers from the mirror), `internal/corpus` |
| **Driving adapters** | `internal/api/ingestionapi`, `indexingapi`, `searchapi` (HTTP); the task runners of `internal/tasks`; `internal/health` (readiness endpoints) |
| **Tooling** | `internal/runreport` (parses k6, gateway, control, fault and sampler outputs into a run's summary), used by `cmd/runreport` |
| **Driven adapters** | `internal/mongodb` (datamart, task list, snapshot pointer, Design B sharding), `internal/memindex` (Design A in-memory index and its snapshot file), `internal/objectstore` (Garage, S3), `internal/datalake` (local folder, for tests), `internal/crawler` (book downloads), `internal/discovery` + `internal/consul` (registration), `internal/bookmirror` (the mirror's server), `internal/logctx` (task and request IDs on every log line) |

### Tests

| Kind | Folders | Run with |
|---|---|---|
| Unit and adapter tests (88 files) | `*_test.go` next to the code; MongoDB-backed ones in `internal/mongodb` skip when no server is reachable; helpers in `internal/api/apitest` | `go test ./...` |
| Integration and end-to-end | `scripts/e2e_control.sh` (task list), `scripts/e2e_compose.sh` (whole stack through a worker outage), `scripts/api_validation.sh` (Search API contract) | the scripts, with the stack up |
| Expected answers | `corpus/expected/` (computed from the mirror, `DECISIONS.md` #23) | `control -check-queries` |
| Load | `test/load/` (k6 scripts and samplers); the Stage 3 workload is `corpus/workload.json` | `k6 run test/load/search_benchmark.js` |

### Built distribution

| What | Folders |
|---|---|
| Images | `Dockerfile` (multi-stage: `boogle-engine/worker`, `control` and `corpus`, one per `SERVICE`), `deploy/gateway/Dockerfile` (`boogle-engine/gateway`); third-party images pinned in the compose files |
| Lab bundle | `dist/<ref>/`, built by `scripts/bundle.sh build <tag>` (ignored by Git): `source.tar.gz` of the tag, `images/<name>.tar.gz`, `mirror.tar.gz` (the book mirror), `fetch.sh` and `manifest.txt` with the SHA-256 of every file (`DECISIONS.md` #21) |

### Automation

There is no CI server: every step is a script, run on the bundle laptop or on each lab computer.

| Step | Folders and files | What it does |
|---|---|---|
| Build | `Dockerfile`, `deploy/gateway/`, `scripts/bundle.sh build` | builds every image from the archived source of one tag |
| Integration tests | `scripts/e2e_*.sh`, `scripts/api_validation.sh`, `control -check-queries` | checks the stack end to end and the expected answers before any measurement |
| Delivery | `scripts/bundle.sh serve` and `hosts`, `deploy/bundle/` (its nginx), `scripts/fetch.sh` | serves the bundle on the local network; each computer fetches only the files of its kind |
| Deployment | `scripts/node.sh`, `deploy/compose.*.yml`, `deploy/design-a/`, `deploy/design-b/`, `deploy/cluster/*.hosts`, `scripts/net_check.sh`, `scripts/lab_inventory.sh` | starts each computer's containers from the cluster file, for either design |
| Monitoring | `deploy/sampler/` (CPU, memory, network per computer and container, every 3 s), Consul UI and checks, gateway `/routing` and its membership log, `scripts/watch_gateway.sh`, `scripts/trace_discovery.sh`, `node.sh status` | shows readiness, routing membership and resource use while a run goes on |
| Experiments | `scripts/block.sh`, `scripts/fault.sh`, `scripts/collect.sh`, `cmd/runreport` | runs one block from the load generator, injects the faults, takes the results off the lab and summarises them |
| Analysis | `scripts/compare_designs.py`, `compare_faults.py`, `corpus_scale.py`, `*_figures.py` | writes `docs/analysis/` and `docs/figures/` from `results/` (`DECISIONS.md` #29) |

### Documentation and evidence

| Path | Contents |
|---|---|
| `docs/report/` | the report (LaTeX source and PDF) |
| `docs/design_a.md`, `docs/design_b.md` | each design: placement, replication, update visibility, readiness, dependencies, failure limit |
| `docs/architecture.md`, `docs/coordination.md`, `docs/discovery.md`, `docs/mongodb.md`, `docs/control.md`, `docs/api_inventory.md` | architecture, task list, discovery and gateway, datamart, Control Module, API inventory |
| `docs/analysis/`, `docs/figures/` | generated A vs B tables (with their CSV) and figures |
| `docs/cluster/inventory.md` | the lab computers of every session (in Spanish) |
| `docs/requirements_matrix.md` | each requirement of the statement and its evidence |
| `results/<run_id>/` | raw logs and measurements of every run, never overwritten; files above 25 MB are assets of the GitHub Releases [`lab-2026-12-09` and `lab-2026-12-10`](https://github.com/bigdata-devs/stage_3/releases), each listed with its SHA-256 in the run's `large-files.txt` |
| `corpus/` | the fixed list of 1,220 books with their SHA-256, the queries and expected answers ([`corpus/README.md`](corpus/README.md)) |
| `RUNBOOK.md` | the exact commands of every lab session |
| `CLAUDE.md`, `CONTEXT.md`, `PLAN.md`, `DECISIONS.md` | team rules, context, plan and design decisions (the last three in Spanish) |
| `web/` | a static search page over the public API, an ungraded extra ([`web/README.md`](web/README.md)) |

## Prerequisites and versions

| Where | What | Version |
|---|---|---|
| Lab computers | Fedora Linux, Docker Engine, Docker Compose (usable without `sudo`), `bash`, `curl` | Fedora 44, Docker 29.6.2, Compose 5.3.1 |
| Bundle laptop | Docker (Docker Desktop on Windows with Git Bash, or Docker Engine on Linux), Git, the book mirror in `corpus/mirror` ([`corpus/README.md`](corpus/README.md)) | Docker 29.x |
| Building and testing natively | Go | 1.25 (`go.mod`); the images build with `golang:1.25-alpine` |
| Analysis | Python with `matplotlib` | Python 3.10+, matplotlib 3.7+ |
| Report | `latexmk`, `pdflatex` with TikZ (TeX Live) | any recent |

Images, all in the bundle: `mongo:7`, `dxflrs/garage:v2.5.0`, `hashicorp/consul:2.0.4`,
consul-template 0.43.1 inside `nginx:1.28-alpine` (the gateway), `grafana/k6:2.4.0`, `docker:29-cli`
(the sampler) and the project's own `boogle-engine/worker`, `control`, `corpus` and `gateway`.

## Deploying each design on the lab machines

The lab used five cluster computers and a sixth one as load generator:

| Computer | Design A (`deploy/cluster/lab.hosts`) | Design B (`deploy/cluster/lab-b.hosts`) | `fetch.sh` kind |
|---|---|---|---|
| `pc-1427` | infra (gateway, Consul server, Garage), `data` | infra, `data`, `rs1` | `infra,data` |
| `pc-1424`, `pc-1423` | worker, `data` | worker, `data` | `worker,data` |
| `pc-1415`, `pc-1416` | worker | worker, `rs1` | `worker,data` |
| `pc-1426` | loadgen: k6, book mirror, control, sampler | the same | `loadgen` |

A cluster file has one line per computer (`name lan_ip kind roles options`) and a `DESIGN=a` or
`DESIGN=b` line that selects the design's settings (`deploy/design-a/design.env`,
`deploy/design-b/design.env`). The address every service advertises is the computer's LAN IP
from that file, never a container IP.

**1. Deliver the bundle** (on the laptop, from the session's tag), then on every computer:

```bash
scripts/bundle.sh build lab-2026-12-10 && scripts/bundle.sh serve lab-2026-12-10
cd ~ && curl -fsSO http://<laptop-ip>:8090/fetch.sh && bash fetch.sh http://<laptop-ip>:8090 <kind>
cd ~/boogle && export M=$(hostname -s) LG=pc-1426 F=deploy/cluster/lab.hosts   # lab-b.hosts for Design B
scripts/net_check.sh $F                                                         # every port reachable
```

**2a. Start Design A** (`F=deploy/cluster/lab.hosts`):

```bash
scripts/node.sh data $M $F      # on pc-1427, pc-1424 and pc-1423: the MongoDB replica set members
scripts/node.sh init $M $F      # once, on pc-1427: initiates the replica set
scripts/node.sh up $M $F        # on pc-1427, then the four workers, then pc-1426
scripts/node.sh status $M $F    # Consul members, replica set, routing pool
```

**2b. Start Design B** (`F=deploy/cluster/lab-b.hosts`):

```bash
scripts/node.sh data $M $F      # on all five cluster computers: shard and config server members
scripts/node.sh init $M $F      # once, on pc-1427: config servers, both shards, zones, balancer off
scripts/node.sh up $M $F        # on pc-1427, then the four workers, then pc-1426
scripts/node.sh status $M $F    # on pc-1427: replica sets, shards with their zones, clocks
```

**3. Load and check** (on `pc-1426`, the same for both designs). In Design A, wait until every worker
logs `index snapshot loaded ... books=1020` before the check:

```bash
scripts/node.sh control $LG $F -- -ids "$(awk -F, 'NR > 1 && $1 == "smoke" { print $2 }' corpus/manifest.csv | paste -sd, -)"
scripts/node.sh control $LG $F -- -ids "$(awk -F, 'NR > 1 && $1 == "base" { print $2 }' corpus/manifest.csv | paste -sd, -)"
scripts/node.sh control $LG $F -- -check-queries /usr/share/boogle/expected/smoke+base.json   # 29 of 29
```

Searches then go through the gateway: `curl "http://<pc-1427 IP>:7003/search?q=whale&limit=5"`.
`scripts/node.sh down $M $F` stops a computer (volumes kept). The full procedure of every session,
with the experiment blocks and what to do if something fails, is in [`RUNBOOK.md`](RUNBOOK.md)
("Fifth lab session" and "Reserve lab session"); each design's settings are in
[`deploy/design-a/README.md`](deploy/design-a/README.md) and [`deploy/design-b/README.md`](deploy/design-b/README.md).

## Running on one computer

For development and rehearsal only: several containers on one computer never count as distinct hosts.

```bash
docker compose up -d --build                        # Consul, MongoDB, Garage, ingestion, indexing, search, gateway
docker compose ps                                   # wait until every service shows "(healthy)"
docker compose --profile tools run --rm --build control -ids 1342,84,11   # ingest and index three books
curl "http://localhost:7003/search?q=adventure&limit=5"
docker compose --profile tools down -v              # stop and delete every data volume
```

The cluster layout of each design can also be rehearsed on one computer with
`deploy/cluster/single-host.example.hosts` (Design A) and `single-host-b.example.hosts` (Design B), as
described in [`RUNBOOK.md`](RUNBOOK.md#rehearsing-on-one-computer).

## Configuration of the chosen tools

| Tool | Role | Configuration (files) | Settings that matter |
|---|---|---|---|
| **Consul** | service discovery and readiness checks | one server on the infra computer and one client agent per computer (`deploy/compose.*.yml`); registration in `internal/consul` | each role registers as `boogle-<role>-<node>` with the LAN IP; check `GET /health/ready/<role>` every 2 s, timeout 1 s, 800 ms budget inside the worker; a new instance starts `critical`; critical for 1 min → deregistered; re-registration within 10 s |
| **nginx + consul-template** | gateway, routing by readiness | `deploy/gateway/` (`nginx.conf`, `search_upstream.ctmpl`, `consul-template.hcl`, `log-membership.sh`) | upstream rendered from the passing `boogle-search` instances, logged as `[GATEWAY] routing membership`; retry on another instance on connection error or 1 s connect timeout (two tries); `503 no_ready_instance` with `Retry-After: 2`; `/routing` and `/healthz` on the loopback port 8081 |
| **MongoDB** (both designs) | task list and datamart | `deploy/compose.data.yml` (replica set `boogle` on the `data` computers, `pc-1427` preferred primary) | writes `w: majority`, reads `readConcern: majority`; task lease 30 s renewed every 10 s, 5 attempts with a doubling backoff from 2 s |
| **MongoDB sharding** (Design B) | the partitioned index | `deploy/design-b/` (`compose.data.yml`, `compose.rs1.yml`, `design.env`) | shards `boogle` and `boogle-rs1`, config servers `boogle-config`, one `mongos` per computer; `postings_v<n>` on `{term: 1}` by range, split at `lentement` with zones, balancer off; `readPreference=primaryPreferred`; WiredTiger cache 2 GB per shard member, 0.5 GB per config server |
| **Garage** | shared book store (S3), and Design A's snapshots | `deploy/garage/garage.toml` (one node, `replication_factor = 1`, on the infra computer) | bucket `boogle-datalake`: `books/<id>/…` plus a `complete/<id>` marker with the SHA-256; Design A snapshots in `index/snapshots/<n>.snapshot` |
| **Design A publication** | snapshots | `deploy/design-a/design.env` | `SEARCH_INDEX=snapshots`, `PUBLISH_QUIET=10s` (X), `PUBLISH_MAX_WAIT=2m` (T_max), readiness lag T = 2 min |
| **k6** | load generator | `test/load/search_benchmark.js`, `corpus/workload.json`, `scripts/block.sh` | closed model at 1, 25, 100 and 200 clients, 10 s ramp, 30 s window, 20 s warm-up, 3 repetitions, seed 2026 |
| **Sampler** | resource use | `deploy/sampler/sample.sh` | CPU, memory, network and disk per computer and per container, every 3 s |

### Environment variables (docker compose)

Copy `.env.example` to `.env` to change any of these; the defaults are shown here.

| Variable | Default | Meaning |
|---|---|---|
| `INGESTION_PORT` | `7001` | Host port of the Ingestion API |
| `INDEXING_PORT` | `7002` | Host port of the Indexing API |
| `SEARCH_PORT` | `7003` | Host port of the gateway (the Search API front door) |
| `GATEWAY_ADMIN_PORT` | `8081` | Loopback port of the gateway's `/healthz` and `/routing` |
| `CONSUL_PORT` | `8500` | Loopback port of the Consul HTTP API and UI |
| `MONGO_PORT` | `27017` | Host port of MongoDB |
| `GARAGE_PORT` | `3900` | Host port of the S3 API of the shared book store (Garage) |
| `OBJECT_STORE_ACCESS_KEY`, `OBJECT_STORE_SECRET_KEY`, `GARAGE_RPC_SECRET` | development values | S3 key of the book store and Garage's internal secret; set your own outside a development machine |
| `SEARCH_REPLICAS` | `1` | Number of Search Service replicas behind the gateway (one computer only) |
| `CORS_ALLOWED_ORIGIN` | `*` | Browser origins allowed to call the Search API |
| `MONGO_DATABASE` | `boogle` | Datamart database name (benchmark runs use `boogle_bench`) |
| `SAMPLE_INTERVAL` | `3` | Seconds between two resource samples of the `sampler` service |

### Service flags

Every process reads its listen address and paths from flags; run any binary with `-h` for the
full list. A worker accepts every flag whatever its roles; a flag of a role it does not run has
no effect.

| Applies to | Main flags |
|---|---|
| Worker, every role | `-roles` (default `ingestion,indexing,search`), `-node` (identity written on every log line and owner of the tasks it claims, default the host name), `-addr` (default `:7000`), `-consul` and `-advertise` (registration in discovery, [`docs/discovery.md`](docs/discovery.md#registration)), `-object-store` (S3 URL of the shared book store; credentials from `OBJECT_STORE_ACCESS_KEY` and `OBJECT_STORE_SECRET_KEY`), `-datalake` and `-batch-size` (local folder used without `-object-store`), `-pprof` |
| Ingestion role | `-workers` (concurrent downloads and ingest-task claim loops, default 8), `-ingest-timeout`, `-base-url`, `-attempts`, `-backoff` (retries inside one download) |
| Search role | `-search-index` (`datamart`, the default, or `snapshots`: follow the snapshots published in `-object-store`, hold the latest in memory, answer `/search`, `/books/{id}` and `/search/filters` from it with an `X-Index-Version` header, and stay ready per `DECISIONS.md` #25; `SEARCH_INDEX` in the compose files and the cluster file), `-snapshot-max-lag` (T, default 2m), `-index-snapshot` (serve one snapshot file instead, for tests) |
| Worker, one-shot | `-export-snapshot <file>` (write the published index version of the datamart to a snapshot file and exit without serving; Design A, `DECISIONS.md` #25) |
| Indexing role | `-rebuild-timeout` (default 10m), `-max-concurrent-updates` (concurrent HTTP updates and index-task claim loops, default 8); with `-object-store`, it also runs the publish tasks of Design A, one at a time; `-publish-quiet` (X, default 0: off) and `-publish-max-wait` (T_max, default 2m) turn on the automatic publication rule (`DECISIONS.md` #25; `PUBLISH_QUIET` and `PUBLISH_MAX_WAIT` in the compose files and the cluster file) |
| Ingestion and indexing roles | `-task-attempts` (claims of one task before it is marked failed, default 5), `-task-backoff` (wait before a failed task is offered again, doubled each time, default 2s) |
| Control | `-ids`/`-from`/`-to`/`-discover`, `-retry-failed`, `-verify`, `-check-queries`, `-publish` (publish the next index snapshot and wait for it; Design A, `DECISIONS.md` #25), `-batch` (submit an update batch of `-workload` and measure its index freshness through `-consul`, `DECISIONS.md` #28), `-reconcile` (check that acknowledged books are stored intact, published and visible; `-object-store`, `-search-url`, `-consul`), `-wait-timeout` (default 30m), `-ingestion-url` (for `-discover`), `-search-url` (for `-verify`); the task list from `MONGO_URI` and `MONGO_DATABASE` ([`docs/control.md`](docs/control.md)) |

### Replicas and threads

- **Computers and instances:** in the lab every worker computer runs one worker process with the
  three roles, so each configuration adds one instance of each service on one more computer.
  `SEARCH_REPLICAS` and `docker compose --scale` only add processes on one computer.
- **Threads:** each HTTP request is handled by one goroutine; an ingestion worker runs `-workers`
  task claim loops and an indexing worker `-max-concurrent-updates`, so the cluster's concurrency
  is the sum over its workers. `GOMAXPROCS` (default: the number of CPU cores) sets the runtime
  thread pool. Each worker logs these numbers when it starts (`[WORKER] concurrency`), and the
  summary of every experiment run lists them per machine ("Threads per worker", `cmd/runreport`).
- **CPU:** no container has CPU or memory limits, in either design; each process uses the whole
  machine. The per-container resource sampler measures how the CPU is shared (`DECISIONS.md` #28).

## Reproducing the experiments

The workload, configurations, measurements and fault scenarios are fixed in `DECISIONS.md` #28 and
summarised in the report. Each experiment block is one command on the load generator, after the
design is deployed and loaded (above):

```bash
scripts/block.sh scaling lab-2026-12-10-a-c4 $LG scaling-1 $F             # 20 s warm-up, 3 x k6 at 1/25/100/200 clients, then a 35-book batch at 25
scripts/block.sh fault lab-2026-12-10-a-f1 $LG fault-1 pc-1424 $F         # 8 min at 25 clients; prints the fault.sh kill/restore commands
```

Between scaling configurations, `scripts/node.sh pause $M $F` on a worker stops only its worker
(its MongoDB members stay) and `resume` brings it back. After each block, every computer sends its
results with `scripts/collect.sh send <run_id> $M $F`, and the laptop accepts them into
`results/<run_id>/` and summarises them:

```bash
scripts/collect.sh accept <run_id>
go run ./cmd/runreport results/<run_id>        # timeline.csv, summary.md, resources.csv
python3 scripts/compare_designs.py             # docs/analysis/scaling.md (and .csv)
python3 scripts/compare_faults.py              # docs/analysis/faults.md
python3 scripts/corpus_scale.py                # docs/analysis/corpus_scale.md
python3 scripts/scaling_figures.py && python3 scripts/fault_figures.py && python3 scripts/corpus_figures.py   # docs/figures/
cd docs/report && latexmk -pdf report.tex      # the report
```

`compare_designs.py` and `compare_faults.py` need only what is in Git. `corpus_scale.py` and
`corpus_figures.py` also read the worker logs of the Design A runs of 2026-12-10, which are assets of
the [Release `lab-2026-12-10`](https://github.com/bigdata-devs/stage_3/releases): restore them first, as each run's `README.md` explains
("Large files"), or the snapshot row of `corpus_scale.md` stops at the 1,020 books of `a-load`
instead of the 1,220 that the report uses.

The run IDs behind every table and figure of the report are mapped in its appendix A.

## Tests and validation

```bash
gofmt -l .        # must print nothing
go vet ./...
go test ./...     # MongoDB-backed tests skip fast when no server is reachable
```

Runnable checks against the live services:

```bash
scripts/api_validation.sh            # Search API contract checks (keyword, filters, pagination, errors)
scripts/e2e_control.sh               # shared task list: chaining, replay, permanent failure, retry-failed, discovery (needs MongoDB)
scripts/e2e_compose.sh               # full compose stack: work waits through a worker outage, volume persistence
```

Test queries through the gateway:

```bash
curl "http://localhost:7003/search?q=adventure&limit=5"
curl "http://localhost:7003/search?q=adventure&language=en"            # filters combine with AND
curl "http://localhost:7003/books/74"                                   # book metadata
curl "http://localhost:7003/search/filters"                             # available filter values
```

## API specifications

The OpenAPI specifications are generated from the Go annotations with `swaggo/swag` and live in
[`api/`](api/):

| Specification | Endpoints |
|---|---|
| `api/ingestion/ingestion_swagger.yaml` / `.json` | `POST /ingest/{id}`, `GET /ingest/status/{id}`, `GET /ingest/list` |
| `api/indexing/indexing_swagger.yaml` / `.json` | `POST /index/update/{id}`, `POST /index/rebuild`, `GET /index/status` |
| `api/search/search_swagger.yaml` / `.json` | `GET /search`, `GET /books/{id}`, `GET /search/filters` |

Each specification documents the provider, the intended consumers, parameters, response schemas,
status codes, idempotency and completion semantics; front-end-facing, internal and operational
routes are marked with `x-` extension fields. The gateway publishes only the Search API (and its
Swagger UI at `/swagger/search/index.html`); the Ingestion and Indexing APIs and the health
endpoints stay on each worker's own port. The consolidated endpoint inventory with audiences,
examples, CORS policy and caller rules is [`docs/api_inventory.md`](docs/api_inventory.md).

## Team

**Group `bigdata-devs`**

| Member | GitHub |
|---|---|
| Tomás Santana Suárez | [@TemiArtemi](https://github.com/TemiArtemi) |
| Carlos Montesdeoca Vega | [@CarlosMontesdeoca21](https://github.com/CarlosMontesdeoca21) |
| Aythami Lorenzo Padilla | [@aythamilorenzo](https://github.com/aythamilorenzo) |
| Javier Ruano Hernández | [@javierruanohdez](https://github.com/javierruanohdez) |
| Alejandro Delgado Valera | [@aledelgadoo](https://github.com/aledelgadoo) |
