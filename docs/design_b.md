# Design B: a partitioned index in sharded MongoDB

The inverted index lives only in MongoDB, **split by term between two shards**, each a replica set
of three members. Search instances keep no copy of it: every query goes through the `mongos`
router of its own machine, which sends it only to the shards that hold its terms and merges their
answers. Indexing workers write each posting through the same router, which sends it to the shard
that owns its term.

The decision and its alternatives are in `DECISIONS.md` #3, the replication of books and tasks in
#26, the deployment in [`deploy/design-b/`](../deploy/design-b/README.md) and the lab procedure in
`RUNBOOK.md` ("Fourth lab session"). This page answers, for Design B, what statement §2.3 asks of
each design: where documents and the index live and how durable they are, how the index is split
and replicated, when a search can see an update, and what the cluster still depends on. It is the
counterpart of [`docs/design_a.md`](design_a.md).

## Topology in the lab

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
    R1 & R2 & R3 & R4 -->|terms before lentement,<br/>tasks, catalog| A1
    R1 & R2 & R3 & R4 -->|terms from lentement| B2
    A1 -. replication .- A2 & A3
    B2 -. replication .- B1 & B3
```

| Machine | Application worker | Supporting infrastructure |
|---|---|---|
| `pc-1427` | none | gateway, Consul server, Garage, `mongos`, members of `boogle` (preferred primary), `boogle-rs1` and `boogle-config` |
| `pc-1424` | ingestion, indexing, search | Consul client agent, `mongos`, members of `boogle` and `boogle-config` |
| `pc-1423` | ingestion, indexing, search | Consul client agent, `mongos`, members of `boogle` and `boogle-config` |
| `pc-1415` | ingestion, indexing, search | Consul client agent, `mongos`, member of `boogle-rs1` (preferred primary) |
| `pc-1416` | ingestion, indexing, search | Consul client agent, `mongos`, member of `boogle-rs1` |

As in Design A, four physical computers run application workers, one worker process each, and
every worker runs all three roles: **4 instances of each service on 4 distinct computers**. Data
replicas are counted apart (statement §2.1): **the index has 2 shards of 3 copies each**, and the
search instances hold none. Each worker machine keeps only part of the index: `pc-1424` and
`pc-1423` the lower half, `pc-1415` and `pc-1416` the upper half. Only `pc-1427` holds both.

## Where documents and the index live

| What | Where | Copies | Durability |
|---|---|---|---|
| Books (documents) | Garage, bucket `boogle-datalake`, on `pc-1427` | 1 | As in Design A: survive the loss of any worker; lost if `pc-1427`'s disk is lost (#26) |
| Task list | shard `boogle`, unsharded | 3 | Writes with `w: majority`: an acknowledged task survives the loss of one member |
| Book catalog `books_v<n>` and the version pointer | shard `boogle`, unsharded | 3 | As the task list |
| Postings `postings_v<n>`, terms before `lentement` | shard `boogle`: `pc-1427`, `pc-1424`, `pc-1423` | 3 | As the task list |
| Postings `postings_v<n>`, terms from `lentement` on | shard `boogle-rs1`: `pc-1427`, `pc-1415`, `pc-1416` | 3 | As the task list, in their own replica set |
| Cluster metadata (chunks, zones, shards) | config servers `boogle-config` on the three `data` machines | 3 | Majority writes; only change when a new index version is sharded |
| Index served to searches | not copied | 0 | Each query reads the shards; a new or replaced instance needs nothing but its `mongos` (§2.3) |

`scripts/node.sh status` on the infra machine prints the chunks of every `postings_v<n>` with
their shard and the postings each shard holds, so every run folder records the actual placement.
With the three corpus sets (1,220 books) the laptop rehearsal held 3,636,953 postings on `boogle`
and 3,648,269 on `boogle-rs1`.

## How the index is split

- **Shard key `{term: 1}`, by range.** A hashed key would not allow the unique index
  `{term, book_id}` (#12). All the postings of a term are on one shard.
- **One fixed split term, `lentement`.** It halves the postings of the base set (3,003,880 before
  it, 3,003,907 from it on) and is computed from the mirror, not from the cluster:
  `go run ./cmd/corpus split-term -set base`. It is fixed in `deploy/design-b/design.env`, so the
  placement is the same in every run.
- **Zones.** `boogle` is in the zone `postings-lower`, `boogle-rs1` in `postings-upper`. When a
  version's collections are created (the initial schema and every rebuild), the worker creates
  their indexes, assigns `MinKey`→`lentement` to `postings-lower` and `lentement`→`MaxKey` to
  `postings-upper` and shards the empty collection. Each initial chunk is created on its shard: no
  data ever moves.
- **The balancer is off**, so the placement printed by `status` is the placement of the whole run.
- **No rebalancing, by design** (`DECISIONS.md` #3). Data never moves between shards, so the cost of
  rebalancing is not measured:
  - a fixed placement keeps the queries that touch one shard and those that touch both comparable
    across runs;
  - the split stays balanced with this corpus: after the update set, 51.6 % of the postings were
    on `boogle` and 48.4 % on `boogle-rs1` (`results/lab-2026-12-07-fault-b/README.md`).

  A catalog that grows unevenly around `lentement` would unbalance the shards. Moving the split
  then needs a manual `moveChunk` or the balancer, which is a limit of this design.

## How a query reaches its data

A search is one aggregation on `postings_v<n>` through the machine's `mongos`. Checked with
`explain` on the laptop rehearsal:

1. **Targeting.** The first stage is `{term: {$in: [the query's terms]}}`. `mongos` compares the
   terms with the chunk ranges and sends the query only to the shards that own them: `alice` goes
   only to `boogle`, `whale` only to `boogle-rs1`, `alice whale` to both.
2. **On each targeted shard:** the `$match` and a partial `$group` by book (matched terms and the
   sum of term frequencies).
3. **Merge on the primary shard, `boogle`:** it merges the partial groups, keeps the books that
   matched every term, and joins them with `books_v<n>` (`$lookup`), which lives unsharded there.
   A query whose terms are all on `boogle` runs there whole, without a split. With
   `readPreference: primaryPreferred`, that work runs on `boogle`'s primary, `pc-1427`.
4. **`mongos` returns the page** to the search instance, which answers through the gateway as in
   every design.

Of the 29 queries of the query set, 19 go to one shard, 9 to both and 1 has no terms. Book details
(`/books/{id}`) and filters (`/search/filters`) read only `books_v<n>`, on `boogle`.

**Consequence:** every search that returns books involves `boogle`, even when its terms are all on
`boogle-rs1`. The merge and the catalog join concentrate on `pc-1427`, which also runs the gateway:
its CPU is measured (§4.2).

## How the index is written

An indexer writes a book's postings with `w: majority` through its own `mongos`, which routes each
posting to the shard of its term, so one book usually writes to both shards. There is no
transaction across the shards. Instead, the indexer writes the book's `books_v<n>` document with
`status=published` **last**, after all its postings. Until then, the `$lookup` above drops the
book. A search never sees a book half indexed, and a retried task (`docs/coordination.md`) rewrites
the same postings idempotently.

## When a search can see an update

A book is visible once its `books_v<n>` document is `published` with majority. There is no snapshot
and no publication step: the rule of quiet time and T_max of Design A is off (`PUBLISH_QUIET=0s`).
Searches read with `readConcern: majority`, so they see the book as soon as the majority commit
point reaches the member they read from. The expected freshness is seconds or less, against about
34 s to 2.5 min in Design A. It is **measured in the paired experiments** (§4.2, freshness), not
here: on the laptop every book of the mirror was already loaded.

Answers carry no index version header, since all instances read the same shards: there is never a
roll-out with two versions.

## Readiness and routing

A search instance is **ready** while its `mongos` answers and it can read the published version:
the version pointer and one document of `books_v<n>` and of `postings_v<n>`. That posting is read
without a filter, so `mongos` sends the read to both shards and fails if either one does not
answer (partial results are never allowed). An instance is therefore ready only while both halves
of the index can be read. It never returns incomplete results without saying so (`CLAUDE.md` §2.4,
L).

| Situation | Ready? | Checked |
|---|---|---|
| Both shards readable | yes | rehearsal, `RUNBOOK.md` S2 |
| Empty index (nothing loaded yet) | yes: an empty version is valid | rehearsal: four instances in the pool before any load |
| A shard has lost its primary, its majority is left | yes; that half cannot be written until a new primary is elected, after `electionTimeoutMillis` (10 s by default) | lab, `results/lab-2026-12-07-fault-b/`: no index task finished for 10 s, and 4,848 searches all answered |
| One shard has lost its majority, a member is left | yes: reads go to that secondary (`primaryPreferred`); that half cannot be written, so indexing waits | `DECISIONS.md` #3, step 2 (limit test) |
| One shard entirely unreachable | **no, on every instance**: the gateway answers `503` until the shard comes back | step 2: back in the pool 14 s after the shard restarted |
| The machine's own `mongos` down | no, on that instance only | by construction (its readiness reads through it) |

Unlike Design A, a shared failure takes **every** search instance out at once. It is the price of a
shared index, and it is measured. During the step 2 rehearsal one request that was already in
flight when the shard fell got a `500` before the gateway removed the instances; the length of that
window is measured in the lab.

The gateway routes only to instances whose Consul check passes (`docs/discovery.md`). Public route,
internal endpoints and the absence of path translation are those of the common base.

## What the cluster still depends on

Even with every application service replicated:

- **`pc-1427`:** the gateway, the Consul server and Garage, as in Design A, plus a member of each
  shard and of the config servers, and the merge of every search. It is outside the declared
  failure limit.
- **A readable member of each shard** for search, and **a majority of each shard** to index the
  terms it owns. A majority of `boogle` is also needed for ingestion (the task list).
- **The config servers** keep the chunk ranges. Every `mongos` caches them, and they only change
  when a new index version is sharded, which needs their majority.
- The book mirror and the load generator run on a sixth computer that is never fault-injected (#22).

**Declared failure limit** (#3): any set of machines down that excludes `pc-1427` and holds at most
one of {`pc-1424`, `pc-1423`} and one of {`pc-1415`, `pc-1416`}, that is, **up to 2 of the 5
machines** (Design A: 3). Beyond it, as limit tests:

- **Both machines of a pair** (`pc-1415` and `pc-1416`): that shard loses its majority. Search keeps
  reading its half from `pc-1427`, and indexing of that half stops until a member comes back
  (rehearsed in step 2).
- **`pc-1424` and `pc-1423`:** `boogle` and the config servers lose their majority. Ingestion and
  indexing stop. Search is expected to keep answering from `pc-1427`'s secondaries with the ranges
  each `mongos` has cached. **This is not checked yet**: it is a lab limit test.
- **The clocks.** Through `mongos`, the leases of the task list (#16) may be timed by the clock of
  each machine's `mongos` rather than the primary's; MongoDB's documentation does not say. `node.sh
  status` measures the offset of every shard member against `pc-1427`. Offsets of milliseconds do
  not matter for 30 s leases. Measured in the lab on 2026-12-07: 1 ms at most
  (`docs/cluster/inventory.md`).

## Cost

- **Memory:** search instances hold no index. The index lives in the WiredTiger cache of each
  shard member: 2 GB per member in the lab, 0.5 GB per config server. `pc-1427` runs three `mongod`
  and a `mongos` next to the gateway, Consul and Garage. A worker machine runs one or two `mongod`
  and a `mongos` next to its worker.
- **Storage:** in the laptop rehearsal with the smoke and base sets (1,020 books, about 3.07
  million postings per shard), each shard held about 96 MB of compressed postings and 0.56 GB of
  indexes, all of it three times (one copy per member). The indexes are `_id`, the unique
  `{term: 1, book_id: 1}` (about 0.4 GB, which is also the shard key index) and `{book_id: 1}`. The
  version's indexes are created before the collection is sharded, so `shardCollection` reuses
  `{term: 1, book_id: 1}` instead of adding a `{term: 1}` index of its own (about 210 MB more per
  shard, and one more index to update on every posting).
- **Network:** every query crosses the network: worker → its `mongos` → one or two shards → the
  merge on `boogle` → `mongos`. Every posting is written three times across the network (majority
  replication). Design A only crosses it when it publishes a snapshot.
- **Query latency:** on the laptop, the aggregation through `mongos` took about 12 ms for `alice`
  (one shard, no split) and 16 ms for `whale` (other shard, merged on `boogle`), the average of 20
  runs. These figures are only an order of magnitude, since nine `mongod` share one computer.
  Latency is compared in the paired experiments (§4.2).
