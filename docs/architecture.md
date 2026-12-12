# Architecture

This document describes the architecture of Boogle Engine as delivered at the end of Stage 3. One
**common base** runs in every deployment: interchangeable workers, a shared task list, a shared book
store, discovery and readiness-based routing. On top of it, two **distributed designs** differ in where
the index lives, how an update reaches search and where a query is computed:

- **Design A — full local index copies** (`DECISIONS.md` #25): every search instance holds the whole
  index in memory, loaded from versioned snapshots that a `publish` task exports to the book store.
- **Design B — a partitioned index** (`DECISIONS.md` #3): the index lives only in MongoDB, sharded by
  term in two shards of three members, and every search reads it through the `mongos` of its computer.

The document has two levels:

- **System level**: the processes (workers with the ingestion, indexing and search roles, the Control
  Module, the gateway), the stores they share (Garage and MongoDB), how they talk to each other, and
  how each design places and serves the index.
- **Code level**: the hexagonal (ports and adapters) layout of the Go module, in which each use case
  lives in a core package that declares the interfaces it needs, every technology sits in an adapter
  behind one of them, and the two designs are two sets of adapters behind the same cores.

Each design has its own page with placement, durability, readiness and failure limits
([design_a.md](design_a.md), [design_b.md](design_b.md)); the measured comparison is in the report
([`docs/report/report.pdf`](report/report.pdf)) and in [`docs/analysis/`](analysis/).

## System Overview

The common base, as it runs in either design. Workers are one binary whose roles are configuration;
in the lab every worker computer runs one worker with the three roles.

```mermaid
graph TB
    subgraph "Front-End Boundary"
        Browser[Web browser or k6]
    end

    subgraph "Support infrastructure"
        Nginx["gateway: nginx + consul-template<br/>:7003, only public entry<br/>least_conn over ready instances"]
        Consul["Consul<br/>server + one agent per computer<br/>registry + readiness checks"]
    end

    subgraph "Workers (one binary, roles by -roles, any number, any computer)"
        Search["search role<br/>Design A: index in memory<br/>Design B: reads through mongos"]
        Ingestion["ingestion role<br/>pulls ingest tasks"]
        Indexing["indexing role<br/>pulls index tasks<br/>(Design A: and publish tasks)"]
    end

    Control["Control Module<br/>CLI tool, on demand<br/>submits and watches"]

    subgraph "Storage Layer"
        Datalake["Garage bucket boogle-datalake<br/>books + markers<br/>(Design A: index snapshots)"]
        Datamart[("MongoDB<br/>replica set of 3 (Design B: 2 shards of 3)<br/>tasks + index + catalogue")]
    end

    subgraph "Outside the cluster"
        Mirror["book mirror<br/>(load generator computer)"]
    end

    Browser -->|GET /search<br/>GET /books/:id<br/>GET /search/filters| Nginx
    Nginx -->|X-Request-ID| Search
    Search -.->|register role,<br/>LAN IP:port| Consul
    Ingestion -.->|register| Consul
    Indexing -.->|register| Consul
    Consul -.->|GET /health/ready/role<br/>every 2 s| Search
    Consul -.->|passing search instances| Nginx

    Control -->|Submit ingest tasks,<br/>read their progress| Datamart

    Ingestion -->|Claim / renew / complete<br/>ingest tasks; submit index task| Datamart
    Ingestion -->|HTTP GET| Mirror
    Ingestion -->|Put body, header,<br/>then marker| Datalake

    Indexing -->|Claim / renew / complete<br/>index tasks| Datamart
    Indexing -->|Read, checked<br/>against the marker| Datalake
    Indexing -->|Write postings + catalogue| Datamart

    Search -->|"Design A: download snapshots"| Datalake
    Search -->|"Design A: snapshot pointer<br/>Design B: every query"| Datamart

    style Search fill:#e1f5ff
    style Ingestion fill:#fff4e1
    style Indexing fill:#ffe1f5
    style Control fill:#f0f0f0
```

The workers find their work themselves: the ingestion and indexing roles pull tasks from the `tasks`
collection of the datamart (`DECISIONS.md` #16). Clients find the search instances through the gateway,
which routes only to the instances whose readiness check passes in Consul (`DECISIONS.md` #18,
[discovery.md](discovery.md)). The Control Module never calls a worker to do work; it writes ingest tasks
and waits until each book is indexed or failed. Every role keeps its HTTP API for manual, one-off
requests, on the worker's own port.

### Physical deployment

Five lab computers form the cluster and a sixth generates the load (`DECISIONS.md` #20, #22, #26):

| Computer | Runs in both designs | Adds in Design A | Adds in Design B |
|---|---|---|---|
| `pc-1427` (infra) | gateway, Consul server, Garage | member of the replica set `boogle` (preferred primary) | `mongos`, member of `boogle` (preferred primary), member of `boogle-rs1`, config server |
| `pc-1424`, `pc-1423` | worker (ingest, index, search), Consul agent | member of `boogle` | `mongos`, member of `boogle`, config server |
| `pc-1415`, `pc-1416` | worker (ingest, index, search), Consul agent | — | `mongos`, member of `boogle-rs1` (`pc-1415` preferred primary) |
| `pc-1426` (load generator) | k6, book mirror, Consul agent, Control Module, sampler; never fault-injected | — | — |

Every computer runs `scripts/node.sh` with the same cluster file (`deploy/cluster/lab.hosts` for A,
`lab-b.hosts` for B). The file names each computer's LAN IP, kind, roles and MongoDB options, and its
`DESIGN=a|b` line layers the design's files (`deploy/design-a/`, `deploy/design-b/`) on top of the common
compose files (`deploy/compose.*.yml`). Every service advertises the host's LAN IP and published port,
never a container address.

## The Two Distributed Designs

Both designs share the worker binary, the task list, Garage for the books, Consul and the gateway, the
corpus and the tokenizer. What differs:

| | Design A: full local copies | Design B: partitioned index |
|---|---|---|
| **Index placement** | whole, in the memory of every search instance; authoritative copy in MongoDB | only in MongoDB, split by term at `lentement`: lower half on shard `boogle`, upper half on `boogle-rs1` |
| **Update propagation** | indexers write MongoDB; a `publish` task exports a versioned snapshot to Garage and moves a pointer; every instance downloads, verifies and swaps it | indexers write each posting through `mongos` to the shard of its term; the catalogue entry is written `published` last |
| **Where a query is computed** | inside the search process, on a local map, with no network | in MongoDB: each targeted shard matches and groups partially, the primary shard merges and joins the catalogue |
| **When a search sees an update** | once the instance has loaded a snapshot that includes it (answers carry `X-Index-Version`) | once the catalogue entry is majority-committed (`readConcern: majority`) |
| **Search readiness** | a verified snapshot is loaded, and no newer one failed to load for its own reason for T = 2 min | the local `mongos` answers and both shards can be read |
| **Data replicas of the index** | 3 in MongoDB, 1 snapshot in Garage, 1 in each search instance | 2 partitions × 3 members |
| **Declared failure limit** | up to 3 of the 5 computers (never `pc-1427`, at most one of `pc-1424`/`pc-1423`) | up to 2 (never `pc-1427`, at most one of each pair `pc-1424`/`pc-1423` and `pc-1415`/`pc-1416`) |
| **Measured (4 workers)** | 33,781 searches/s within p95 ≤ 500 ms; freshness 44–57 s | 206 searches/s; freshness 1–4 ms |

### Design A: snapshots published to every search instance

```mermaid
flowchart LR
    subgraph pc1427["pc-1427 (infra, data)"]
        GW[gateway<br/>nginx + consul-template]
        CS[Consul server]
        G[(Garage<br/>books + snapshots)]
        M1[(MongoDB<br/>primary)]
    end
    subgraph pc1424["pc-1424 (worker, data)"]
        W1[worker<br/>index in memory]
        M2[(MongoDB<br/>secondary)]
    end
    subgraph pc1423["pc-1423 (worker, data)"]
        W2[worker<br/>index in memory]
        M3[(MongoDB<br/>secondary)]
    end
    subgraph pc1415["pc-1415 (worker)"]
        W3[worker<br/>index in memory]
    end
    subgraph pc1416["pc-1416 (worker)"]
        W4[worker<br/>index in memory]
    end
    GW -->|/search| W1 & W2 & W3 & W4
    W1 & W2 & W3 & W4 -->|tasks, postings, pointer| M1
    W1 & W2 & W3 & W4 -->|books, snapshots| G
    M1 -. replication .- M2 & M3
```

How a new book reaches every search instance:

```mermaid
sequenceDiagram
    participant X as indexing worker
    participant S as scheduler (every indexing worker)
    participant T as task list (MongoDB)
    participant P as publishing worker
    participant D as datamart (MongoDB)
    participant G as Garage
    participant F as follower (every search instance)

    X->>D: postings + catalogue (published)
    X->>T: index:<id> done
    loop every 2 s, MongoDB clock
        S->>T: index tasks done since the export began?
    end
    S->>T: submit publish:<n+1> (X = 10 s after the last, or T_max = 2 min after the first)
    P->>T: claim publish:<n+1> (one task: every worker submits the same ID)
    P->>D: export the published version in one snapshot session
    P->>G: put index/snapshots/<n+1>.snapshot, read it back, check SHA-256
    P->>D: advance the pointer index_snapshots from n to n+1 (conditional write)
    loop every 2 s
        F->>D: read the pointer
    end
    F->>G: download snapshot n+1 into memory
    F->>F: check size + SHA-256, build the index, swap it in at once
    Note over F: answers carry X-Index-Version: n+1
```

- **Publication** is a task like any other (`tasks.KindPublish`), so it inherits claiming, leases,
  fencing and retries. The scheduler has no leader: every indexing worker applies the rule and submits
  the same task ID, and the task list keeps one.
- **The pointer moves last**, after the snapshot is uploaded and read back, and only from the sequence
  the publisher started from, so a slower publisher can never move it backwards.
- **A request keeps its version**: `memindex.Live` swaps an atomic pointer, and a request pinned at its
  start answers from the version it began with, even across a swap.
- **Readiness** follows the index state: a new instance is not ready until it has loaded the published
  snapshot. Failures every instance shares (MongoDB or Garage unreachable, a bad checksum) keep it ready
  with the version it holds, so they never empty the routing pool; its own failure to load a newer
  snapshot for more than T = 2 min makes it unready.
- **Searching needs no MongoDB**: with the replica set down, search keeps answering from the last
  snapshot while ingestion and indexing wait.

### Design B: a partitioned index read through `mongos`

```mermaid
flowchart LR
    subgraph pc1427["pc-1427 (infra, data, rs1)"]
        GW[gateway<br/>nginx + consul-template]
        CS[Consul server]
        G[(Garage<br/>books)]
        R0[mongos]
        A1[(boogle<br/>primary)]
        B1[(boogle-rs1)]
        C1[(config)]
    end
    subgraph pc1424["pc-1424 (worker, data)"]
        W1[worker] --> R1[mongos]
        A2[(boogle)]
        C2[(config)]
    end
    subgraph pc1423["pc-1423 (worker, data)"]
        W2[worker] --> R2[mongos]
        A3[(boogle)]
        C3[(config)]
    end
    subgraph pc1415["pc-1415 (worker, rs1)"]
        W3[worker] --> R3[mongos]
        B2[(boogle-rs1<br/>primary)]
    end
    subgraph pc1416["pc-1416 (worker, rs1)"]
        W4[worker] --> R4[mongos]
        B3[(boogle-rs1)]
    end
    GW -->|/search| W1 & W2 & W3 & W4
    R1 & R2 & R3 & R4 -->|terms before lentement,<br/>tasks, catalogue| A1
    R1 & R2 & R3 & R4 -->|terms from lentement| B2
    A1 -. replication .- A2 & A3
    B2 -. replication .- B1 & B3
```

How a query reaches its data:

```mermaid
sequenceDiagram
    participant Q as search worker
    participant R as mongos (same computer)
    participant L as shard boogle (lower terms)
    participant U as shard boogle-rs1 (upper terms)

    Q->>R: aggregate on postings_vN: $match term in [terms], group by book, ...
    R->>R: compare the terms with the chunk ranges
    alt terms only on one shard
        R->>L: whole pipeline (or to U)
    else terms on both shards
        R->>L: $match + partial $group
        R->>U: $match + partial $group
        U-->>L: partial groups
    end
    L->>L: merge, keep books with every term, $lookup books_vN, filters, count, page
    L-->>R: one page + total
    R-->>Q: one page + total
```

- **The shard key** is `{term: 1}` by range; a hashed key would not allow the unique index
  `{term, book_id}`. Each new `postings_v<n>` is sharded when it is created, with zones that pin
  `MinKey`→`lentement` to `boogle` and `lentement`→`MaxKey` to `boogle-rs1`, so every chunk starts on
  its shard and **no data ever moves**: the balancer is off, by design, and rebalancing is not measured.
- **The merge always ends on `boogle`**: the catalogue `books_v<n>` lives unsharded on the primary
  shard, so every search that returns books involves its primary on `pc-1427`, even when its terms are
  all in the upper half. That primary is what saturated in the experiments.
- **Writes** go through the indexer's own `mongos` with `w: majority`; one book usually writes to both
  shards, with no cross-shard transaction: the catalogue entry is written `published` last, and until
  then the `$lookup` drops the book, so a search never sees it half indexed.
- **Readiness** reads one posting without a filter, so the read reaches both shards: an instance is ready
  only while both halves can be read, and never returns partial results silently. A shard that cannot be
  read takes every instance out of the pool at once; a shard without a primary but with a readable member
  keeps them ready (`readPreference=primaryPreferred`).

### What each design still depends on

Even with every application service replicated, both designs depend on `pc-1427` (the gateway, the only
public entry; the Consul server; Garage, one node with one copy), which is outside both declared failure
limits. Design A needs a MongoDB majority only to ingest and index; Design B needs a readable member of
each shard to search, a majority of each shard to index its terms, and the config servers' majority to
shard a new index version. The full lists, with the limit tests, are in [design_a.md](design_a.md) and
[design_b.md](design_b.md#what-the-cluster-still-depends-on).

## Code Structure: Hexagonal Layout

Every process is built from the same three kinds of package:

- **Core** packages hold the domain model and the use cases. They declare, as Go interfaces, both the operations they offer (*driving ports*) and the operations they need from the outside world (*driven ports*). They import no HTTP, MongoDB or filesystem code.
- **Adapters** connect a core to a technology. *Driving adapters* (the HTTP handlers, the task runners, the background loops, the command line) call a core through its driving ports; *driven adapters* (MongoDB, the object store, the in-memory index, Consul, the Gutenberg client, the HTTP clients of the Control Module) implement its driven ports.
- **Composition roots** (`cmd/*`) read the configuration, construct the adapters, inject them into the core constructors and serve. They contain no business rules, and they are where a design is chosen.

### Packages by layer

| Layer | Package | Responsibility |
|---|---|---|
| Core: domain | `internal/models` | Domain types (`BookID`, `Book`, `StoredBook`, `BookMetadata`, `IndexBookInput`, `IngestionResult`, `FilterValues`) and the cross-boundary errors (`ErrBookNotFound`, `ErrBookUnavailable`, `ErrTransient`, `ErrPermanent`). No struct tags, no imports outside the standard library. |
| Core: domain | `internal/indexer` | Tokenizer (`Tokenize`, `Normalize`, `ProcessText`) and metadata parser (`ExtractMetadata`), shared by indexing and search so a query term is normalized exactly like an indexed term. |
| Core: use case | `internal/ingestion` | `ingestion.Service`: one shared download per book inside the process (single-flight), bounded download slots, a per-ingestion budget, retries of transient failures, and the already-stored check that answers `available` without downloading. `IngestBook` is the handler of ingest tasks. |
| Core: use case | `internal/indexing` | `indexing.Service`: index one book (the handler of index tasks), rebuild the whole index under a cross-replica lease, report index statistics. Owns `ErrRebuildInProgress`, `IndexStats`, `RebuildReport`. |
| Core: use case | `internal/search` | `search.Service`: query parsing into at most 10 distinct terms, paging and year rules, filter normalization, and the empty-terms short-circuit. `search.CatalogService`: one published book and the `GET /search/filters` values. **The same core serves both designs**; only the adapter behind its `Index` and `CatalogStore` ports changes. |
| Core: use case | `internal/tasks` | The shared task list: `Task`, its kinds (`ingest`, `index`, and Design A's `publish`), its states and the per-book `Pipeline`, the `Queue` port, and `Runner`, the loops that claim tasks of one kind, keep their lease, run the handler, chain the index task after a done ingest task, and settle the result (done, retried with growing backoff, or failed). |
| Core: use case | `internal/indexpublisher` | Design A (`DECISIONS.md` #25). `Publisher`: the handler of `publish` tasks (export, upload, read back, advance the pointer). `Scheduler`: the publication rule (quiet time X, maximum wait T_max) that submits the next `publish` task. `Follower`: keeps a search instance on the published snapshot and decides its readiness (lag T). |
| Core: use case | `internal/discovery` | `Announcer`: registers a worker's role instances, keeps them registered and removes them on shutdown, behind the `Registry` port. |
| Core: use case | `internal/control` | `Coordinator` (submit ingest tasks and wait for every book to settle), `Verifier` (`-verify`), `Discoverer` (`-discover`), and the freshness probe, query check and integrity reconciliation of the experiments. |
| Core: use case | `internal/corpus`, `internal/oracle` | The fixed corpus (selection, manifest, checksums) and the expected answers computed from the mirror, not from the cluster (`DECISIONS.md` #7, #23), including the split term of Design B. |
| Driving adapter | `internal/api` | Shared HTTP kit used by the three APIs: `ErrorResponse`, `WriteJSON`, `ParseBookIDPath`, `WriteInvalidBookID`, `InternalErrorCode`, `InvalidBookIDCode`, `BookNotFoundCode`. Test helpers live in `internal/api/apitest`. |
| Driving adapter | `internal/api/ingestionapi` | Ingestion API handlers (`POST /ingest/{book_id}`, `GET /ingest/status/{book_id}`, `GET /ingest/list`) and their response types. |
| Driving adapter | `internal/api/indexingapi` | Indexing API handlers (`POST /index/update/{book_id}`, `POST /index/rebuild`, `GET /index/status`), including the slot queue that bounds concurrent updates. |
| Driving adapter | `internal/api/searchapi` | Search API handlers (`GET /search`, `GET /books/{book_id}`, `GET /search/filters`) and the CORS policy; only this API is browser-facing. |
| Driving adapter | `internal/health` | The readiness endpoints (`/health/live`, `/health/ready/{role}`): runs each role's checks within their budget and reports each one. |
| Driving adapter | `cmd/control` (flags) | Turns command-line flags into calls to the control use cases. |
| Driven adapter | `internal/crawler` | `GutenbergClient` (implements `ingestion.BookFetcher`) and the header/body splitter; in the lab it downloads from the book mirror. |
| Driven adapter | `internal/datalake` | Batch folder layout, atomic file writes, listing of complete books (implements `ingestion.BookStore` and `indexing.BookSource`); used by tests and runs without Docker. |
| Driven adapter | `internal/objectstore` | The shared book store of the cluster: one S3 bucket (Garage, `DECISIONS.md` #14) holding each book as body, header and a completion marker with their SHA-256, written last; every read is checked against the marker (implements the same two ports). For Design A it also stores the snapshots (`PutSnapshot`, `OpenSnapshot`, `DeleteSnapshot`: `indexpublisher.SnapshotStore`). |
| Driven adapter | `internal/mongodb` | Datamart: connection, schema and indexes, write path, rebuild and rebuild lease, readers and the search aggregation (driven ports of `indexing` and `search`), and `TaskQueue`, the `tasks` collection (implements `tasks.Queue` and the ports of `control`). For Design A: `SnapshotPointer` (`index_snapshots`, the pointer and MongoDB's clock) and `DatamartReader.ExportPublishedSnapshot`. For Design B: `postings_sharding.go`, which shards every new `postings_v<n>` by term with its zones when `MONGO_POSTINGS_SPLIT_TERM` is set. |
| Driven adapter | `internal/memindex` | Design A's index in memory: `Snapshot`, its gob + gzip file with a format version, `Index` (search and catalog answered from one snapshot, with the same results as the datamart) and `Live`, the version every request answers from, swapped atomically (implements `search.Index`, `search.CatalogStore` and `indexpublisher.VersionTarget`). |
| Driven adapter | `internal/consul` | `Agent`, the HTTP client of the computer's Consul agent: registers an instance with its readiness check (implements `discovery.Registry`). |
| Driven adapter | `internal/control/httpclient` | `IngestionClient` (the datalake listing, for `-discover`) and `SearchClient` (one published book, for `-verify`), with their wire types. |
| Driven adapter | `internal/bookmirror` | The on-disk book mirror and its HTTP server, run on the load generator. |
| Cross-cutting | `internal/logctx` | Task and request IDs carried in the `context` onto every log line (`DECISIONS.md` #19). |
| Tooling | `internal/runreport`, `cmd/runreport` | Parse the k6, control, fault, gateway and sampler outputs of one experiment block into its `timeline.csv`, `summary.md` and `resources.csv` (`DECISIONS.md` #28). |
| Composition root | `cmd/worker`, `cmd/control`, `cmd/corpus` | Configuration, wiring, HTTP server, task runners, background loops, graceful shutdown. `cmd/worker` mounts the routes of the roles named by `-roles` (`ingestion`, `indexing`, `search`) on one server, routes of other roles answering `404`, starts one task runner for each of its ingestion and indexing roles, and picks the search adapter of the design with `-search-index`. |

### Ports and the adapters that implement them

```mermaid
graph LR
    subgraph Driving["Driving adapters"]
        IngAPI["api/ingestionapi"]
        IdxAPI["api/indexingapi"]
        SrcAPI["api/searchapi"]
        Runners["tasks.Runner<br/>(ingest, index, publish)"]
        Loops["background loops<br/>(Scheduler, Follower, Announcer)"]
        CLI["cmd/control<br/>flags"]
    end

    subgraph Core["Core"]
        Ing["ingestion.Service"]
        Idx["indexing.Service"]
        Src["search.Service<br/>search.CatalogService"]
        Pub["indexpublisher:<br/>Publisher, Scheduler, Follower"]
        Disc["discovery.Announcer"]
        Ctl["control: Coordinator,<br/>Verifier, Discoverer"]
    end

    subgraph Driven["Driven adapters"]
        Crawler["crawler.GutenbergClient"]
        Lake["objectstore.Store<br/>datalake.Datalake"]
        Mongo["mongodb: BookIndexer, RebuildLocker,<br/>DatamartReader, SearchIndex"]
        Pointer["mongodb.SnapshotPointer"]
        Mem["memindex.Live<br/>(Design A)"]
        Tasks["mongodb.TaskQueue"]
        Agent["consul.Agent"]
        HTTPC["control/httpclient:<br/>IngestionClient, SearchClient"]
    end

    IngAPI -->|BookIngester, DatalakeReader| Ing
    IdxAPI -->|BookIndex| Idx
    SrcAPI -->|Searcher, BookCatalog| Src
    Runners -->|Handler: IngestBook| Ing
    Runners -->|Handler: IndexBook| Idx
    Runners -->|Handler: PublishTask| Pub
    Runners -->|Queue| Tasks
    Loops --> Pub
    Loops --> Disc
    CLI --> Ctl

    Ing -->|BookFetcher| Crawler
    Ing -->|BookStore| Lake
    Idx -->|BookSource| Lake
    Idx -->|IndexWriter, RebuildLocker, IndexMetrics| Mongo
    Src -->|"Index, CatalogStore (Design B)"| Mongo
    Src -->|"Index, CatalogStore (Design A)"| Mem
    Pub -->|Exporter| Mongo
    Pub -->|Pointer, Clock| Pointer
    Pub -->|SnapshotStore| Lake
    Pub -->|VersionTarget| Mem
    Pub -->|PublishQueue, IndexActivity| Tasks
    Disc -->|Registry| Agent
    Ctl -->|TaskBoard, IndexedBookLister| Tasks
    Ctl -->|SearchService, DatalakeBookLister| HTTPC

    style Ing fill:#fff4e1
    style Idx fill:#ffe1f5
    style Src fill:#e1f5ff
    style Pub fill:#e1f5ff
    style Ctl fill:#f0f0f0
```

Arrows show the direction of calls, labelled with the port used; every core also uses the shared domain packages `internal/models` and `internal/indexer`. Source-code dependencies all point **into** the core: a driving adapter imports the core to call it, and a driven adapter imports the core to implement its interfaces. No core package imports an adapter.

| Core | Driving ports (offered) | Driven ports (required) | Implemented by |
|---|---|---|---|
| `ingestion` | `BookIngester` (`Ingest`), `DatalakeReader` (`Locate`, `ListBookIDs`), `IngestBook` as a `tasks.Handler` | `BookFetcher` | `crawler.GutenbergClient` |
| | | `BookStore` | `objectstore.Store` (shared bucket) or `datalake.Datalake` (local folder) |
| `indexing` | `BookIndex` (`IndexBook`, `Rebuild`, `Stats`); `IndexBook` is also a `tasks.Handler` | `BookSource` | `objectstore.Store` or `datalake.Datalake` |
| | | `IndexWriter` (with the `NextBook` stream) | `mongodb.BookIndexer` (in Design B, through `mongos`) |
| | | `RebuildLocker` / `RebuildLease` | `mongodb.RebuildLocker` (lease in the `locks` collection) |
| | | `IndexMetrics` | `mongodb.DatamartReader` |
| `search` | `Searcher` (`Search`), `BookCatalog` (`PublishedBook`, `FilterOptions`) | `Index` | Design B: `mongodb.SearchIndex` (through `mongos`); Design A: `memindex.Live` |
| | | `CatalogStore` | Design B: `mongodb.DatamartReader`; Design A: `memindex.Live` |
| `indexpublisher` | `Publisher.PublishTask` as a `tasks.Handler`; `Scheduler.Run`; `Follower.Run`, `Follower.Readiness` | `Exporter` | `mongodb.DatamartReader` |
| | | `SnapshotStore` / `SnapshotReader` | `objectstore.Store` |
| | | `Pointer` / `PointerReader`, `Clock` | `mongodb.SnapshotPointer` |
| | | `VersionTarget` | `memindex.Live` |
| | | `PublishQueue`, `IndexActivity`, `IndexVersions` | `mongodb.TaskQueue`, `mongodb.Client` |
| `tasks` | `Runner.Run` | `Queue` (`Submit`, `Claim`, `Renew`, `Complete`, `Retry`, `Fail`), `Handler` | `mongodb.TaskQueue`; the handlers above |
| `discovery` | `Announcer.Run`, `Announcer.Leave` | `Registry` (`Register`, `Registered`, `Deregister`) | `consul.Agent` |
| `control` | none: `cmd/control` calls the use-case types directly | `TaskBoard` (`Submit`, `Pipelines`), `IndexedBookLister` | `mongodb.TaskQueue` |
| | | `DatalakeBookLister` | `httpclient.IngestionClient` |
| | | `SearchService` | `httpclient.SearchClient` |

### How the two designs plug into the same cores

The designs are a choice of adapters and of deployment, made at wiring time; no core knows which
design it runs in (`CLAUDE.md` §2.4, open/closed principle):

- **Search.** `cmd/worker/search.go` builds the search source from `-search-index`: `datamart` wires
  `mongodb.SearchIndex` and `mongodb.DatamartReader` with the `datamart` and `published_index` checks;
  `snapshots` wires `memindex.Live`, fed by an `indexpublisher.Follower`, with the `index_snapshot`
  check. Both go into the same `search.NewService` and `search.NewCatalogService`.
- **Publication.** With `-publish-quiet` and `-object-store`, `cmd/worker/publish.go` adds the
  `publish` task runner and the scheduler to the indexing role. Design B leaves them off
  (`PUBLISH_QUIET=0s`).
- **Partitioning.** Design B adds no adapter: the datamart adapter talks to the `mongos` of its computer
  (`MONGO_URI` with `readPreference=primaryPreferred`), and `postings_sharding.go` shards each new
  postings version when the split term is configured. Its search and catalogue code are the ones a
  single replica set uses.
- **Substitutability (Liskov).** `memindex.Index` gives the same answers as the datamart for the same
  index version (`TestExportedSnapshotAnswersLikeTheDatamart` in `internal/mongodb`), and staleness is
  not hidden: every Design A answer names its snapshot (`X-Index-Version`) and the readiness of each
  design reports what it serves. In the lab, both designs returned 29 of 29 expected answers for the
  same logical index state.

The deployment side follows the same split: `deploy/design-a/design.env` sets `SEARCH_INDEX=snapshots`
and the publication rule; `deploy/design-b/` adds the shard and config server members, a `mongos` per
computer and `MONGO_SHARDED=yes`; the common compose files stay the same.

### Rules the layout enforces

- **Ports belong to the core that consumes them.** Every interface outside test files is declared in a core package; the only exception is the unexported test seam `mongodb.booksSearcher`.
- **Adapters prove their ports at compile time.** Each driven adapter has a small `ports.go` (in `mongodb`: `indexing_ports.go`, `task_ports.go`, ...; in `memindex`: the assertions of `Live`) with assertions such as `var _ tasks.Queue = TaskQueue{}` and `var _ search.Index = (*Live)(nil)`, so a change to a port breaks the adapter's build instead of failing at run time.
- **Core constructors reject missing ports.** `indexing.NewService` and `ingestion.NewService` return `ErrMissingPort`, `search.NewService` and `search.NewCatalogService` return `ErrMissingIndex` and `ErrMissingCatalogStore`, `tasks.NewRunner` returns `tasks.ErrMissingPort`, and the control constructors return `ErrMissingDependency`, so a wiring mistake fails at start-up.
- **Wire and storage shapes live in adapters.** `internal/models` and `internal/tasks` have no struct tags. The JSON response types are declared in the handler packages (`searchapi.SearchResponse`, `indexingapi.RebuildResponse`, ...), the stored BSON shapes in `mongodb` (`bookDocument`, `taskDocument`, `snapshotPointerDocument`), the snapshot file format in `memindex`, and the decoded answers of the internal APIs in `control/httpclient` (`BookList`).
- **Errors cross boundaries as core errors.** Adapters translate technology errors into the errors of `internal/models` or of the core they serve. For example, `mongodb.RebuildLocker` wraps the adapter-level `ErrRebuildLocked` into `indexing.ErrRebuildInProgress`, which `indexingapi` maps to `409`; `mongodb.TaskQueue` reports a write whose fencing token no longer matches as `tasks.ErrLeaseLost`; the Gutenberg client classifies HTTP failures as `ErrTransient` or `ErrBookUnavailable`, which decide between a retry and a failed task; `memindex` refuses a snapshot file of another format with `ErrUnsupportedFormat`.
- **The worker serves only what its roles name.** `cmd/worker` links the three handler packages, so any worker can take any role by configuration, but it mounts only the routes of its assigned roles; `cmd/control` links no handler package, and no binary links `apitest` or `testing`.

### Wiring: the composition roots

The roots are the only place where concrete adapters meet the core. `cmd/worker/main.go` reads the roles, opens the datamart (every role needs it: the task list, the index or the snapshot pointer), calls one mount function per role, starts the task runners and background loops and serves. The search role, from `cmd/worker/search.go`, Design B (`-search-index datamart`):

```go
reader := mongodb.NewDatamartReader(client)
checks := []health.Check{datamartCheck(client), publishedIndexCheck(client)}
return searchSource{index: mongodb.NewSearchIndex(reader), catalog: reader, checks: checks}, nil
```

Design A (`-search-index snapshots`):

```go
live := memindex.NewLive()
ports := indexpublisher.FollowerPorts{Pointer: mongodb.NewSnapshotPointer(client), Snapshots: opened.snapshots, Target: live}
follower, err := indexpublisher.NewFollower(ports, settings)
return searchSource{index: live, catalog: live, versions: live, loops: []backgroundLoop{follower},
    checks: []health.Check{{Name: "index_snapshot", Probe: follower.Readiness}}}, nil
```

Either source then goes into `search.NewService(source.index)` and `search.NewCatalogService(source.catalog)`. The indexing role, from `cmd/worker/indexing.go`:

```go
indexing.NewService(indexing.Ports{
    Source:  lake,                            // objectstore.Store, or datalake.Datalake without -object-store
    Writer:  mongodb.NewBookIndexer(client),
    Locker:  mongodb.NewRebuildLocker(client),
    Metrics: mongodb.NewDatamartReader(client),
})
```

The same `indexing.Service` backs the HTTP handler and a `tasks.Runner` of kind `index` whose handler is `service.IndexBook`. In Design A, `cmd/worker/publish.go` adds an `indexpublisher.Publisher` (exporter `mongodb.DatamartReader`, store `objectstore.Store`, pointer and clock `mongodb.SnapshotPointer`) as the handler of a `publish` runner, and an `indexpublisher.Scheduler` with the rule `{Quiet: X, MaxWait: T_max}`. The ingestion role (`cmd/worker/ingestion.go`) builds `ingestion.NewService(ingestion.Ports{Fetcher: fetcher, Store: lake}, retry, limits)` with a `crawler.GutenbergClient` and the datalake (`cmd/worker/datalake.go` opens `objectstore.Store` when `-object-store` is set and `datalake.Datalake` otherwise), hands it to `ingestionapi.NewIngestionHandler`, and to a `tasks.Runner` of kind `ingest` whose handler is `service.IngestBook`. All runners use `mongodb.NewTaskQueue(client)` with the worker's `-node` as the task owner (`cmd/worker/tasks.go`), and `cmd/worker/discovery.go` registers one instance per role through `discovery.Announcer` and `consul.Agent`. `cmd/control` connects to the datamart, builds `mongodb.TaskQueue` and the two `httpclient` clients, and passes them to the control use cases.

### Testing by layer

- **Cores** are tested with in-memory fakes of their driven ports (`internal/*/service_test.go`, `internal/tasks/runner_test.go`, `internal/control/*_test.go`, `internal/indexpublisher/*_test.go`), so retry, backoff, lease loss, chaining, single-flight, the publication rule, the follower's readiness and coordination rules run without a network or a database.
- **Driving adapters** test the HTTP contract (status codes, error bodies, CORS), either against the real core with a fake driven port behind it (`searchapi/stub_index_test.go` implements `search.Index`) or against a fake driving port. Shared assertions live in `internal/api/apitest`.
- **Driven adapters** are tested against the real technology: `internal/mongodb` (including the claim, fencing and takeover rules of `TaskQueue`, the snapshot export and pointer, and the sharding commands) against a live MongoDB and `internal/objectstore` against a live Garage (both skip when none is reachable), `control/httpclient` against `httptest` servers, `datalake` against temporary directories, and `memindex` (ranking, filters, paging, the file format and the atomic swap) in memory.
- **The whole system** is checked by `scripts/e2e_*.sh` and `scripts/api_validation.sh` on one computer, and by `control -check-queries` against the expected answers on the cluster, in both designs.

## Data Flow: Ingestion to Search

The life of a book is the same in both designs until it is indexed; what happens next, and how a
search reaches the index, is each design's own.

```mermaid
sequenceDiagram
    participant User
    participant Control
    participant Tasks as MongoDB tasks
    participant Ingestion as ingestion worker
    participant Mirror as book mirror
    participant Datalake as Garage datalake
    participant Indexing as indexing worker
    participant Index as MongoDB index
    participant Search as search worker

    User->>Control: Run with -ids 1342,84
    Control->>Tasks: Submit ingest:1342, ingest:84 (pending)

    Ingestion->>Tasks: Claim the oldest pending ingest task<br/>(owner, token+1, lease 30 s)
    Ingestion->>Mirror: HTTP GET the book
    Mirror-->>Ingestion: Plain-text book
    Ingestion->>Datalake: Put body, header,<br/>then marker complete/1342
    Ingestion->>Tasks: Submit index:1342, then complete ingest:1342 (token checked)

    Indexing->>Tasks: Claim index:1342
    Indexing->>Datalake: Read header and body,<br/>check them against the marker
    Indexing->>Indexing: Extract metadata<br/>Tokenize body
    Indexing->>Index: pending, drop old postings,<br/>upsert postings (Design B: to the shard of each term), published
    Indexing->>Tasks: Complete index:1342 (token checked)

    loop every second
        Control->>Tasks: Read the steps of 1342 and 84
    end
    Control-->>User: run finished indexed=2 ...

    alt Design A
        Note over Indexing,Search: publish task: snapshot to Garage, pointer moved,<br/>every search instance loads it (see Design A above)
        User->>Search: GET /search?q=adventure
        Search->>Search: Parse q, search the snapshot in memory
        Search-->>User: 200 OK, X-Index-Version: n
    else Design B
        User->>Search: GET /search?q=adventure
        Search->>Search: Parse q into terms (search core)
        Search->>Index: one aggregation through mongos on postings_vN:<br/>AND match, score, filters, count, page
        Index-->>Search: Total + one page of books
        Search-->>User: 200 OK
    end
```

## Coordination: the Shared Task List

The end-to-end model (support infrastructure versus application workers, the life of a book, and what happens when each piece fails) is in [coordination.md](coordination.md); this section specifies the task list itself. It is the same in both designs; in Design B it lives unsharded on the shard `boogle` and is reached through `mongos`.

```mermaid
stateDiagram-v2
    [*] --> pending: Control submits ingest:<id><br/>(a done ingest task submits index:<id>;<br/>the Design A scheduler submits publish:<n>)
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

- **Finding and claiming work.** Each ingestion or indexing role runs as many claim loops as it has slots (`-workers` and `-max-concurrent-updates`); in Design A the indexing role also runs one `publish` loop. A loop claims with one atomic `findOneAndUpdate`: the oldest `pending` task of its kind whose `not_before` has passed, or a `claimed` one whose `lease_until` has passed. All times are the MongoDB server's (`$$NOW`), never a worker's clock. A loop with nothing to claim looks again after 500 ms.
- **Fencing.** Renewing, completing, retrying or failing a task matches its `_id`, `state: claimed` and the `token` it was claimed with. A worker that lost its lease gets `tasks.ErrLeaseLost`, stops the work and discards the result; the new owner repeats it, which is safe because every write is idempotent.
- **Cluster-wide single-flight.** Because claiming is atomic, one book is downloaded by one worker at a time across all nodes, and one snapshot sequence is published by one worker. The in-process single-flight of `ingestion.Service` remains for manual `POST /ingest` requests.
- **Ready before indexing.** The ingest task submits `index:<id>` only after the store's completion marker is written, and before it marks itself done, so an indexer never gets an incomplete book and a crash between the two steps only repeats the (idempotent) ingestion.
- **Node-by-task matrix.** A done task keeps its `owner` (the worker's `-node`), `token`, `attempts` and its claim and completion times, and every log line written while the task runs carries `node`, `task_id`, `book_id` (or `snapshot_sequence`), `token` and `attempt` (see [Tracing](#tracing-ids-on-every-log-line)). `scripts/node_task_matrix.sh` counts them per worker from the logs of a run.

## Discovery and Readiness

Every worker registers each of its roles in the Consul agent of its machine as `boogle-<role>-<node>`, with the address other machines reach it at (`-advertise`: the host's LAN IP and published port in the lab). Consul calls the role's `GET /health/ready/<role>` every 2 s, with a 1 s timeout and an 800 ms budget inside the worker. Readiness means the role can do its job now:

| Role | Ready when |
|---|---|
| ingestion, indexing | the datamart (the task list) and the book store are usable |
| search, Design A | a verified snapshot is loaded and no newer published one failed to load for this instance's own reason for T = 2 min (`index_snapshot`) |
| search, Design B | the datamart answers through the computer's `mongos` and the published version can be read from both shards (`datamart`, `published_index`) |

The gateway's consul-template renders the passing `boogle-search` instances into the nginx upstream and reloads nginx on every change, so new, failed and recovered instances join and leave the routing pool without anyone editing a file. The full contract (public versus internal endpoints, timings, request IDs and the join/leave/recover trace of each design) is in [discovery.md](discovery.md).

## Tracing: IDs on Every Log Line

Every log line written on behalf of a unit of work names that work and the node that did it (`DECISIONS.md` #19), so a book or a request can be followed across machines with `grep` alone:

| Unit of work | Attributes | Attached by |
|---|---|---|
| Any line of a worker | `node`, `roles` | `cmd/worker` (default logger) |
| A task | `task_id`, `book_id` (or `snapshot_sequence` for `publish`), `token`, `attempt` | `tasks.Runner`, on the context it passes to the handler |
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
        subgraph Datalake["Garage bucket boogle-datalake (internal/objectstore), one node on pc-1427"]
            direction TB
            B1[books/1342/body.txt<br/>books/1342/header.txt]
            M1[complete/1342<br/>SHA-256 and size of both parts]
            S1["index/snapshots/n.snapshot<br/>(Design A: current + previous)"]
        end

        subgraph Datamart["MongoDB boogle database (internal/mongodb), w: majority"]
            direction TB
            Versions[index_versions collection<br/>_id: current<br/>Published and building version]
            Books[books_vN collection<br/>_id: book_id<br/>Metadata + status]
            InvertedIndex["postings_vN collection<br/>One document per term and book<br/>term, book_id, tf<br/>(Design B: sharded by term)"]
            Locks[locks collection<br/>_id: rebuild<br/>Rebuild lease]
            TaskList[tasks collection<br/>_id: ingest:id / index:id / publish:n<br/>state, owner, token, lease]
            Pointer["index_snapshots collection<br/>(Design A: the published snapshot)"]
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
    Indexing -->|"Design A: export, upload"| S1
    Indexing -->|"Design A: advance"| Pointer

    Control -->|Submit / read| TaskList

    Search -->|"Design B: read"| Books
    Search -->|"Design B: read"| InvertedIndex
    Search -->|"Design A: follow"| Pointer
    Search -->|"Design A: download"| S1

    style Datalake fill:#fff4e1
    style Datamart fill:#ffe1f5
```

Where each piece lives, by design:

| Collection or object | Design A | Design B |
|---|---|---|
| `tasks`, `locks`, `index_versions`, `books_vN` | replica set `boogle` (3 members) | shard `boogle`, unsharded (3 members) |
| `postings_vN` | replica set `boogle` | split at `lentement`: lower terms on `boogle`, upper terms on `boogle-rs1` (3 members each) |
| `index_snapshots` (pointer) | replica set `boogle` | not used |
| chunk ranges and zones | — | config server replica set `boogle-config` (3 members) |
| books and markers | Garage, 1 copy | Garage, 1 copy |
| snapshots | Garage, 1 copy, plus one in the memory of each search instance | not used |

Without `-object-store` (tests and runs without Docker) the datalake is the Stage 2 folder layout of `internal/datalake`: `batch_<from>_<to>/<id>/<id>_body.txt`, then `<id>_header.txt`, written atomically by temp file and rename. The schema, the index format and the search aggregation are specified in [mongodb.md](mongodb.md).

## Service Interaction and Thread Boundaries

```mermaid
graph TB
    subgraph "Worker process (roles ingestion, indexing)"
        direction TB
        W_Server[HTTP Server<br/>Goroutine per request]
        W_IngRunner[ingest runner<br/>-workers claim loops]
        W_IdxRunner[index runner<br/>-max-concurrent-updates claim loops]
        W_PubRunner["publish runner + scheduler<br/>(Design A, one loop each)"]
        W_IngCore[ingestion.Service<br/>single-flight per book<br/>download slots]
        W_IdxSlots[indexingapi<br/>update slots]
        W_IdxCore[indexing.Service<br/>rebuild flag]
    end

    subgraph "Worker process (role search)"
        direction TB
        S_Server[HTTP Server<br/>Goroutine per request]
        S_Core[search.Service<br/>stateless]
        S_Follower["Design A: Follower loop<br/>every 2 s, swaps memindex.Live"]
    end

    subgraph "Control Module process (on demand)"
        C_Coordinator[Coordinator<br/>submit, then poll every second]
    end

    subgraph "MongoDB"
        Mongo_Pool["Connection Pool<br/>maxPoolSize: 100 per client<br/>(Design B: to the local mongos)"]
    end

    W_Server --> W_IngCore
    W_Server --> W_IdxSlots
    W_IdxSlots --> W_IdxCore
    W_IngRunner --> W_IngCore
    W_IdxRunner --> W_IdxCore
    W_IngRunner -->|Claim, renew, settle| Mongo_Pool
    W_IdxRunner -->|Claim, renew, settle| Mongo_Pool
    W_PubRunner -->|Export, pointer, tasks| Mongo_Pool
    W_IdxCore -->|Write index / rebuild| Mongo_Pool
    S_Server --> S_Core
    S_Core -->|"Design B: one aggregation per query"| Mongo_Pool
    S_Core -->|"Design A: in memory"| S_Follower
    S_Follower -->|Read the pointer| Mongo_Pool
    C_Coordinator -->|Submit, read steps| Mongo_Pool

    style W_IngRunner fill:#fff4e1
    style W_IdxRunner fill:#ffe1f5
    style S_Server fill:#e1f5ff
    style C_Coordinator fill:#f0f0f0
```

In the lab each worker runs the three roles in one process, with 8 ingest claim loops, 8 index claim loops and `GOMAXPROCS` equal to the computer's 8 CPUs; it logs these numbers at start-up (`[WORKER] concurrency`). On `SIGTERM` a worker turns its readiness to `503 draining`, deregisters from Consul and waits 3 s for the gateway to drop it; its runners hand every running task back at once (`pending`, no backoff); it drains its in-flight requests, and only then closes the datamart connection.

## From Stage 2 to Stage 3

```mermaid
graph LR
    subgraph "Stage 2 (one host)"
        direction TB
        S2_Ingestion[Ingestion<br/>1 replica]
        S2_Indexing[Indexing<br/>1 replica]
        S2_Search[Search<br/>N replicas behind nginx, DNS-resolved]
        S2_Mongo[MongoDB<br/>1 instance]
        S2_FS[Shared Filesystem<br/>datalake/, control/]
        S2_Control[Control Module<br/>HTTP orchestrator]
    end

    subgraph "Stage 3 (five computers)"
        direction TB
        S3_Workers[Interchangeable workers<br/>roles by configuration]
        S3_Search[Search<br/>replicas on several computers<br/>Consul + gateway]
        S3_Mongo[(MongoDB<br/>replica set of 3)]
        S3_Object[Garage bucket]
        S3_Tasks[(tasks collection<br/>leases + fencing)]
        S3_A["Design A<br/>snapshots in every search instance"]
        S3_B["Design B<br/>index sharded by term"]
    end

    S2_Ingestion -.->|one worker binary, DECISIONS 13| S3_Workers
    S2_Indexing -.->|one worker binary, DECISIONS 13| S3_Workers
    S2_Search -.->|discovery + readiness, DECISIONS 18| S3_Search
    S2_Mongo -.->|replica set, DECISIONS 26| S3_Mongo
    S2_FS -.->|object store, DECISIONS 14| S3_Object
    S2_Control -.->|shared task list, DECISIONS 16| S3_Tasks
    S3_Mongo -.->|DECISIONS 25| S3_A
    S3_Mongo -.->|DECISIONS 3| S3_B

    style S2_Ingestion fill:#fff4e1
    style S2_Indexing fill:#ffe1f5
    style S2_Search fill:#e1f5ff
    style S3_Search fill:#e1f5ff
```

The hexagonal layout turned these moves into adapter replacements and new driving adapters: the object-storage datalake implements `ingestion.BookStore` and `indexing.BookSource`, the task runners call the same `IngestBook` and `IndexBook` the HTTP handlers call, the replica set and the sharded cluster are the same MongoDB adapter with another connection string, and Design A's in-memory index is a second implementation of the search core's ports.

## Key Architectural Decisions

### 1. Pull-Based Coordination Through a Shared Task List (replaces Stage 2's HTTP orchestration)

**Decision:** Workers pull ingest, index and (Design A) publish tasks from a MongoDB collection, with leases and fencing tokens; the Control Module only submits tasks and watches them (`DECISIONS.md` #16).

**Rationale:**
- No single point of failure in the Control Module: if it stops, the task list and the workers go on, and another `control` run can keep watching
- Workers on any node find, claim, finish and resume work by themselves, as the statement asks (§2.3)
- No new infrastructure: MongoDB is already required by the index

**Trade-off:**
- Coordination needs a MongoDB majority: losing two of the three members stops claims (a limit test in both designs)
- Polling adds up to half a second of waiting per step
- A task's retry budget (5 attempts, about 30 s of backoff) can be shorter than a shard election: in the Design B fault run `lab-2026-12-11-b-f3` six index tasks failed and needed `control -retry-failed`

### 2. Shared Object Store for the Datalake

**Decision:** The datalake is one Garage S3 bucket; each book's body and header are written first and a completion marker with their SHA-256 last (`DECISIONS.md` #14).

**Rationale:**
- Any indexer on any node reads any book without copying files
- The marker is the single "complete" signal, and it lets every read detect a corrupted or partial book
- The folder adapter (`internal/datalake`) remains behind the same ports for tests and runs without Docker

**Trade-off:**
- One more piece of supporting infrastructure, a single node with one copy on `pc-1427`: outside both declared failure limits (`DECISIONS.md` #26); three copies on the data computers is remaining work

### 3. Rebuild Serialized by a Lease in MongoDB

**Decision:** `POST /index/rebuild` first claims a lease document in the `locks` collection (renewed every 30 s, expiring 2 minutes after a crash). Updates that arrive during a rebuild are written by `mongodb.BookIndexer` to both the published version and the one being built, so nothing has to be replayed after the swap.

**Rationale:**
- The lease holds across every replica that shares the datamart, unlike an in-process mutex
- Updates are never blocked by a rebuild and never lost by its swap, whichever worker indexes them

**Trade-off:**
- A rebuild still runs in one worker; a crash of that worker abandons it until the lease expires

### 4. MongoDB as Datamart

**Decision:** Use MongoDB for inverted index and metadata storage, one document per (term, book) in versioned collections behind a pointer (`DECISIONS.md` #12).

**Rationale:**
- Flexible schema for book metadata
- Unique compound indexes for one posting per (term, book)
- A posting per (term, book) can be partitioned by term, which is what made Design B a deployment change rather than a new store (`DECISIONS.md` #3)
- Driver available for Go

**Trade-off:**
- One document per (term, book) costs more storage per posting than the Stage 2 embedded arrays (about 1.26 MB per book, mostly the postings indexes), in exchange for no array rewrites and no 16 MB ceiling
- Each index version lives in its own collections behind a pointer document, so a rebuild publishes with one write instead of a collection rename

### 5. Concurrency Is Each Worker's Own

**Decision:** How many books a worker downloads or indexes at once is its own setting (`-workers`, `-max-concurrent-updates`), which is also the number of claim loops of its runner.

**Rationale:**
- Adding a worker on another node adds capacity without reconfiguring anything else
- The Control Module has no concurrency setting left to tune

**Trade-off:**
- The total concurrency of the cluster is the sum over its workers, so a fair comparison between designs fixes both the workers and their settings (8 and 8 in every run)

### 6. Hexagonal Core with Explicit Ports

**Decision:** Each use case lives in a core package (`internal/ingestion`, `internal/indexing`, `internal/search`, `internal/tasks`, `internal/indexpublisher`, `internal/discovery`, `internal/control`) that declares its own driving and driven ports; HTTP, MongoDB, S3, the in-memory index, Consul, the filesystem and Gutenberg are adapters; `cmd/*` only wire them.

**Rationale:**
- Business rules (retries, backoff, leases, single-flight, query rules, the publication rule, coordination) are tested with in-memory fakes, without a server
- A technology change for Stage 3 is a new adapter, not a rewrite of a service: Design A's search is `memindex.Live` behind the unchanged search core
- The API split (one handler package per service) keeps each binary limited to the code it serves

**Trade-off:**
- More packages and small interfaces to navigate
- Some rules are deliberately left in an adapter for performance (decision 7)

### 7. AND Matching and Relevance Ranking Run Inside the MongoDB Aggregation

**Decision:** The search core decides what a query *means* (terms, filters, page) and passes it through the `search.Index` port. In the datamart adapter its evaluation is pushed down into one server-side aggregation in `internal/mongodb/search_reader.go`: the AND intersection of the posting lists, the relevance score (sum of the terms' `tf`, ties broken by ascending `book_id`), the published-only visibility, the filters, the total count and the requested page. This is a deliberate performance choice, not a gap in the layering.

**Rationale:**
- One round trip per query, and only one page of metadata crosses the network. Ranking in Go would require streaming every posting of every query term to the search instance on each request, and the posting list of a common term covers most of the corpus.
- Postings are intersected before the `$lookup` into `books`, so each extra term shrinks the join instead of growing it.
- The total and the page come from the same `$facet`, so they are always consistent with each other.
- In Design B the same pipeline is distributed by `mongos`: each targeted shard runs the match and a partial group, and the primary shard merges them.

**Trade-off:**
- The matching and ranking rules live in the MongoDB adapter, so the second `search.Index` adapter, `memindex.Index`, re-implements them. The rules are documented as the port's contract in [mongodb.md](mongodb.md#searchrequest-semantics) and pinned by the live tests in `internal/mongodb/search_reader_test.go` and by `TestExportedSnapshotAnswersLikeTheDatamart`, which checks that both adapters give the same answers for the same index version.

### 8. Discovery Through Consul, Routing by Readiness Through consul-template and nginx

**Decision:** Workers register each role in Consul with an HTTP readiness check; consul-template renders the ready search instances into the nginx upstream of the gateway, the only public entry (`DECISIONS.md` #18).

**Rationale:**
- The statement's reference combination (§3.3), so every piece has documentation and a known failure behavior
- The rendered upstream file and the gateway's membership log lines are the "effective routing membership" the statement asks to record
- Readiness per role keeps a worker with several roles in the pools of the roles it can still serve

**Trade-off:**
- Two new pieces of support infrastructure (Consul agents and the gateway image), with one Consul server and one gateway on `pc-1427`, outside the fault plan
- In Design B the pool emptied while MongoDB was saturated or electing a primary (`lab-2026-12-10-b-base`, `lab-2026-12-11-b-f3`, `-b-f4`); the likely cause, not verified, is the readiness check exceeding its 800 ms budget

### 9. Replicated Storage, With a Declared Failure Limit

**Decision:** The task list and the datamart live in a MongoDB replica set of three members on the `data` computers (`pc-1427` preferred primary, `pc-1424`, `pc-1423`), with majority writes and reads; Garage, the Consul server and the gateway stay on `pc-1427`, which every declared failure limit excludes (`DECISIONS.md` #26).

**Rationale:**
- An acknowledged task or posting survives the loss of any one data computer
- A failure limit stated before the fault runs tells which experiments are within it and which are limit tests

**Trade-off:**
- Majority writes made the base load about twice as slow as with one `mongod` (13.9 against 26.4 books/s in the lab)
- `pc-1427` remains a single point of failure for both designs

### 10. Design A: Full Index Copies Published as Snapshots

**Decision:** Indexers keep writing MongoDB; a `publish` task exports the whole published version to Garage as a verified snapshot and moves a pointer; every search instance follows it and answers from memory (`DECISIONS.md` #25).

**Rationale:**
- A search never leaves its process: latency does not depend on the length of the postings lists, and capacity grows with the search instances
- Search keeps working without MongoDB, from the last snapshot
- Snapshots are versioned and checked by SHA-256, and every answer names its version, so staleness is visible

**Trade-off:**
- Freshness of about a minute (quiet time, export, upload, load), and a few seconds of stale answers while instances switch versions
- The whole index in every instance's memory: about 285 KB per book, so a 15.5 GiB worker fits about 58,000 books before anything else
- Every publication reads the whole index from MongoDB

### 11. Design B: The Index Sharded by Term in MongoDB

**Decision:** Two shards of three members, `postings_vN` sharded on `{term: 1}` by range at the fixed term `lentement` with zones, the balancer off, a config server replica set and one `mongos` per computer; search reads with `primaryPreferred` and is ready only while both shards can be read (`DECISIONS.md` #3).

**Rationale:**
- One partitioned copy of the index instead of one per search instance; a new book is searchable as soon as it is committed
- A fixed placement makes the queries that touch one shard and those that touch both comparable across runs
- It reuses the datamart adapter: the work was the deployment (shards, config servers, routers), not a new data model

**Trade-off:**
- Every search ends on the primary of `boogle` (merge and catalogue join), which saturated `pc-1427` and capped search at about 200 searches/s whatever the number of workers
- Search time grows with the length of each term's postings list
- Partitioning lowers the failure limit of five computers from three to two, and a shard without a readable member takes every search instance out at once

## Thread Safety Summary

| Component | Where | Mechanism | Scope | Status |
|-----------|-------|-----------|-------|--------|
| Task claims | `internal/mongodb` (`TaskQueue`) | One atomic `findOneAndUpdate` per claim; lease and fencing token checked on every later write; server time `$$NOW` | Cross-node | Done (`DECISIONS.md` #16) |
| Datalake writes | `internal/objectstore` (`internal/datalake` without `-object-store`) | One whole object per part and a completion marker written last (folder: atomic rename) | Cross-node | Done (`DECISIONS.md` #14) |
| Ingestion downloads | `internal/ingestion` | Single-flight map + `sync.Mutex` in the process; buffered channel of download slots | Single process | Across nodes, the task claim prevents duplicates |
| Index updates | `internal/api/indexingapi`, `internal/tasks` | Buffered channel of update slots (HTTP); claim loops (tasks) | Single process | Scale with workers |
| Rebuild exclusivity | `internal/mongodb` | Lease document in `locks`, claimed by a conditional update or an insert on its unique `_id` | Cross-replica | Cluster-wide |
| Updates during a rebuild | `internal/mongodb` (`BookIndexer`) | Writes to both the published and the building version | Cross-replica | Done (`DECISIONS.md` #12, #16) |
| MongoDB writes | `internal/mongodb` | Per-document atomic updates, idempotent upserts, `w: majority` | Cross-node | Replica set (#26); sharded in Design B (#3) |
| Snapshot publication (Design A) | `internal/indexpublisher`, `internal/mongodb` (`SnapshotPointer`) | One `publish:<n>` task ID for every scheduler; pointer advanced by a conditional write from the sequence the publisher started from | Cross-node | Done (`DECISIONS.md` #25) |
| Snapshot swap (Design A) | `internal/memindex` (`Live`) | `atomic.Pointer` to the served version; a request pins its version at the start; `Index` never changes after `New` | Single process | Done (`DECISIONS.md` #25) |
| Cross-shard writes (Design B) | `internal/mongodb` (`BookIndexer`) | No transaction: postings first, the catalogue entry `published` last, so a half-indexed book is never visible | Cross-node | Done (`DECISIONS.md` #3) |
