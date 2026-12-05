# Boogle Engine — Stage 3

Boogle Engine is the search engine of the *Big Data* course. Stage 3 turns the Stage 2
service-oriented architecture into a distributed search cluster: at least two instances of each
service on distinct physical hosts, interchangeable workers, automatic service discovery with
readiness-based routing, two architecturally different distributed designs compared with paired
benchmarks, and fault-injection experiments. The assignment statement is in
[`docs/assignment/`](docs/assignment/stage_3_instructions.md).

> **Status: work in progress.** The code in this repository is currently the Stage 2 baseline,
> imported as the starting point: three microservices with REST APIs — **Ingestion** (downloads
> books from Project Gutenberg into the datalake), **Indexing** (extracts metadata and builds the
> inverted index in the MongoDB datamart) and **Search** (the front-end-facing query API) —
> coordinated by a **Control Module**, all on a single host. The sections below describe that
> baseline and will be rewritten as the distributed designs land. Progress is tracked in
> [`PLAN.md`](PLAN.md), design decisions in [`DECISIONS.md`](DECISIONS.md), and the rules for
> contributors and AI agents in [`CLAUDE.md`](CLAUDE.md).

The implementation uses Go, the stack selected by the Stage 1 benchmarks and kept since Stage 2.

## Repository layout

The code follows a hexagonal (ports and adapters) layout: every use case lives in a core
package that declares the interfaces it needs, and every technology sits behind an adapter —
the full map with driving and driven ports is in
[`docs/architecture.md`](docs/architecture.md#code-structure-hexagonal-layout).

| Path | Contents |
|---|---|
| `cmd/worker`, `cmd/control` | Composition roots: the worker, which takes any of the ingestion, indexing and search roles by configuration, and the Control Module |
| `internal/` | Hexagonal layout: cores `search`, `ingestion`, `indexing`, `tasks`, `control`, `oracle` (use cases and ports) and adapters `mongodb`, `memindex` (Design A: the index held in memory), `objectstore`, `datalake`, `crawler`, `api/*` |
| `cmd/runreport` | Timeline, summary and resource use of one collected experiment block (`timeline.csv`, `summary.md`, `resources.csv`) |
| `cmd/corpus`, `corpus/` | Corpus tool, the fixed list of books with their checksums, and the fixed queries with their expected results ([`corpus/README.md`](corpus/README.md)) |
| `api/` | OpenAPI specifications (Swagger 2.0, YAML and JSON) generated from the code annotations |
| `docs/` | Assignment statement, runbooks, architecture diagrams and API inventory |
| `deploy/` | Multi-machine compose files (`compose.infra.yml`, `compose.worker.yml`, `compose.loadgen.yml` for the load generator with the book mirror, and `compose.data.yml` for the MongoDB replica set members on the machines marked `data`), the settings of each design (`design-a/`, selected with `DESIGN=a` in the cluster file), cluster files (`cluster/`), gateway image, Garage configuration and the resource sampler (`sampler/`) |
| `scripts/` | Multi-machine deployment (`node.sh`, `net_check.sh`), lab bundle (`bundle.sh`, `fetch.sh`, `lab_inventory.sh`), results off the lab (`collect.sh`), node failures of the experiment (`fault.sh`), one block of the experiment (`block.sh`), node-by-task matrix from collected logs (`node_task_matrix.sh`), end-to-end and API validation scripts, discovery trace, corpus load measurement |
| `test/load/` | k6 load benchmarks, corpus seeder, resource samplers |

## Prerequisites

| Tool | Version | Needed for | Verify |
|---|---|---|---|
| Go | 1.22+ | Building and testing every service | `go version` |
| Docker + Compose v2 | any recent | Running the whole stack, including MongoDB 7 | `docker compose version` |
| Git | any recent | Cloning the repository | `git --version` |
| k6 | v2.x | Load benchmarks (optional) | `k6 version` |

## Build

A single multi-stage Dockerfile builds both images: `boogle-engine/worker` (the ingestion,
indexing and search services are this one image started with different roles) and
`boogle-engine/control`.

```bash
docker compose up -d --build     # builds the worker and control images
```

Native binaries, to run the services outside Docker:

```bash
go build -o bin/worker  ./cmd/worker
go build -o bin/control ./cmd/control
```

`bin/worker -roles ingestion -addr :7001` runs the Ingestion Service; `-roles indexing` and
`-roles search` run the other two, and `-roles ingestion,indexing,search` (the default) runs
all three in one process.

## Running everything on one machine

```bash
docker compose up -d --build                        # Consul, MongoDB, Garage, ingestion, indexing, search, gateway
docker compose ps                                   # wait until every service shows "(healthy)"

# Submit every book of the datalake to the shared task list (Control Module, "tools" profile);
# the ingestion and indexing workers pull the work and the Control Module waits for it
docker compose --profile tools run --rm --build control -discover

# Or an explicit selection of books
docker compose --profile tools run --rm --build control -ids 1342,84,11

docker compose down                                 # stop the stack (data volumes survive)
docker compose --profile tools down -v              # stop and delete every data volume
```

The gateway (compose service `nginx`: nginx plus consul-template) is the only public entry and
publishes the Search API on `SEARCH_PORT` (7003 by default), routing only to the search instances
whose readiness check passes in Consul, whatever their number ([`docs/discovery.md`](docs/discovery.md)).
The Ingestion and Indexing APIs publish on 7001 and 7002 for operators. Each role also serves its
Swagger UI at `/swagger/<role>/index.html`; the gateway publishes only the search one
(`http://localhost:7003/swagger/search/index.html`). The Consul UI is at `http://localhost:8500`.

## Running on several machines

One machine runs the support infrastructure (MongoDB, Garage, the Consul server, the gateway); every
other machine runs a Consul client agent and one worker with the roles its line of the cluster file
names. Every machine runs the same command with its own name:

```bash
scripts/net_check.sh deploy/cluster/lab.hosts              # every machine reachable on the cluster ports
scripts/node.sh up infra deploy/cluster/lab.hosts          # on the infrastructure machine, first
scripts/node.sh up lab-2 deploy/cluster/lab.hosts          # on each worker machine, with its name
scripts/node.sh status infra deploy/cluster/lab.hosts      # Consul members and the search routing pool
```

The cluster file format, the ports to open in the Windows firewall and the full procedure are in
[`RUNBOOK.md`](RUNBOOK.md).

## Configuration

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
| `SEARCH_REPLICAS` | `1` | Number of Search Service replicas behind the gateway |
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
| Control | `-ids`/`-from`/`-to`/`-discover`, `-retry-failed`, `-verify`, `-publish` (publish the next index snapshot and wait for it; Design A, `DECISIONS.md` #25), `-batch` (submit an update batch of `-workload` and measure its index freshness through `-consul`, `DECISIONS.md` #28), `-reconcile` (check that acknowledged books are stored intact, published and visible; `-object-store`, `-search-url`, `-consul`), `-wait-timeout` (default 30m), `-ingestion-url` (for `-discover`), `-search-url` (for `-verify`); the task list from `MONGO_URI` and `MONGO_DATABASE` ([`docs/control.md`](docs/control.md)) |

### Replicas and threads

- **Replicas:** `SEARCH_REPLICAS=2` (or `docker compose up -d --scale search=2`) runs several
  Search replicas behind the gateway on the same host.
- **Threads:** each HTTP request is handled by one goroutine; an ingestion worker runs `-workers`
  task claim loops and an indexing worker `-max-concurrent-updates`, so the cluster's concurrency
  is the sum over its workers. `GOMAXPROCS` (default: the number of CPU cores) sets the runtime
  thread pool. Each worker logs these numbers when it starts (`[WORKER] concurrency`), and the
  summary of every experiment run lists them per machine ("Threads per worker", `cmd/runreport`).
- **CPU:** no container has CPU or memory limits, in either design; each process uses the whole
  machine. The per-container resource sampler measures how the CPU is shared (`DECISIONS.md` #28).

### Data paths

Containers carry code only; every dataset lives in a named volume: `garage-data` (the shared book
store, see below) and `mongo-data` (MongoDB: the index and the shared task list). Every path and
address is set by flags and environment variables, never hard-coded for the host.

The datalake is the S3 bucket `boogle-datalake` served by Garage (`DECISIONS.md` #14). The
ingestion role writes each book there as `books/<id>/body.txt`, `books/<id>/header.txt` and, last,
the completion marker `complete/<id>` with the SHA-256 of both parts; the indexing role reads it
from there, on any machine. A worker started without `-object-store` falls back to a local folder
(`-datalake`), which is what the tests and `scripts/e2e_control.sh` use.

## Test queries

With the stack running, the Search API answers from the datamart:

```bash
curl "http://localhost:7003/search?q=adventure&limit=5"
curl "http://localhost:7003/search?q=adventure&language=en"            # filters combine with AND
curl "http://localhost:7003/books/74"                                   # book metadata
curl "http://localhost:7003/search/filters"                             # available filter values
```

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

## Benchmarks

These are the Stage 2 single-host tools. Ad-hoc output goes to `test/load/results/` (ignored by
Git); official Stage 3 runs are stored in `results/<run_id>/`, one folder per run. Neither k6
nor the samplers create the output folder, so create it first:

```bash
mkdir -p test/load/results
```

**Microbenchmarks** (component level, `testing.B` aggregated with `benchstat`):

```bash
# Text pipeline over the real books in the datalake
BOOGLE_BENCH_DATALAKE=/path/to/datalake go test -run '^$' -bench . -benchmem \
  -benchtime 1s -count 10 -cpu 1,2,4,8 ./internal/indexer/ | tee test/load/results/bench_indexer.txt

# Datamart primitives against a live MongoDB
go test -run '^$' -bench . -benchmem -benchtime 1s -count 10 ./internal/mongodb/ \
  | tee test/load/results/bench_mongodb.txt

go run golang.org/x/perf/cmd/benchstat@latest test/load/results/bench_indexer.txt
go run golang.org/x/perf/cmd/benchstat@latest test/load/results/bench_mongodb.txt
```

**Load benchmarks** (system level, the stack must be up):

```bash
test/load/seed_corpus.sh 300                        # seed a datamart of at least 300 books
k6 run test/load/indexing_benchmark.js              # POST /index/update at 1/5/10 clients
k6 run test/load/search_benchmark.js                # GET /search at 1/10/50/100 clients

docker compose up -d --scale search=2               # replica experiment: same profile, 2 replicas
k6 run test/load/search_benchmark.js
```

**Resource sampling** (start in a second terminal before each k6 run):

```bash
test/load/sample_containers.sh test/load/results/search_resources.csv 360   # CPU/memory per container
test/load/sample_host.sh test/load/results/host_search.csv 360              # whole-host CPU/memory
```

On the cluster, every machine runs the `sampler` service instead (`deploy/sampler/sample.sh`,
`DECISIONS.md` #28). Every 3 s it writes the CPU, memory, network and disk of the computer and of
each of its containers to `dist/samples/`, and `scripts/collect.sh send` takes the closed minutes
into the run folder as `samples.csv`. On one machine it starts on demand:

```bash
docker compose --profile sampling up -d sampler      # writes dist/samples/samples-laptop-<minute>.csv
```

**Experiment blocks** (`DECISIONS.md` #28). `scripts/block.sh` runs one block from the machine
that drives the load and writes it to `results/<run_id>/` (`block.txt` holds the time of every
step):

```bash
scripts/block.sh scaling <run_id> <machine> scaling-1        # warm-up, 3 x k6 at 1/25/100/200 clients, the batch at 25
scripts/block.sh fault <run_id> <machine> fault-1 pc-1424    # prints the fault.sh command for pc-1424, then 8 min at 25 clients
```

A fault block prints, for each failed machine, the `scripts/fault.sh kill ... --at` and
`restore ... --at` command its person runs, and calls `control -reconcile` with the machines down
and after the window. k6 runs natively or, when it is not installed, in the `grafana/k6:2.4.0`
image. On one computer, `CONTROL_CMD="docker compose --profile tools run --rm -T control"`,
`GATEWAY_URL=http://host.docker.internal:7003` and `SEND=no` run it against this compose stack.

Once `scripts/collect.sh accept` has filled `results/<run_id>/`, `cmd/runreport` writes its
second-by-second `timeline.csv` and its `summary.md`: per window (before, down, recovering,
after), the answered searches per second, errors, timeouts and latency, plus the searches the
gateway retried on another instance and the stale answers it passed on (Design A); the seconds with
no service; how long the probe's ready instances and the gateway's routing pool took to drop the
failed machines and take them back; the reconciliations; and the batch's freshness. An optional
`results/<run_id>/clocks.txt`, one `<machine> <offset_ms>` line per machine, aligns the clocks of
the failed machines and the gateway with the machine that ran the block:

```bash
go run ./cmd/runreport results/<run_id>
```

For a scaling block, `summary.md` also holds, per client level, the mean of the repetitions with
the half-width of its 95 % confidence interval (Student's t) for searches/s, mean and p95 time;
the largest maximum; the error rate; the Little's law check (searches/s × mean time / clients,
near 1); and whether the level keeps p95 within the objective (500 ms) with fewer than 1 % errors.
The fastest level that does is the **capacity with guarantee**, and its **cost per capacity** is
the CPU cores and memory the cluster used per 1,000 searches/s. The latency per Design B shard
follows. When the machines sent their `samples.csv`, the summary adds the CPU, memory and network
of the whole cluster and of each computer per level (or per window of a fault block), with the
load generator apart when `block.txt` says `machine_kind loadgen`, and `resources.csv` lists every
computer and container in every hold window of every repetition.

## API specifications

The OpenAPI specifications are generated from the Go annotations with `swaggo/swag` and live in
[`api/`](api/):

| Specification | Endpoints |
|---|---|
| `api/ingestion/swagger.yaml` / `.json` | `POST /ingest/{id}`, `GET /ingest/status/{id}`, `GET /ingest/list` |
| `api/indexing/swagger.yaml` / `.json` | `POST /index/update/{id}`, `POST /index/rebuild`, `GET /index/status` |
| `api/search/swagger.yaml` / `.json` | `GET /search`, `GET /books/{id}`, `GET /search/filters` |

Each specification documents the provider, the intended consumers, parameters, response schemas,
status codes, idempotency and completion semantics; front-end-facing, internal and operational
routes are marked with `x-` extension fields. Changing an endpoint requires updating its
annotation and regenerating the specification in the same commit. The consolidated endpoint
inventory with audiences, examples, CORS policy and caller rules is
[`docs/api_inventory.md`](docs/api_inventory.md).

Further documentation: [`RUNBOOK.md`](RUNBOOK.md) (multi-machine deployment),
[`docs/coordination.md`](docs/coordination.md) (coordination model and
failure behavior), [`docs/discovery.md`](docs/discovery.md) (discovery, readiness and the gateway),
[`docs/control.md`](docs/control.md) (Control Module runbook),
[`docs/mongodb.md`](docs/mongodb.md) (datamart design) and
[`docs/architecture.md`](docs/architecture.md) (diagrams).

## Team

**Group `bigdata-devs`**

| Member | GitHub |
|---|---|
| Tomás Santana Suárez | [@TemiArtemi](https://github.com/TemiArtemi) |
| Carlos Montesdeoca Vega | [@CarlosMontesdeoca21](https://github.com/CarlosMontesdeoca21) |
| Aythami Lorenzo Padilla | [@aythamilorenzo](https://github.com/aythamilorenzo) |
| Javier Ruano Hernández | [@javierruanohdez](https://github.com/javierruanohdez) |
| Alejandro Delgado Valera | [@aledelgadoo](https://github.com/aledelgadoo) |
