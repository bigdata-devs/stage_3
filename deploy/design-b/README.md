# Design B deployment: a partitioned index in sharded MongoDB

The index lives only in MongoDB, split by term between two shards, each a replica set of three
members. Search instances keep no copy: every query goes through the `mongos` router of its own
machine, which sends it to the shards that hold its terms and merges their answers. The design and
its rules are in `DECISIONS.md` #3 ("Arquitectura"); [`docs/design_b.md`](../../docs/design_b.md)
explains where each part of the index lives, how a query reaches it, and the failure limit.

A cluster file selects it with one line:

```
DESIGN=b
```

`scripts/node.sh` then loads [`design.env`](design.env) and adds the compose files of this folder
on top of the common base:

| File | Added on | Runs |
|---|---|---|
| [`compose.data.yml`](compose.data.yml) | machines marked `data` | their member of the replica set `boogle` as a shard (`--shardsvr`), and their member of the config server replica set `boogle-config` |
| [`compose.rs1.yml`](compose.rs1.yml) | machines marked `rs1` | their member of the second shard, `boogle-rs1` |
| [`compose.infra.yml`](compose.infra.yml), [`compose.worker.yml`](compose.worker.yml) | every machine | its own `mongos`, not published; the worker and the control reach MongoDB through it |

| Setting | Value | What it does |
|---|---|---|
| `MONGO_SHARDED` | `yes` | `node.sh` runs MongoDB sharded and sets `MONGO_URI=mongodb://mongos:27017/?readPreference=primaryPreferred` |
| `MONGO_POSTINGS_SPLIT_TERM` | `lentement` | the term every `postings_v<n>` is split at (see below) |
| `SEARCH_INDEX` | `datamart` | search reads the index from MongoDB (`-search-index`) |
| `PUBLISH_QUIET` | `0s` | the Design A snapshot publication stays off (`-publish-quiet`) |
| `MONGO_CACHE_GB` | `2` | WiredTiger cache of each shard member (`--wiredTigerCacheSizeGB`) |
| `MONGO_CONFIG_CACHE_GB` | `0.5` | WiredTiger cache of each config server |

A key set in the cluster file itself wins over `design.env`, as the one-computer rehearsal does
with the caches.

## Cluster file

Two flags and three ports describe the MongoDB members of a machine:

| Option | Meaning | Default port |
|---|---|---|
| `data` | member of the shard `boogle` (with the task list, the datamart and the unsharded collections) and of `boogle-config` | `mongo=27017`, `config=27019` |
| `rs1` | member of the shard `boogle-rs1`; its first worker line is the preferred primary | `mongo1=27018` |

In the lab, `pc-1427`, `pc-1424` and `pc-1423` are `data`, and `pc-1427`, `pc-1415` and `pc-1416`
are `rs1`. The machines marked `rs1` without `data` also need the MongoDB image: they fetch the
bundle with `worker,data`.

## Start order

```bash
scripts/node.sh data <machine> <cluster-file>     # on every data or rs1 machine
scripts/node.sh init <infra-machine> <cluster-file>   # once
scripts/node.sh up <machine> <cluster-file>       # on every machine, infra first
```

`init` initiates `boogle-config`, `boogle` and `boogle-rs1` and waits for each primary, starts the
infra machine's `mongos`, adds the two shards, makes `boogle` the primary shard of the database and
turns the balancer off. Run again, it changes nothing. `node.sh status` on the infra machine lists
the three replica sets, the shards and the balancer state.

`init` also puts `boogle` in the zone `postings-lower` and `boogle-rs1` in `postings-upper`.

## How the index is split

Every `postings_v<n>` is sharded on `{term: 1}` when it is created, before it holds any posting:
the worker that creates it assigns the term range `MinKey`→`lentement` to `postings-lower` and
`lentement`→`MaxKey` to `postings-upper`, then shards the empty collection, so each initial chunk
is created on its shard and nothing ever moves (the balancer is off). The three commands are
idempotent, so every worker may run them. Everything else (`books_v<n>`, the version pointer, the
task list, the datamart) stays unsharded on `boogle`.

`lentement` is the term that splits the postings of the base set in two halves (3,003,880 and
3,003,907). It is computed from the mirror, not from the cluster:

```bash
go run ./cmd/corpus split-term -set base
```

A search query goes only to the shards that hold its terms. Search readiness reads one posting of
the published version without a filter, which `mongos` sends to both shards, so an instance is
ready only while both halves of the index can be read. Reads use `primaryPreferred`: a shard that
lost its majority can still be read from a secondary, but its half of the index cannot be written
until the majority comes back.

To rehearse it on one computer, see
[`deploy/cluster/single-host-b.example.hosts`](../cluster/single-host-b.example.hosts).
