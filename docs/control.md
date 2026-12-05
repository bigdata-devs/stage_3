# Control Module Runbook

The Control Module puts books on the shared task list and watches them. It does not
download or index anything and calls no worker to do so: it writes one ingest task
per book into the `tasks` collection of the datamart, and the workers with the
ingestion and indexing roles pull the work from there (`DECISIONS.md` #16). The
module then waits until every book is indexed or failed and prints one summary line.

If the Control Module stops, nothing is lost: the tasks stay on the list, the workers
keep doing them, and another `control` run with the same books picks up the watching.

Its rules live in the control core (`internal/control`); MongoDB and HTTP are
adapters behind ports the core declares (see [Code layout](#code-layout)).

## Build and run

```bash
go build -o bin/control ./cmd/control
./bin/control -ids 1342,84,11
./bin/control -from 1 -to 500 -wait-timeout 2h
./bin/control -discover
./bin/control -retry-failed
./bin/control -verify -search-url http://localhost:7003
```

The task list is the MongoDB database named by `MONGO_URI` and `MONGO_DATABASE`
(defaults `mongodb://localhost:27017` and `boogle`), the same one the workers use.

## Configuration

| Flag | Environment variable | Default | Meaning |
|---|---|---|---|
| — | `MONGO_URI`, `MONGO_DATABASE` | `mongodb://localhost:27017`, `boogle` | Datamart that holds the task list |
| `-ids` | — | — | Comma-separated book IDs |
| `-from`, `-to` | — | — | Inclusive range of book IDs |
| `-discover` | — | `false` | Add every complete book of the datalake reported by `GET /ingest/list` |
| `-retry-failed` | — | `false` | Offer every failed task again (back to `pending`, attempts reset) and wait for those books too |
| `-verify` | — | `false` | Check that every book whose index task is done is published by search |
| `-check-queries` | — | — | Expected-results file to compare with the search answers ([Query-check mode](#query-check-mode)) |
| `-publish` | — | `false` | Publish the next index snapshot of Design A and wait for it ([Publish mode](#publish-mode)) |
| `-batch` | — | — | Submit this update batch of the workload and measure its freshness ([Batch mode](#batch-mode)) |
| `-hold` | — | `0` | With `-batch`, keep watching the ready search instances until this long after the submission ([Batch mode](#batch-mode)) |
| `-workload` | `WORKLOAD_FILE` | `/usr/share/boogle/workload.json` | Benchmark workload file (`corpus workload`), only used by `-batch` |
| `-consul` | `CONSUL_URL` | — | A Consul agent, only used by `-batch` and `-reconcile` |
| `-reconcile` | — | `false` | Check that the work the task list acknowledges survived ([Reconcile mode](#reconcile-mode)) |
| `-object-store` | `OBJECT_STORE_URL` | — | S3 API of the book store, only used by `-reconcile` (keys in `OBJECT_STORE_ACCESS_KEY`, `OBJECT_STORE_SECRET_KEY`) |
| `-wait-timeout` | — | `30m` | How long to wait for every book to settle; the tasks go on after it |
| `-ingestion-url` | `INGESTION_URL` | `http://localhost:7001` | An ingestion worker, only used by `-discover` |
| `-search-url` | `SEARCH_URL` | `http://localhost:7003` | The search API, only used by `-verify`, `-check-queries` and `-reconcile` |
| `-timeout` | — | `30s` | Time limit of one HTTP call to a worker |

A run needs `-ids` and/or `-from`/`-to`, `-discover` or `-retry-failed` (except in
`-verify`, `-check-queries` and `-reconcile` modes, which submit nothing, and in `-publish` and
`-batch` modes, which choose their own work). Flags override environment variables, so no
`localhost` address is hard-coded.

How many books are worked on at once is not a Control Module setting: it is the sum
of the workers' `-workers` (ingestion role) and `-max-concurrent-updates` (indexing
role), the number of claim loops each worker runs.

## Run the whole stack with Docker Compose

`docker-compose.yml` deploys MongoDB, Garage, the three worker roles, nginx and
(on demand) the Control Module on any machine with Docker:

```bash
docker compose up -d --build                                     # mongo + garage + ingestion + indexing + search + nginx
docker compose ps                                                # health of every container
docker compose --profile tools run --rm --build control -discover        # submit the whole datalake
docker compose --profile tools run --rm --build control -ids 1342,84     # or an explicit selection
docker compose logs -f ingestion indexing search nginx           # follow the worker logs
docker compose down                                              # stop; the named volumes are kept
```

The containers reach each other by service name (`mongodb://mongo:27017`,
`http://ingestion:7001`, `http://nginx:7003`) through the environment variables of
the compose file. Host ports come from `.env` (copy `.env.example`); the Swagger UIs
and the internal status routes stay reachable on `localhost:7001..7003`, where `7003`
is published by nginx in front of the search replicas (next section).

Containers carry code only: the datalake lives in the Garage volume `garage-data`,
and the datamart, task list included, in `mongo-data`. Recreating or killing a
container therefore never loses work: a task that was being worked on when its
worker died is claimed again by any worker once its 30-second lease runs out.

### Search replicas behind the gateway (audit RF 8)

The search role is stateless, so it runs as N replicas without a host port and
the gateway (compose service `nginx`, `deploy/gateway`) balances `localhost:7003`
across them with `least_conn`. Each replica registers in Consul and the gateway
routes only to the ones whose readiness check passes, so scaling needs no proxy
restart; a replica that stops leaves the pool within a few seconds (requests sent
to it meanwhile are retried on another replica) and rejoins once its check passes
again (`docs/discovery.md`). Every response names its replica in the `X-Upstream`
(address) and `X-Served-By` (node) headers, and every gateway log line carries
`upstream=` and `served_by=`. In Design A (`-search-index snapshots`), `X-Index-Version` and
`index_version=` name the snapshot that answered; `-check-queries` logs it on every line.

```bash
docker compose up -d --build --scale search=2                    # or SEARCH_REPLICAS=2 in .env
docker compose -f docker-compose.yml -f docker-compose.replicas.yml up -d --build   # same, as an override file
docker compose ps search nginx                                    # search-1, search-2, nginx-1
docker compose logs nginx --no-log-prefix | grep -o 'upstream=[^ ]*' | sort | uniq -c   # load split
```

The replica experiment runs the same k6 profile twice against the same seeded
datamart, once with `--scale search=1` and once with `--scale search=2`, while
`test/load/sample_containers.sh` samples every search replica, nginx and MongoDB.

### Resource limits (for benchmarking)

`docker-compose.yml` carries commented resource limits for MongoDB, ingestion and
indexing; uncomment the `deploy.resources.limits` block of the service you want to
constrain. The search service already has a `deploy` key (its replica count), so
add `resources` under that key instead of a second `deploy`:

```yaml
services:
  ingestion:
    # ... other config ...
    deploy:
      resources:
        limits:
          cpus: '1.0'
          memory: 512M

  indexing:
    # ... other config ...
    deploy:
      resources:
        limits:
          cpus: '2.0'
          memory: 1G

  search:
    # ... other config ...
    deploy:
      replicas: ${SEARCH_REPLICAS:-1}
      resources:
        limits:
          cpus: '1.0'
          memory: 512M

  mongo:
    # ... other config ...
    deploy:
      resources:
        limits:
          cpus: '2.0'
          memory: 2G
```

## Run flow

1. Read the steps of every candidate from the task list. A book whose index task is
   already done is counted as **skipped** and not submitted.
2. Submit an ingest task for every other book. Submitting a task that already exists
   changes nothing, so a replayed run never duplicates work.
3. Every second, read the steps of the books it submitted, log `[CONTROL] progress`
   whenever the indexed or failed count changes, and stop when every book is
   **indexed** (both tasks done) or **failed** (one task failed).
4. Log the summary. If `-wait-timeout` or Ctrl+C ends the wait first, the books not
   yet settled are counted as **pending** and the run exits with an error; their
   tasks keep going.

What the workers do with a task is described in
[architecture.md](architecture.md#coordination-the-shared-task-list): claim it with a
30-second lease, renew it while working, chain the index task after a done ingest
task, and settle it.

## Failure semantics

* **Transient failures** (network error, timeout, HTTP `408`/`429`/`5xx` from the
  mirror, an unreachable store) put the task back to `pending` with a growing wait:
  `-task-backoff` (2 s by default) doubled on every attempt. After `-task-attempts`
  claims (5 by default) the task is marked `failed`. Both are worker flags.
* **Permanent failures** (the mirror has no such book, a stored book that does not
  match its completion marker) mark the task `failed` at once, with the reason in
  `last_error`. Run with `-retry-failed` to offer every failed task again.
* **A worker that dies or loses the network** stops renewing its lease; after at most
  30 seconds any worker claims the task again, with a higher fencing token, and the
  old worker can no longer record a result for it.
* **A worker that is stopped** (SIGTERM, Ctrl+C) hands its running tasks back at once,
  without waiting.
* **The Control Module itself stopping** loses nothing: rerun it with the same books
  to keep watching.

## Retry-failed mode

`-retry-failed` puts every failed task back to `pending` with its attempts reset,
logs `[CONTROL] failed tasks offered again books=N`, and adds those books to the
candidates, so the run waits for them like for any other book.

```bash
./bin/control -retry-failed
./bin/control -ids 1342,84,11 -retry-failed
```

## Verify mode

The `-verify` flag submits nothing. `control.Verifier` lists the books whose index
task is done (`IndexedBookLister`, implemented by `mongodb.TaskQueue`) and asks the
`SearchService` port, implemented by `httpclient.SearchClient`, whether each one is
published, which the client answers with `GET /books/{id}`: `200` means published
and `404` means search does not return that book. Each missing book is logged
(`[CONTROL] verify: book missing from datamart`), and when any is missing the run
exits with a non-zero status and the error `verify: N of M indexed books are
missing from the datamart`. Any other answer or a transport error aborts the run
with `check book N in the search service: ...`, because search itself is not
answering.

```bash
./bin/control -verify -search-url http://localhost:7003
```

## Query-check mode

The `-check-queries <file>` flag submits nothing and does not connect to MongoDB. It reads an
expected-results file written by `corpus expect` (`corpus/README.md`, `DECISIONS.md` #23) and
`control.QueryChecker` sends each query to the `QuerySearcher` port, implemented by
`httpclient.SearchClient` with `GET /search?q=<query>&limit=<limit>`. It compares the total and
the ordered book IDs with the expected ones. Each query logs `[CONTROL] query matches` or
`[CONTROL] query differs` (with the expected and the received total and IDs), carrying the
`request_id` and `served_by` of the answer, so every result names the worker that gave it. The
run ends with `[CONTROL] query check finished` and exits with a non-zero status when any query
differs. A failed request aborts the run: search itself is not answering.

```bash
./bin/control -check-queries corpus/expected/smoke.json -search-url http://localhost:7003
```

The images carry the committed files at `/usr/share/boogle/expected`. The check runs outside
measurement windows: after a set is loaded and before measuring, and after a fault.

## Publish mode

The `-publish` flag publishes a new Design A index snapshot by hand (`DECISIONS.md` #25), for
freshness experiments and rehearsals:
1. `control.PublishRequest` reads the snapshot pointer.
2. It submits the task `publish:<n>`, where `n` is one past the published sequence.
3. It polls the task until it is done or failed, at most `-wait-timeout`.

The work itself is done by a worker with the indexing role and `-object-store`: it exports the
published index version, uploads it to Garage as `index/snapshots/<n>.snapshot`, reads it back to
check its SHA-256, and only then moves the pointer. The run ends with `[CONTROL] snapshot published`
and the sequence, key, size and SHA-256 the pointer now names. A failed publish task exits non-zero
with its reason; `-retry-failed` offers it again.

```bash
docker compose --profile tools run --rm control -publish
```

Workers started with `-publish-quiet` (X) also publish on their own (`DECISIONS.md` #25). Every
2 s, each of them reads the pointer and the index tasks done after the export of the published
snapshot began, by MongoDB's clock, and submits `publish:<n>` once the last of them finished X ago
or the first one T_max ago (`-publish-max-wait`), or at once if the datamart's index version moved.
Every worker submits the same task ID, so the cluster gets one task without a leader, and a manual
`-publish` meets the same task. A publish task that failed is offered again once it has been failed
for T_max. The worker logs `[PUBLISH] publication requested` with the reason and the first and last
unpublished index task.

## Batch mode

The `-batch <name>` flag measures index freshness (§4.2 of the statement, `DECISIONS.md` #28). It
reads the batch `<name>` (`scaling-1` … `scaling-4`, `fault-1` … `fault-3`) from `-workload`,
together with each book's probe word and postings, and refuses to start if any of its books is
already on the task list. Then `control.FreshnessProbe`:
1. submits the ingest tasks of the batch;
2. every 250 ms, reads the step of each book, asks Consul for the `boogle-search` instances whose
   checks pass (`/v1/health/service/boogle-search?passing=1`, the pool the gateway routes to) and
   searches each indexed book's probe word with `limit=100` straight on every ready instance,
   bypassing the gateway;
3. sends at most 4 probe queries to an instance per round, the book indexed longest ago first,
   and all of the instance's pending books in the round after it showed a new one;
4. stops when every book failed or is returned by every ready instance, but not before `-hold`
   has passed since the submission, or after `-wait-timeout` (which must be longer than `-hold`).

`-hold` is for the fault runs: the batch settles in seconds, and the probe goes on logging every
change of the ready instances (`[CONTROL] ready search instances`) while machines fall and come
back. `scripts/block.sh fault` sets it to the length of the measurement window.

Every time is read on the control's clock, so clock skew between machines does not enter the
figure; the resolution is one round. Freshness is the time from a book being seen indexed to the
last ready instance returning it. The log has one `[CONTROL] book visible` line per book and
instance, one `[CONTROL] book timings` line per book at the end, and the batch summary:

```
[CONTROL] batch finished batch=scaling-1 books=35 ingested=35 indexed=35 visible_on_all=35 failed=0
         never_visible=[] started_at=... settled_at=... finished_at=... elapsed=...
         freshness_median=... freshness_p95=... freshness_max=...
         ingest_books_per_second=... index_postings_per_second=... instances=map[...]
         probe_queries=... probe_query_errors=...
```

```bash
docker compose --profile tools run --rm control -batch scaling-1
```

## Reconcile mode

The `-reconcile` flag checks data integrity after a fault (§5.3 of the statement, `DECISIONS.md`
#28). `control.Reconciler` reads every ingest and index task of the task list and checks each book,
eight at a time:
- **ingestion done** → the book is in the object store, matches its own completion marker, and its
  header and body have the SHA-256 that `corpus workload` computed from the mirror
  (`workload.json`, `digests`);
- **indexing done** → `GET /books/{id}` through `-search-url` publishes it, and, for the books of
  the update set, every search instance Consul reports passing returns it once for its probe word,
  and the published index version in MongoDB holds exactly as many postings of the book as the
  corpus gives it (`workload.json`, `probes[].postings`).

Each book gets the most severe class its checks found:

| Class | Meaning |
|---|---|
| `lost` | Ingestion acknowledged, but the object store does not hold the book |
| `corrupt` | Stored, but different from its marker or from the corpus; or indexed with fewer postings than the corpus gives it |
| `duplicated` | Indexed with more postings than the corpus gives it, or returned more than once in one answer |
| `unpublished` | Indexing acknowledged, but search does not publish the book |
| `not_visible` | Published, but a ready instance does not return it for its probe word |
| `inaccessible` | A check could not reach the object store, search, Consul or MongoDB: nothing is concluded |
| `stale` | Design A only: search does not show the book yet because it was indexed after the published snapshot's export began, or the instance answered with an older snapshot than the published one |
| `failed` | A task failed after every attempt |
| `in_progress` | Not acknowledged yet |
| `intact` | Every check passed |

The log has one `[CONTROL] book not intact` line per book that is not intact, one
`[CONTROL] task retried` line per task that needed more than one attempt (with its owner, the
worker that took it over), and the summary:

```
[CONTROL] reconcile finished books=... lost=0 corrupt=0 duplicated=0 unpublished=0 not_visible=0
         inaccessible=0 stale=0 failed=0 in_progress=0 intact=... retried_tasks=... stored_books=...
         unlisted=[...] unchecked_digests=[...] instances=[...] index_versions=map[...]
         published_snapshot=... elapsed=...
```

`unlisted` names the stored books that are not on the task list, `unchecked_digests` the
acknowledged books the workload has no digest for, `index_versions` the snapshot versions each
instance answered with and `published_snapshot` the snapshot the pointer named when the
reconciliation started (Design A; 0 in Design B, which has no snapshots and so never reports
`stale`). The run exits non-zero when any book is lost, corrupt, duplicated, unpublished or not
visible. Run during a fault, it tells what is only inaccessible or stale; run after the
restoration, what was really lost. A `stale` book in the reconciliation after the restoration
means the run did not settle: the run summary warns about it.

```bash
docker compose --profile tools run --rm control -reconcile
```

## Coordination metrics

The run summary adds the cost of every finished step, read from the claim and
completion times of the tasks:

```
[CONTROL] run finished indexed=2 skipped=0 failed=0 pending=0 elapsed=... books_per_second=...
         ingest_step_total=... ingest_step_avg=... index_step_total=... index_step_avg=... books=2
```

`*_step_avg` spreads each total over the books that settled (indexed plus failed),
so the report can compare ingestion cost against indexing cost per book. A step's
time is that of its last attempt. Each worker also logs every task it settles
(`[TASKS] task done`, `task will be retried`, `task failed`) with its `node`,
`task_id`, `book_id`, `token`, `attempt` and `duration`, and every line it writes
while working on the task (download retries, the stored book) carries the same IDs
(`docs/architecture.md`, "Tracing").

## Code layout

The Control Module follows the hexagonal layout of the whole module
([architecture.md](architecture.md#code-structure-hexagonal-layout)). The core holds
the rules and declares every interface it needs; MongoDB and HTTP are adapters;
`cmd/control` only parses flags and wires.

| Package | Role | Contents |
|---|---|---|
| `internal/control` | Core | `Coordinator` (submit, wait, summary), `Verifier` (`-verify`), `Discoverer` (`-discover`), `QueryChecker` (`-check-queries`), `PublishRequest` (`-publish`), `FreshnessProbe` (`-batch`), `Reconciler` (`-reconcile`), and the ports in `ports.go` and `publish_request.go` |
| `internal/mongodb` | Driven adapter | `TaskQueue`: submit, read the steps of each book, reset failed tasks, list indexed books |
| `internal/control/httpclient` | Driven adapter | `IngestionClient` (datalake listing), `SearchClient` (one published book, one search page) and `InstanceSearchClient` (one search page of a given instance), with the mapping of status codes onto the core errors |
| `internal/consul` | Driven adapter | `Agent.PassingInstances`: the instances of a service whose checks pass |
| `cmd/control` | Composition root and command line | Flags and environment variables, the datamart connection, the workload batch, calls to the use cases, the run summary log line |

Ports of the control core and their adapters:

| Port | Used by | Implemented by |
|---|---|---|
| `TaskBoard` (`Submit`, `Pipelines`) | `Coordinator` | `mongodb.TaskQueue` |
| `IndexedBookLister` (`IndexedIDs`) | `Verifier` | `mongodb.TaskQueue` |
| `DatalakeBookLister` (`ListDatalakeBooks`) | `Discoverer` | `httpclient.IngestionClient` (`GET /ingest/list`) |
| `SearchService` (`IsPublished`) | `Verifier` | `httpclient.SearchClient` (`GET /books/{book_id}`) |
| `QuerySearcher` (`SearchQuery`) | `QueryChecker` | `httpclient.SearchClient` (`GET /search`) |
| `PublishBoard` (`Submit`, `TaskState`) | `PublishRequest` | `mongodb.TaskQueue` |
| `SnapshotReader` (`PublishedSnapshot`) | `PublishRequest` | `mongodb.SnapshotPointer` |
| `TaskBoard` (`Submit`, `Pipelines`) | `FreshnessProbe` | `mongodb.TaskQueue` |
| `TaskLedger` (`BookTasks`) | `Reconciler` | `mongodb.TaskQueue` |
| `StoredBookReader` (`ListBookIDs`, `ReadBook`) | `Reconciler` | `objectstore.Store` |
| `SearchService`, `ReadyInstanceLister`, `InstanceSearcher` | `Reconciler` | as above |
| `ReadyInstanceLister` (`ReadySearchInstances`) | `FreshnessProbe` | `consul.Agent.PassingInstances`, wrapped in `cmd/control` |
| `InstanceSearcher` (`SearchInstance`) | `FreshnessProbe` | `httpclient.InstanceSearchClient` (`GET /search` on one instance) |

The constructors of the control core return `control.ErrMissingDependency` when a
port is missing, and `httpclient/ports.go` and `mongodb/task_ports.go` assert at
compile time that the adapters satisfy their ports. `-retry-failed` calls
`TaskQueue.ResetFailed` directly from `cmd/control`.

## Tests

```bash
go test ./internal/control/... ./internal/tasks/ ./cmd/control/
go test -race ./internal/control/... ./internal/tasks/
go test -run 'Task|Submit|Claim|Expired|Retried|ResetFailed|Pipelines' ./internal/mongodb/   # needs MongoDB
scripts/e2e_control.sh                                                                    # needs MongoDB and the mirror
```

The core tests (`internal/control`) run the coordinator against an in-memory task
board: submit only what is not indexed, wait until everything settles, keep waiting
through a failed read, and stop at the deadline with the pending books counted. The
runner tests (`internal/tasks`) cover chaining, backoff, permanent failures, lease
loss and shutdown. The live tests of `mongodb.TaskQueue` pin the claim order, the
lease takeover with fencing, the retry delay and `ResetFailed`. `scripts/e2e_control.sh`
runs one ingestion and one indexing worker and asserts the whole flow on real books.
`cmd/control/main_test.go` pins the flag handling, such as `-verify` working without
book IDs and the removed orchestrator flags being rejected.

## Worker routes used by the Control Module

* `GET /ingest/list` → `{"count":3,"books":[5,17,1342]}`; source of the `-discover`
  candidates.
* `GET /books/{book_id}` → book metadata from the datamart; used by `-verify`: `200`
  means the book is searchable, `404` means it is missing.
