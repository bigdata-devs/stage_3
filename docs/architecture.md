# Architecture

This document describes the architecture of Boogle Engine as it stands during Stage 3, Phase 1 (common base of both designs), at two levels:

- **System level**: the processes (workers with the ingestion, indexing and search roles, the Control Module), the stores they share (the Garage datalake and the MongoDB datamart, which also holds the shared task list) and how they talk to each other.
- **Code level**: the hexagonal (ports and adapters) layout of the Go module, in which each use case lives in a core package that declares the interfaces it needs, and every technology (HTTP, MongoDB, S3, the filesystem, Project Gutenberg) sits in an adapter behind one of those interfaces.

## System Overview

```mermaid
graph TB
    subgraph "Front-End Boundary"
        Browser[Web Browser]
    end

    subgraph "Support infrastructure"
        Nginx[gateway: nginx + consul-template<br/>:7003, only public entry<br/>least_conn over ready instances]
        Consul[Consul<br/>registry + readiness checks]
    end

    subgraph "Workers (one binary, roles by -roles)"
        Search[search role<br/>N replicas, stateless]
        Ingestion[ingestion role<br/>:7001<br/>pulls ingest tasks]
        Indexing[indexing role<br/>:7002<br/>pulls index tasks]
    end

    Control[Control Module<br/>CLI tool, on demand<br/>submits and watches]

    subgraph "Storage Layer"
        Datalake[Garage bucket<br/>boogle-datalake<br/>raw books + markers]
        Datamart[(MongoDB<br/>:27017<br/>index + tasks)]
    end

    subgraph "External"
        Gutenberg[Gutenberg mirror<br/>HTTP]
    end

    Browser -->|GET /search<br/>GET /books/:id<br/>GET /search/filters| Nginx
    Nginx -->|X-Request-ID| Search
    Search -.->|register role,<br/>LAN IP:port| Consul
    Ingestion -.->|register| Consul
    Indexing -.->|register| Consul
    Consul -.->|GET /health/ready/role<br/>every 2 s| Search
    Consul -.->|passing search instances| Nginx
    Search -->|Read index| Datamart

    Control -->|Submit ingest tasks,<br/>read their progress| Datamart
    Control -->|GET /ingest/list<br/>-discover only| Ingestion
    Control -->|GET /books/:id<br/>-verify only| Nginx

    Ingestion -->|Claim / renew / complete<br/>ingest tasks; submit index task| Datamart
    Ingestion -->|HTTP GET| Gutenberg
    Ingestion -->|Put body, header,<br/>then marker| Datalake

    Indexing -->|Claim / renew / complete<br/>index tasks| Datamart
    Indexing -->|Read, checked<br/>against the marker| Datalake
    Indexing -->|Write index| Datamart

    style Search fill:#e1f5ff
    style Ingestion fill:#fff4e1
    style Indexing fill:#ffe1f5
    style Control fill:#f0f0f0
```

The workers find their work themselves: the ingestion and indexing roles pull tasks from the `tasks` collection of the datamart (`DECISIONS.md` #16). Clients find the search instances through the gateway, which routes only to the instances whose readiness check passes in Consul (`DECISIONS.md` #18, [discovery.md](discovery.md)). The Control Module never calls a worker to do work; it writes ingest tasks and waits until each book is indexed or failed. Every role keeps its HTTP API for manual, one-off requests.

## Code Structure: Hexagonal Layout

Every process is built from the same three kinds of package:

- **Core** packages hold the domain model and the use cases. They declare, as Go interfaces, both the operations they offer (*driving ports*) and the operations they need from the outside world (*driven ports*). They import no HTTP, MongoDB or filesystem code.
- **Adapters** connect a core to a technology. *Driving adapters* (the HTTP handlers, the task runners, the command line) call a core through its driving ports; *driven adapters* (MongoDB, the datalake, the Gutenberg client, the HTTP clients of the Control Module) implement its driven ports.
- **Composition roots** (`cmd/*`) read the configuration, construct the adapters, inject them into the core constructors and serve. They contain no business rules.

### Packages by layer

| Layer | Package | Responsibility |
|---|---|---|
| Core: domain | `internal/models` | Domain types (`BookID`, `Book`, `StoredBook`, `BookMetadata`, `IndexBookInput`, `IngestionResult`, `FilterValues`) and the cross-boundary errors (`ErrBookNotFound`, `ErrBookUnavailable`, `ErrTransient`, `ErrPermanent`). No struct tags, no imports outside the standard library. |
| Core: domain | `internal/indexer` | Tokenizer (`Tokenize`, `Normalize`, `ProcessText`) and metadata parser (`ExtractMetadata`), shared by indexing and search so a query term is normalized exactly like an indexed term. |
| Core: use case | `internal/ingestion` | `ingestion.Service`: one shared download per book inside the process (single-flight), bounded download slots, a per-ingestion budget, retries of transient failures, and the already-stored check that answers `available` without downloading. `IngestBook` is the handler of ingest tasks. |
| Core: use case | `internal/indexing` | `indexing.Service`: index one book (the handler of index tasks), rebuild the whole index under a cross-replica lease, report index statistics. Owns `ErrRebuildInProgress`, `IndexStats`, `RebuildReport`. |
| Core: use case | `internal/search` | `search.Service`: query parsing into at most 10 distinct terms, paging and year rules, filter normalization, and the empty-terms short-circuit. `search.CatalogService`: one published book and the `GET /search/filters` values. |
| Core: use case | `internal/tasks` | The shared task list: `Task`, its states and the per-book `Pipeline`, the `Queue` port, and `Runner`, the loops that claim tasks of one kind, keep their lease, run the handler, chain the index task after a done ingest task, and settle the result (done, retried with growing backoff, or failed). |
| Core: use case | `internal/control` | `Coordinator` (submit ingest tasks and wait for every book to settle), `Verifier` (`-verify`), `Discoverer` (`-discover`). |
| Driving adapter | `internal/api` | Shared HTTP kit used by the three APIs: `ErrorResponse`, `WriteJSON`, `ParseBookIDPath`, `WriteInvalidBookID`, `InternalErrorCode`, `InvalidBookIDCode`, `BookNotFoundCode`. Test helpers live in `internal/api/apitest`. |
| Driving adapter | `internal/api/ingestionapi` | Ingestion API handlers (`POST /ingest/{book_id}`, `GET /ingest/status/{book_id}`, `GET /ingest/list`) and their response types. |
| Driving adapter | `internal/api/indexingapi` | Indexing API handlers (`POST /index/update/{book_id}`, `POST /index/rebuild`, `GET /index/status`), including the slot queue that bounds concurrent updates. |
| Driving adapter | `internal/api/searchapi` | Search API handlers (`GET /search`, `GET /books/{book_id}`, `GET /search/filters`) and the CORS policy; only this API is browser-facing. |
| Driving adapter | `cmd/control` (flags) | Turns command-line flags into calls to the control use cases. |
| Driven adapter | `internal/crawler` | `GutenbergClient` (implements `ingestion.BookFetcher`) and the header/body splitter. |
| Driven adapter | `internal/datalake` | Batch folder layout, atomic file writes, listing of complete books (implements `ingestion.BookStore` and `indexing.BookSource`); used by tests and runs without Docker. |
| Driven adapter | `internal/objectstore` | The shared datalake of the cluster: one S3 bucket (Garage, `DECISIONS.md` #14) holding each book as body, header and a completion marker with their SHA-256, written last; every read is checked against the marker (implements the same two ports). |
| Driven adapter | `internal/mongodb` | Datamart: connection, schema and indexes, write path, rebuild and rebuild lease, readers and the search aggregation (driven ports of `indexing` and `search`), and `TaskQueue`, the `tasks` collection (implements `tasks.Queue` and the ports of `control`). |
| Driven adapter | `internal/control/httpclient` | `IngestionClient` (the datalake listing, for `-discover`) and `SearchClient` (one published book, for `-verify`), with their wire types. |
| Composition root | `cmd/worker`, `cmd/control` | Configuration, wiring, HTTP server, task runners, graceful shutdown. `cmd/worker` mounts the routes of the roles named by `-roles` (`ingestion`, `indexing`, `search`) on one server, routes of other roles answering `404`, and starts one task runner for each of its ingestion and indexing roles. |

### Ports and the adapters that implement them

```mermaid
graph LR
    subgraph Driving["Driving adapters"]
        IngAPI["api/ingestionapi"]
        IdxAPI["api/indexingapi"]
        SrcAPI["api/searchapi"]
        Runners["tasks.Runner<br/>(ingest, index)"]
        CLI["cmd/control<br/>flags"]
    end

    subgraph Core["Core"]
        Ing["ingestion.Service"]
        Idx["indexing.Service"]
        Src["search.Service<br/>search.CatalogService"]
        Ctl["control: Coordinator,<br/>Verifier, Discoverer"]
    end

    subgraph Driven["Driven adapters"]
        Crawler["crawler.GutenbergClient"]
        Lake["objectstore.Store<br/>datalake.Datalake"]
        Mongo["mongodb: BookIndexer, RebuildLocker,<br/>DatamartReader, SearchIndex"]
        Tasks["mongodb.TaskQueue"]
        HTTPC["control/httpclient:<br/>IngestionClient, SearchClient"]
    end

    IngAPI -->|BookIngester, DatalakeReader| Ing
    IdxAPI -->|BookIndex| Idx
    SrcAPI -->|Searcher, BookCatalog| Src
    Runners -->|Handler: IngestBook| Ing
    Runners -->|Handler: IndexBook| Idx
    Runners -->|Queue| Tasks
    CLI --> Ctl

    Ing -->|BookFetcher| Crawler
    Ing -->|BookStore| Lake
    Idx -->|BookSource| Lake
    Idx -->|IndexWriter, RebuildLocker, IndexMetrics| Mongo
    Src -->|Index, CatalogStore| Mongo
    Ctl -->|TaskBoard, IndexedBookLister| Tasks
    Ctl -->|SearchService, DatalakeBookLister| HTTPC

    style Ing fill:#fff4e1
    style Idx fill:#ffe1f5
    style Src fill:#e1f5ff
    style Ctl fill:#f0f0f0
```

Arrows show the direction of calls, labelled with the port used; every core also uses the shared domain packages `internal/models` and `internal/indexer`. Source-code dependencies all point **into** the core: a driving adapter imports the core to call it, and a driven adapter imports the core to implement its interfaces. No core package imports an adapter.

| Core | Driving ports (offered) | Driven ports (required) | Implemented by |
|---|---|---|---|
| `ingestion` | `BookIngester` (`Ingest`), `DatalakeReader` (`Locate`, `ListBookIDs`), `IngestBook` as a `tasks.Handler` | `BookFetcher` | `crawler.GutenbergClient` |
| | | `BookStore` | `objectstore.Store` (shared bucket) or `datalake.Datalake` (local folder) |
| `indexing` | `BookIndex` (`IndexBook`, `Rebuild`, `Stats`); `IndexBook` is also a `tasks.Handler` | `BookSource` | `objectstore.Store` or `datalake.Datalake` |
| | | `IndexWriter` (with the `NextBook` stream) | `mongodb.BookIndexer` |
| | | `RebuildLocker` / `RebuildLease` | `mongodb.RebuildLocker` (lease in the `locks` collection) |
| | | `IndexMetrics` | `mongodb.DatamartReader` |
| `search` | `Searcher` (`Search`), `BookCatalog` (`PublishedBook`, `FilterOptions`) | `Index` | `mongodb.SearchIndex` |
| | | `CatalogStore` | `mongodb.DatamartReader` |
| `tasks` | `Runner.Run` | `Queue` (`Submit`, `Claim`, `Renew`, `Complete`, `Retry`, `Fail`), `Handler` | `mongodb.TaskQueue`; the handlers above |
| `control` | none: `cmd/control` calls the use-case types directly | `TaskBoard` (`Submit`, `Pipelines`), `IndexedBookLister` | `mongodb.TaskQueue` |
| | | `DatalakeBookLister` | `httpclient.IngestionClient` |
| | | `SearchService` | `httpclient.SearchClient` |

### Rules the layout enforces

- **Ports belong to the core that consumes them.** Every interface outside test files is declared in a core package; the only exception is the unexported test seam `mongodb.booksSearcher`.
- **Adapters prove their ports at compile time.** Each driven adapter has a small `ports.go` (in `mongodb`: `indexing_ports.go`, `task_ports.go`, ...) with assertions such as `var _ tasks.Queue = TaskQueue{}`, so a change to a port breaks the adapter's build instead of failing at run time.
- **Core constructors reject missing ports.** `indexing.NewService` and `ingestion.NewService` return `ErrMissingPort`, `search.NewService` and `search.NewCatalogService` return `ErrMissingIndex` and `ErrMissingCatalogStore`, `tasks.NewRunner` returns `tasks.ErrMissingPort`, and the control constructors return `ErrMissingDependency`, so a wiring mistake fails at start-up.
- **Wire and storage shapes live in adapters.** `internal/models` and `internal/tasks` have no struct tags. The JSON response types are declared in the handler packages (`searchapi.SearchResponse`, `indexingapi.RebuildResponse`, ...), the stored BSON shapes in `mongodb` (`bookDocument`, `taskDocument`), and the decoded answers of the internal APIs in `control/httpclient` (`BookList`).
- **Errors cross boundaries as core errors.** Adapters translate technology errors into the errors of `internal/models` or of the core they serve. For example, `mongodb.RebuildLocker` wraps the adapter-level `ErrRebuildLocked` into `indexing.ErrRebuildInProgress`, which `indexingapi` maps to `409`; `mongodb.TaskQueue` reports a write whose fencing token no longer matches as `tasks.ErrLeaseLost`; the Gutenberg client classifies HTTP failures as `ErrTransient` or `ErrBookUnavailable`, which decide between a retry and a failed task.
- **The worker serves only what its roles name.** `cmd/worker` links the three handler packages, so any worker can take any role by configuration, but it mounts only the routes of its assigned roles; `cmd/control` links no handler package, and no binary links `apitest` or `testing`.

### Wiring: the composition roots

The roots are the only place where concrete adapters meet the core. `cmd/worker/main.go` reads the roles, opens the datamart (every role needs it: search reads the index, ingestion and indexing pull their tasks from it), calls one mount function per role, starts the task runners and serves. The search role, from `cmd/worker/search.go`:

```go
reader := mongodb.NewDatamartReader(client)
searchHandler, err := buildSearchHandler(mongodb.NewSearchIndex(reader)) // search.NewService(index) → searchapi.NewSearchHandler
catalogHandler, err := buildCatalogHandler(reader)                       // search.NewCatalogService(store) → searchapi.NewCatalogHandler
```

The indexing role, from `cmd/worker/indexing.go`:

```go
indexing.NewService(indexing.Ports{
    Source:  lake,                            // objectstore.Store, or datalake.Datalake without -object-store
    Writer:  mongodb.NewBookIndexer(client),
    Locker:  mongodb.NewRebuildLocker(client),
    Metrics: mongodb.NewDatamartReader(client),
})
```

The same `indexing.Service` backs the HTTP handler and a `tasks.Runner` of kind `index` whose handler is `service.IndexBook`. The ingestion role (`cmd/worker/ingestion.go`) builds `ingestion.NewService(ingestion.Ports{Fetcher: fetcher, Store: lake}, retry, limits)` with a `crawler.GutenbergClient` and the datalake (`cmd/worker/datalake.go` opens `objectstore.Store` when `-object-store` is set and `datalake.Datalake` otherwise), hands it to `ingestionapi.NewIngestionHandler`, and to a `tasks.Runner` of kind `ingest` whose handler is `service.IngestBook`. Both runners use `mongodb.NewTaskQueue(client)` with the worker's `-node` as the task owner (`cmd/worker/tasks.go`). `cmd/control` connects to the datamart, builds `mongodb.TaskQueue` and the two `httpclient` clients, and passes them to the control use cases.

### Testing by layer

- **Cores** are tested with in-memory fakes of their driven ports (`internal/*/service_test.go`, `internal/tasks/runner_test.go`, `internal/control/*_test.go`), so retry, backoff, lease loss, chaining, single-flight and coordination rules run without a network or a database.
- **Driving adapters** test the HTTP contract (status codes, error bodies, CORS), either against the real core with a fake driven port behind it (`searchapi/stub_index_test.go` implements `search.Index`) or against a fake driving port. Shared assertions live in `internal/api/apitest`.
- **Driven adapters** are tested against the real technology: `internal/mongodb` (including the claim, fencing and takeover rules of `TaskQueue`) against a live MongoDB and `internal/objectstore` against a live Garage (both skip when none is reachable), `control/httpclient` against `httptest` servers, `datalake` against temporary directories.

## Data Flow: Ingestion to Search

```mermaid
sequenceDiagram
    participant User
    participant Control
    participant Tasks as MongoDB tasks
    participant Ingestion as ingestion worker
    participant Gutenberg
    participant Datalake as Garage datalake
    participant Indexing as indexing worker
    participant Index as MongoDB index
    participant Search

    User->>Control: Run with -ids 1342,84
    Control->>Tasks: Submit ingest:1342, ingest:84 (pending)

    Ingestion->>Tasks: Claim the oldest pending ingest task<br/>(owner, token+1, lease 30 s)
    Ingestion->>Gutenberg: HTTP GET pg1342.txt
    Gutenberg-->>Ingestion: Plain-text book
    Ingestion->>Datalake: Put body, header,<br/>then marker complete/1342
    Ingestion->>Tasks: Submit index:1342, then complete ingest:1342 (token checked)

    Indexing->>Tasks: Claim index:1342
    Indexing->>Datalake: Read header and body,<br/>check them against the marker
    Indexing->>Indexing: Extract metadata<br/>Tokenize body
    Indexing->>Index: pending, drop old postings,<br/>upsert postings, published
    Indexing->>Tasks: Complete index:1342 (token checked)

    loop every second
        Control->>Tasks: Read the steps of 1342 and 84
    end
    Control-->>User: run finished indexed=2 ...

    User->>Search: GET /search?q=adventure
    Search->>Search: Parse q into terms (search core)
    Search->>Index: Resolve index version, then one aggregation<br/>on postings_vN: AND match, score, filters, count, page
    Index-->>Search: Total + one page of books
    Search-->>User: 200 OK {results: [...]}
```

## Coordination: the Shared Task List

The end-to-end model (support infrastructure versus application workers, the life of a book, and what happens when each piece fails) is in [coordination.md](coordination.md); this section specifies the task list itself.

```mermaid
stateDiagram-v2
    [*] --> pending: Control submits ingest:<id><br/>(or a done ingest task submits index:<id>)
    pending --> claimed: a worker claims it<br/>(token + 1, attempts + 1, lease 30 s)
    claimed --> claimed: renewed every 10 s while working
    claimed --> claimed: lease expired, another worker claims it<br/>(the old token is fenced out)
    claimed --> done: handler succeeded
    claimed --> pending: transient error<br/>(not_before = now + backoff · 2^(attempt-1))
    claimed --> pending: worker shutting down (no wait)
    claimed --> failed: permanent error or attempts exhausted
    failed --> pending: control -retry-failed
    done --> [*]
```

- **Finding and claiming work.** Each ingestion or indexing role runs as many claim loops as it has slots (`-workers` and `-max-concurrent-updates`). A loop claims with one atomic `findOneAndUpdate`: the oldest `pending` task of its kind whose `not_before` has passed, or a `claimed` one whose `lease_until` has passed. All times are the MongoDB server's (`$$NOW`), never a worker's clock. A loop with nothing to claim looks again after 500 ms.
- **Fencing.** Renewing, completing, retrying or failing a task matches its `_id`, `state: claimed` and the `token` it was claimed with. A worker that lost its lease gets `tasks.ErrLeaseLost`, stops the work and discards the result; the new owner repeats it, which is safe because every write is idempotent.
- **Cluster-wide single-flight.** Because claiming is atomic, one book is downloaded by one worker at a time across all nodes. The in-process single-flight of `ingestion.Service` remains for manual `POST /ingest` requests.
- **Ready before indexing.** The ingest task submits `index:<id>` only after the store's completion marker is written, and before it marks itself done, so an indexer never gets an incomplete book and a crash between the two steps only repeats the (idempotent) ingestion.
- **Node-by-task matrix.** A done task keeps its `owner` (the worker's `-node`), `token`, `attempts` and its claim and completion times, and every log line written while the task runs carries `node`, `task_id`, `book_id`, `token` and `attempt` (see [Tracing](#tracing-ids-on-every-log-line)).

## Discovery and Readiness

Every worker registers each of its roles in the Consul agent of its machine as `boogle-<role>-<node>`, with the address other machines reach it at (`-advertise`: the host's LAN IP and published port in the lab). Consul calls the role's `GET /health/ready/<role>` every 2 s. Readiness means the role can do its job now: search needs the datamart and a readable published index version; ingestion and indexing need the datamart (the task list) and the book store. The gateway's consul-template renders the passing `boogle-search` instances into the nginx upstream and reloads nginx on every change, so new, failed and recovered instances join and leave the routing pool without anyone editing a file. The full contract (public versus internal endpoints, timings, request IDs, lab layout and the join/leave/recover trace) is in [discovery.md](discovery.md).

## Tracing: IDs on Every Log Line

Every log line written on behalf of a unit of work names that work and the node that did it (`DECISIONS.md` #19), so a book or a request can be followed across machines with `grep` alone:

| Unit of work | Attributes | Attached by |
|---|---|---|
| Any line of a worker | `node`, `roles` | `cmd/worker` (default logger) |
| A task | `task_id`, `book_id`, `token`, `attempt` | `tasks.Runner`, on the context it passes to the handler |
| An HTTP request | `request_id` (the gateway's `X-Request-ID`, or a new one) | the worker's request middleware |

The attributes travel in the `context.Context` (`internal/logctx`), not in a logger handed down through the ports: `logctx.With(ctx, ...)` attaches them and the process's `logctx.Handler` writes them first on every line logged with a `slog.*Context` function. Code deep in a core or an adapter therefore tags its lines just by logging with the `ctx` it already receives. Ingestion's single-flight download outlives a caller who stops waiting, so it runs on `context.WithoutCancel` of the first caller's context: the caller's IDs stay, its cancellation does not. Lines that belong to no unit of work (start-up, shutdown, registration) carry only `node` and `roles`.

```bash
docker compose logs --no-log-prefix ingestion indexing | grep "book_id=11 "      # ingest:11 and index:11, with their nodes
docker compose logs --no-log-prefix nginx search | grep "request_id=<X-Request-ID>"  # gateway line and the instance that served it
```

## Storage Architecture

```mermaid
graph TB
    subgraph "Storage Layer"
        subgraph Datalake["Garage bucket boogle-datalake (internal/objectstore)"]
            direction TB
            B1[books/1342/body.txt<br/>books/1342/header.txt]
            M1[complete/1342<br/>SHA-256 and size of both parts]
            B3[...]
        end

        subgraph Datamart["MongoDB boogle database (internal/mongodb)"]
            direction TB
            Versions[index_versions collection<br/>_id: current<br/>Published and building version]
            Books[books_vN collection<br/>_id: book_id<br/>Metadata + status]
            InvertedIndex[postings_vN collection<br/>One document per term and book<br/>term, book_id, tf]
            Locks[locks collection<br/>_id: rebuild<br/>Rebuild lease]
            TaskList[tasks collection<br/>_id: ingest:id / index:id<br/>state, owner, token, lease]
        end
    end

    Ingestion -->|Put body, header| B1
    Ingestion -->|Put marker last| M1
    Ingestion -->|Claim / complete| TaskList

    Indexing -->|Read, verify| B1
    Indexing -->|Upsert| Books
    Indexing -->|Upsert| InvertedIndex
    Indexing -->|Claim / renew| Locks
    Indexing -->|Claim / complete| TaskList

    Control -->|Submit / read| TaskList

    Search -->|Read| Books
    Search -->|Read| InvertedIndex

    style Datalake fill:#fff4e1
    style Datamart fill:#ffe1f5
```

Without `-object-store` (tests and runs without Docker) the datalake is the Stage 2 folder layout of `internal/datalake`: `batch_<from>_<to>/<id>/<id>_body.txt`, then `<id>_header.txt`, written atomically by temp file and rename.

## Service Interaction and Thread Boundaries

```mermaid
graph TB
    subgraph "Worker process (roles ingestion, indexing)"
        direction TB
        W_Server[HTTP Server<br/>Goroutine per request]
        W_IngRunner[ingest runner<br/>-workers claim loops]
        W_IdxRunner[index runner<br/>-max-concurrent-updates claim loops]
        W_IngCore[ingestion.Service<br/>single-flight per book<br/>download slots]
        W_IdxSlots[indexingapi<br/>update slots]
        W_IdxCore[indexing.Service<br/>rebuild flag]
    end

    subgraph "Worker process (role search, per replica)"
        direction TB
        S_Server[HTTP Server<br/>Goroutine per request]
        S_Core[search.Service<br/>stateless]
    end

    subgraph "Control Module process (on demand)"
        C_Coordinator[Coordinator<br/>submit, then poll every second]
    end

    subgraph "MongoDB"
        Mongo_Pool[Connection Pool<br/>maxPoolSize: 100 per client]
    end

    W_Server --> W_IngCore
    W_Server --> W_IdxSlots
    W_IdxSlots --> W_IdxCore
    W_IngRunner --> W_IngCore
    W_IdxRunner --> W_IdxCore
    W_IngRunner -->|Claim, renew, settle| Mongo_Pool
    W_IdxRunner -->|Claim, renew, settle| Mongo_Pool
    W_IdxCore -->|Write index / rebuild| Mongo_Pool
    S_Server --> S_Core
    S_Core -->|One aggregation per query| Mongo_Pool
    C_Coordinator -->|Submit, read steps| Mongo_Pool

    style W_IngRunner fill:#fff4e1
    style W_IdxRunner fill:#ffe1f5
    style S_Server fill:#e1f5ff
    style C_Coordinator fill:#f0f0f0
```

On `SIGTERM` a worker cancels its runners: each running task is handed back at once (`pending`, no backoff), the server drains its requests, and only then does the datamart connection close.

## Stage 3 Migration: What Changes

```mermaid
graph LR
    subgraph "Stage 2"
        direction TB
        S2_Ingestion[Ingestion<br/>1 replica]
        S2_Indexing[Indexing<br/>1 replica]
        S2_Search[Search<br/>N replicas behind nginx, DNS-resolved]
        S2_Mongo[MongoDB<br/>1 instance]
        S2_FS[Shared Filesystem<br/>datalake/, control/]
        S2_Control[Control Module<br/>HTTP orchestrator]
    end

    subgraph "Stage 3"
        direction TB
        S3_Workers[Interchangeable workers<br/>roles by configuration]
        S3_Search[Search<br/>replicas on several nodes<br/>Consul + gateway]
        S3_Mongo[(MongoDB<br/>Replica Set)]
        S3_Object[Garage bucket]
        S3_Tasks[(tasks collection<br/>leases + fencing)]
    end

    S2_Ingestion -.->|Done: one worker binary| S3_Workers
    S2_Indexing -.->|Done: one worker binary| S3_Workers
    S2_Search -.->|Done: discovery + readiness, DECISIONS #18| S3_Search
    S2_Mongo -.->|Pending: replica set| S3_Mongo
    S2_FS -.->|Done: DECISIONS #14| S3_Object
    S2_Control -.->|Done: DECISIONS #16| S3_Tasks

    style S2_Ingestion fill:#fff4e1
    style S2_Indexing fill:#ffe1f5
    style S2_Search fill:#e1f5ff
    style S3_Search fill:#e1f5ff
```

The hexagonal layout turned these moves into adapter replacements and new driving adapters: the object-storage datalake implements `ingestion.BookStore` and `indexing.BookSource`, and the task runners call the same `IngestBook` and `IndexBook` the HTTP handlers call. Discovery with readiness-based routing is done (`DECISIONS.md` #18); the replicated datamart is still pending (see `PLAN.md`).

## Key Architectural Decisions

### 1. Pull-Based Coordination Through a Shared Task List (replaces Stage 2's HTTP orchestration)

**Decision:** Workers pull ingest and index tasks from a MongoDB collection, with leases and fencing tokens; the Control Module only submits tasks and watches them (`DECISIONS.md` #16).

**Rationale:**
- No single point of failure in the Control Module: if it stops, the task list and the workers go on, and another `control` run can keep watching
- Workers on any node find, claim, finish and resume work by themselves, as the statement asks (§2.3)
- No new infrastructure: MongoDB is already required by search

**Trade-off:**
- MongoDB is now needed for coordination too, until the replica set makes it tolerate node loss
- Polling adds up to half a second of waiting per step

### 2. Shared Object Store for the Datalake

**Decision:** The datalake is one Garage S3 bucket; each book's body and header are written first and a completion marker with their SHA-256 last (`DECISIONS.md` #14).

**Rationale:**
- Any indexer on any node reads any book without copying files
- The marker is the single "complete" signal, and it lets every read detect a corrupted or partial book
- The folder adapter (`internal/datalake`) remains behind the same ports for tests and runs without Docker

**Trade-off:**
- One more piece of supporting infrastructure, a single-node bucket until it is replicated

### 3. Rebuild Serialized by a Lease in MongoDB

**Decision:** `POST /index/rebuild` first claims a lease document in the `locks` collection (renewed every 30 s, expiring 2 minutes after a crash). Updates that arrive during a rebuild are written by `mongodb.BookIndexer` to both the published version and the one being built, so nothing has to be replayed after the swap.

**Rationale:**
- The lease holds across every replica that shares the datamart, unlike an in-process mutex
- Updates are never blocked by a rebuild and never lost by its swap, whichever worker indexes them

**Trade-off:**
- A rebuild still runs in one worker; a crash of that worker abandons it until the lease expires

### 4. MongoDB as Datamart

**Decision:** Use MongoDB for inverted index and metadata storage.

**Rationale:**
- Flexible schema for book metadata
- Unique compound indexes for one posting per (term, book)
- Driver available for Go

**Trade-off:**
- One document per (term, book) costs more storage per posting than the Stage 2 embedded arrays, in exchange for no array rewrites and no 16 MB ceiling (Stage 3, `DECISIONS.md` #12)
- Each index version lives in its own collections behind a pointer document, so a rebuild publishes with one write instead of a collection rename

### 5. Concurrency Is Each Worker's Own

**Decision:** How many books a worker downloads or indexes at once is its own setting (`-workers`, `-max-concurrent-updates`), which is also the number of claim loops of its runner.

**Rationale:**
- Adding a worker on another node adds capacity without reconfiguring anything else
- The Control Module has no concurrency setting left to tune

**Trade-off:**
- The total concurrency of the cluster is the sum over its workers, so a fair comparison between designs must fix both the workers and their settings

### 6. Hexagonal Core with Explicit Ports

**Decision:** Each use case lives in a core package (`internal/ingestion`, `internal/indexing`, `internal/search`, `internal/tasks`, `internal/control`) that declares its own driving and driven ports; HTTP, MongoDB, S3, the filesystem and Gutenberg are adapters; `cmd/*` only wire them.

**Rationale:**
- Business rules (retries, backoff, leases, single-flight, query rules, coordination) are tested with in-memory fakes, without a server
- A technology change for Stage 3 is a new adapter, not a rewrite of a service
- The API split (one handler package per service) keeps each binary limited to the code it serves

**Trade-off:**
- More packages and small interfaces to navigate
- Some rules are deliberately left in an adapter for performance (decision 7)

### 7. AND Matching and Relevance Ranking Run Inside the MongoDB Aggregation

**Decision:** The search core decides what a query *means* (terms, filters, page) and passes it through the `search.Index` port. Its evaluation is pushed down into one server-side aggregation in `internal/mongodb/search_reader.go`: the AND intersection of the posting lists, the relevance score (sum of the terms' `tf`, ties broken by ascending `book_id`), the published-only visibility, the filters, the total count and the requested page. This is a deliberate performance choice, not a gap in the layering.

**Rationale:**
- One round trip per query, and only one page of metadata crosses the network. Ranking in Go would require streaming every posting of every query term to the Search replica on each request, and the posting list of a common term covers most of the corpus.
- Postings are intersected before the `$lookup` into `books`, so each extra term shrinks the join instead of growing it.
- The total and the page come from the same `$facet`, so they are always consistent with each other.

**Trade-off:**
- The matching and ranking rules live in the MongoDB adapter, so a second `search.Index` adapter would have to re-implement them. The rules are documented as the port's contract in [mongodb.md](mongodb.md#searchrequest-semantics) and pinned by the live tests in `internal/mongodb/search_reader_test.go` (ranking by `tf`, tie-break by book ID, every term required, summed frequencies, pending books withheld, filters).

### 8. Discovery Through Consul, Routing by Readiness Through consul-template and nginx

**Decision:** Workers register each role in Consul with an HTTP readiness check; consul-template renders the ready search instances into the nginx upstream of the gateway, the only public entry (`DECISIONS.md` #18).

**Rationale:**
- The statement's reference combination (§3.3), so every piece has documentation and a known failure behavior
- The rendered upstream file and the gateway's membership log lines are the "effective routing membership" the statement asks to record
- Readiness per role keeps a worker with several roles in the pools of the roles it can still serve

**Trade-off:**
- Two new pieces of support infrastructure (Consul agents and the gateway image)
- Consul servers need a majority, which bounds how many machines the chaos tests may stop unless the servers run outside the fault plan

## Thread Safety Summary

| Component | Where | Mechanism | Scope | Stage 3 status |
|-----------|-------|-----------|-------|----------------|
| Task claims | `internal/mongodb` (`TaskQueue`) | One atomic `findOneAndUpdate` per claim; lease and fencing token checked on every later write; server time `$$NOW` | Cross-node | Done (`DECISIONS.md` #16) |
| Datalake writes | `internal/objectstore` (`internal/datalake` without `-object-store`) | One whole object per part and a completion marker written last (folder: atomic rename) | Cross-node | Done (`DECISIONS.md` #14) |
| Ingestion downloads | `internal/ingestion` | Single-flight map + `sync.Mutex` in the process; buffered channel of download slots | Single process | Across nodes, the task claim prevents duplicates |
| Index updates | `internal/api/indexingapi`, `internal/tasks` | Buffered channel of update slots (HTTP); claim loops (tasks) | Single process | Scale with workers |
| Rebuild exclusivity | `internal/mongodb` | Lease document in `locks`, claimed by a conditional update or an insert on its unique `_id` | Cross-replica | Already cluster-wide |
| Updates during a rebuild | `internal/mongodb` (`BookIndexer`) | Writes to both the published and the building version | Cross-replica | Done (`DECISIONS.md` #12, #16) |
| MongoDB writes | `internal/mongodb` | Per-document atomic updates, idempotent upserts | Cross-process | Scale with replica set |
