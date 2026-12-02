# Design A: full local index copies

Every search instance holds a **complete copy of the inverted index in memory** and answers from
it alone. Indexing workers keep writing the index into the MongoDB datamart, as in the common base,
and publish it whole, as a **versioned snapshot**, in Garage. A pointer in MongoDB names the
published snapshot. Every search instance follows that pointer, downloads each new snapshot, checks
it and swaps it in at once.

The decision and its alternatives are in `DECISIONS.md` #25, the replication in #26, the deployment
in [`deploy/design-a/`](../deploy/design-a/README.md). This page answers, for Design A, what
statement §2.3 asks of each design: where documents and the index live and how durable they are,
how the index is replicated, when a search can see an update, and what the cluster still depends
on.

## Topology in the lab

```mermaid
flowchart LR
    subgraph pc1427["pc-1427 (infra, data)"]
        GW[gateway<br/>nginx + consul-template]
        CS[Consul server]
        G[(Garage<br/>books + snapshots)]
        M1[(MongoDB<br/>primary)]
    end
    subgraph pc1424["pc-1424 (worker, data)"]
        W1[worker<br/>ingest, index, search]
        M2[(MongoDB<br/>secondary)]
    end
    subgraph pc1423["pc-1423 (worker, data)"]
        W2[worker<br/>ingest, index, search]
        M3[(MongoDB<br/>secondary)]
    end
    subgraph pc1415["pc-1415 (worker)"]
        W3[worker<br/>ingest, index, search]
    end
    subgraph pc1416["pc-1416 (worker)"]
        W4[worker<br/>ingest, index, search]
    end
    GW -->|/search| W1 & W2 & W3 & W4
    W1 & W2 & W3 & W4 -->|tasks, datamart, pointer| M1
    W1 & W2 & W3 & W4 -->|books, snapshots| G
    M1 -. replication .- M2 & M3
```

| Machine | Application worker | Supporting infrastructure |
|---|---|---|
| `pc-1427` | none | gateway, Consul server, Garage, MongoDB member (preferred primary) |
| `pc-1424` | ingestion, indexing, search | Consul client agent, MongoDB member |
| `pc-1423` | ingestion, indexing, search | Consul client agent, MongoDB member |
| `pc-1415` | ingestion, indexing, search | Consul client agent |
| `pc-1416` | ingestion, indexing, search | Consul client agent |

Four physical computers run application workers, one worker process each, and every worker runs
all three roles: **4 instances of each service on 4 distinct computers**. Data replicas are counted
apart from service replicas (statement §2.1): the datamart has 3 copies (one per MongoDB member),
the books 1, the published snapshot 1 in Garage, and the **index served to searches 4, one in the
memory of each search instance**.

## Where documents and the index live

| What | Where | Copies | Durability |
|---|---|---|---|
| Books (documents) | Garage, bucket `boogle-datalake`, on `pc-1427` | 1 | Survive the loss of any worker; lost if `pc-1427`'s disk is lost. Garage is a declared dependency (#26) |
| Task list | MongoDB replica set | 3 | Writes with `w: majority`: an acknowledged task survives the loss of one member |
| Datamart: inverted index, book metadata, index version | MongoDB replica set | 3 | As the task list. This is the authoritative index; snapshots are exported from it |
| Snapshot pointer (`index_snapshots`) | MongoDB replica set | 3 | Moved only by a conditional write, after the snapshot is uploaded and read back |
| Published snapshots (`index/snapshots/<n>.snapshot`) | Garage | 1 | The current one and the previous one are kept. A lost snapshot can be exported again from the datamart |
| Index served to searches | memory of each search instance | 1 per instance | Rebuilt from the published snapshot when an instance starts: no manual copying (§2.3) |

## How the index is published and replicated

1. **Indexing** writes each book's postings into the datamart, as in the common base. Which updates
   each indexer owns and how retries work are those of the shared task list
   (`docs/coordination.md`).
2. **When to publish.** Every indexing worker checks every 2 s, by MongoDB's clock, which index
   tasks finished after the export of the published snapshot began. It submits the task
   `publish:<pointer+1>` 10 s after the last of them (X), or 2 min after the first (T_max). Every
   worker submits the same task ID, so there is no leader and only one task.
3. **Publishing.** One worker claims the task. It exports the index from MongoDB in a snapshot
   session, so the snapshot is one committed state of the datamart. It writes the file (gob + gzip,
   with a format number), uploads it to Garage, reads it back to check its SHA-256, and only then
   moves the pointer, conditionally.
4. **Following.** Every search instance reads the pointer every 2 s. For a newer sequence it
   downloads the snapshot straight into memory, checks its size and SHA-256 against the pointer,
   builds the in-memory index and swaps it in at once. A request keeps the version it started with,
   even across a swap.

## When a search can see an update

An update is visible on an instance once that instance has loaded a snapshot that includes it. Each
answer names that snapshot in the header `X-Index-Version`, and the gateway logs it as
`index_version=`. Freshness (§4.2) is measured until **every** eligible instance serves it. While a
snapshot is being rolled out, two versions coexist for a few seconds, so query equivalence (§4.1)
and integrity after a fault (§5.3) are checked once all instances report the same version.

**Measured on the lab hardware** (`results/lab-2026-12-02-base/`, 1,020 books, 6.1 million
postings): exporting the whole index took 21.4 s and the publish task 23.0 s. The snapshot was
published about **34 s after the last book was indexed**: 10.8 s of quiet time plus the task. On the
laptop, a search instance downloaded and loaded the smoke snapshot in 0.15 s, and loads the base
snapshot from a file in 1.8 s. With a continuous trickle of books, an update waits up to T_max plus one publication,
about 2.5 min.

## Readiness and routing

A search instance is **ready** while it has a verified snapshot loaded and does not know of a
published one more than T = 2 min newer that it failed to load for a reason of its own.

| Situation | Ready? | Why |
|---|---|---|
| No snapshot loaded yet (new instance, or nothing published) | no | it cannot answer from the published state |
| Serving the published snapshot | yes | |
| MongoDB unreachable (pointer unreadable) | yes | shared failure: it keeps answering from the snapshot it holds |
| Garage unreachable, object missing, checksum mismatch | yes | shared failure: every instance has it, and taking all of them out would stop search |
| Checksum matches but the file does not load, for more than T | no | its own failure: the others have the new snapshot |
| Its update loop has not finished an attempt for T | no | stuck |

The gateway routes only to instances whose Consul check passes (`docs/discovery.md`), so a new
instance receives searches only after it has loaded the published snapshot. Public route, internal
endpoints and the absence of path translation are those of the common base (`docs/discovery.md`).

## What the cluster still depends on

Even with every application service replicated:

- **`pc-1427`:** the gateway (the only public entry point), the Consul server and Garage. If it
  falls, there is no public search and no new book can be stored. It is outside the declared
  failure limit (#26).
- **A MongoDB majority** (2 of the 3 members) for ingestion and indexing: task claims and index
  writes. **Search does not need MongoDB** in Design A: with no majority it keeps answering from
  memory with the last snapshot.
- The book mirror and the load generator run on a sixth computer that is never fault-injected (#22).

**Declared failure limit** (#26): any set of machines down that excludes `pc-1427` and holds at most
one of `pc-1424` and `pc-1423`, that is, up to 3 of the 5 machines. Losing `pc-1424` and `pc-1423`
together is a limit test: ingestion and indexing stop, and search keeps answering with the last
snapshot.

## Cost

- **Memory:** each search instance holds the whole index. On the laptop, the base set (1,020 books)
  took about 110 MB of heap, for a 24.7 MB snapshot file.
- **MongoDB:** each publication reads the whole index. With the base set, that is about 6.1 million
  postings every time; T_max = 2 min bounds how often this happens under a steady load.
- **Network:** each publication moves one snapshot into Garage and one copy to each search
  instance: 24.7 MB × 5 for the base set.
