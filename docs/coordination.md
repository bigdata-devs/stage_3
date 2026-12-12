# Coordination Model

How Boogle Engine finds, claims, completes and resumes work, how clients find the instances that
serve them, and what each piece tolerates today. This page ties together the shared task list
(`DECISIONS.md` #16), discovery and readiness (#18) and log tracing (#19); the mechanisms
themselves are specified in [architecture.md](architecture.md#coordination-the-shared-task-list)
and [discovery.md](discovery.md). It describes the common base that both designs share: the task
list and the datamart run in a MongoDB replica set of three members (`DECISIONS.md` #26), sharded
in Design B (#3), while the book store, the Consul server and the gateway stay on one computer (see
[What the designs still add](#what-the-designs-still-add)). How each design places and serves the
index is in [design_a.md](design_a.md) and [design_b.md](design_b.md).

## Support infrastructure and application workers

**Application workers** run Boogle Engine's own code and do the work: every one is the same binary,
`cmd/worker`, and its roles (`-roles ingestion,indexing,search`) are configuration. They hold no
state that another worker cannot take over: their work lives in the task list, their books in the
book store and their index in the datamart.

**Support infrastructure** is third-party software the workers depend on. It holds the system's
state or its routing, and the workers never coordinate with each other except through it.

| Piece | Kind | What it holds or does | Instances today |
|---|---|---|---|
| `cmd/worker`, role **ingestion** | application worker | claims `ingest:<id>` tasks, downloads the book, writes it to the book store, submits `index:<id>` | any number, any node |
| `cmd/worker`, role **indexing** | application worker | claims `index:<id>` tasks, reads the book, writes it to the published index; for Design A, with `-object-store`, also claims `publish:<n>` tasks, and with `-publish-quiet` submits them when the publication rule says so (`DECISIONS.md` #25) | any number, any node |
| `cmd/worker`, role **search** | application worker | answers the Search API from the published index: in Design B from the datamart, in Design A (`-search-index snapshots`) from the latest snapshot it downloaded from Garage and holds in memory (`DECISIONS.md` #25) | any number, any node |
| `cmd/control` | operator tool | submits ingest tasks and waits for them; never calls a worker to do work | on demand, anywhere |
| **MongoDB** | support infrastructure | the datamart (inverted index, book metadata, index version pointer), the task list **and**, for Design A, the snapshot pointer (`index_snapshots`, `DECISIONS.md` #25); writes with `w: majority`, reads with `readConcern: majority`, the Design A export in one snapshot session | a replica set of 3 members, on the machines marked `data` (`DECISIONS.md` #26); in Design B, two shards of 3 members, 3 config servers and one `mongos` per machine (#3) |
| **Garage** (S3) | support infrastructure | the book store (datalake): book parts plus a `complete/<id>` marker with their SHA-256; for Design A, also the published index snapshots (`index/snapshots/<n>.snapshot`, the current and the previous one) | 1 node, 1 copy |
| **Consul** | support infrastructure | registry of every worker role, runs their readiness checks | 1 agent in compose; on several machines, 1 server on the infrastructure machine and 1 client agent per worker machine (`DECISIONS.md` #20) |
| **Gateway** (nginx + consul-template) | support infrastructure | the only public entry; routes searches to the ready search instances | 1 |

## The life of a book

```mermaid
sequenceDiagram
    participant C as Control
    participant T as Task list (MongoDB)
    participant I as Ingestion worker
    participant S as Book store (Garage)
    participant X as Indexing worker
    participant D as Datamart (MongoDB)
    participant G as Gateway
    participant Q as Search worker

    C->>T: submit ingest:84 (pending)
    I->>T: claim oldest pending ingest (token+1, lease 30 s)
    I->>S: write parts, then complete/84 marker
    I->>T: submit index:84, then mark ingest:84 done
    X->>T: claim index:84
    X->>S: read book, check it against the marker
    X->>D: write postings and metadata (published version)
    X->>T: mark index:84 done
    C->>T: poll until every book is done or failed
    G->>Q: GET /search?q=… (X-Request-ID)
    Q->>D: query the published version
```

1. **Finding work.** Nobody assigns work. Each ingestion or indexing role runs as many claim loops
   as it has slots, and each loop asks the task list for the oldest claimable task of its kind
   every 500 ms while there is none.
2. **Claiming.** One atomic `findOneAndUpdate` turns a `pending` task (or a `claimed` one whose
   lease expired) into `claimed` by this worker, with a 30 s lease, a fencing `token` one higher
   than before and `attempts + 1`. All times are MongoDB's own clock.
3. **Doing it.** The worker renews the lease every 10 s. Every write it does is idempotent
   (the book store overwrites the same object keys, the index upserts by book and term), so doing
   a task twice gives the same result as doing it once.
4. **Completing.** Completing, retrying or failing a task only succeeds if the task is still
   `claimed` with the worker's own token. An ingest task submits its index task **before** it marks
   itself done and **after** the book's completion marker is written, so an indexer never sees a
   half-written book.
5. **Retrying.** A transient error makes the task `pending` again after a backoff that doubles
   (2 s, 4 s, 8 s, 16 s with the defaults); after 5 attempts (`-task-attempts`), or at once for a
   permanent error (book not in the catalog, checksum mismatch), it becomes `failed`. `control
   -retry-failed` offers failed tasks again.
6. **Finding the instances that serve clients.** Every role registers in Consul with the address
   other machines reach it at; Consul checks `/health/ready/<role>` every 2 s and the gateway routes
   searches only to search instances whose check passes.

Every log line written while a task runs carries `node`, `task_id`, `book_id`, `token` and
`attempt`, and every request line carries `request_id`, so the steps above can be followed across
machines with `grep` ([architecture.md](architecture.md#tracing-ids-on-every-log-line)).

## What happens when a piece fails

"Observed" rows were run on the single-machine compose stack or, where a run is named, on the lab
cluster (`results/<run_id>/`); the others follow from the mechanism and its tests and were not
induced in the lab.

| Failure | What the system does | What a client sees | Work lost? | Evidence |
|---|---|---|---|---|
| A worker dies in the middle of a task | its lease is no longer renewed; within 30 s the task is claimable again and another worker (or the same one, restarted) claims it with a higher token; if the old worker comes back, every write it tries on that task is refused (`ErrLeaseLost`) | nothing; the book is done later | no: the work is repeated, and repeating is idempotent | `TestExpiredLeaseLetsAnotherWorkerTakeOverAndFencesTheOldOne` (MongoDB), `TestLostLeaseStopsTheWork`; lab: in `lab-2026-12-10-a-f1` the 4 index tasks of the killed `pc-1424` were claimed again by `pc-1423` and `pc-1415` 29 s after the kill, all `done` |
| A worker is stopped (`SIGTERM`) | its running tasks go back to `pending` with no wait; its readiness turns `503 draining`, it deregisters from Consul, waits 3 s and then drains its HTTP requests | nothing | no | `TestShutdownHandsTheTaskBackAtOnce`; observed: `docker stop` of a search instance, no failed search |
| A search instance dies | Consul marks it critical after its next check; the gateway drops it from the pool; until then, a request sent to it is retried on another instance | nothing (one retry inside the gateway) | — | observed: `scripts/trace_discovery.sh`, 0 failed searches, ~2-3 s to leave and to rejoin |
| Every role of a worker is stopped while work is submitted | tasks wait in `pending` | — | no; they are done when a worker returns | observed: `scripts/e2e_compose.sh` |
| **MongoDB** unavailable (no primary: two members down, a limit test) | claims fail and are retried every 500 ms; running tasks cannot renew or complete, so they are claimed again after MongoDB returns; the search instances fail their readiness and leave the pool; Control keeps polling | `503 no_ready_instance` from the gateway until MongoDB returns | no acknowledged work: a task is only `done` once MongoDB recorded it | observed: both search instances left the pool and came back by themselves. Lab, Design B, `boogle` without its majority (`lab-2026-12-11-b-f4`, a limit test): searches kept reading its secondary on `pc-1427` (`primaryPreferred`), except for two outages, of 9 s and 7 s, around the changes of primary |
| **MongoDB** primary lost (one member down, within the limit) | the two others elect a new primary in seconds; the driver of every process finds it through the members listed in `MONGO_URI`; operations in flight are retried by the driver or fail and are retried by the task loops; acknowledged writes were on a majority, so none is rolled back | a few seconds of slower or failed claims; searches keep answering (Design B from the new primary, Design A from memory) | no | lab: `lab-2026-12-07-fault-b`, the primary of a Design B shard killed: no index task finished for 10 s and every search answered. Beyond the limit, a shard without its majority (`lab-2026-12-11-b-f3`): indexing of its half stopped and 6 tasks used their 5 attempts and needed `control -retry-failed` |
| **Garage** unavailable | ingest and index tasks fail with a transient error and are retried with the backoff; search does not read the book store and keeps answering | nothing for searches; books are indexed later | no, if the outage is shorter than the retry budget (about 30 s of backoff plus the attempts); longer, the task is `failed` and needs `control -retry-failed` | observed: Garage stopped 13 s during `ingest:1661`: attempt 1 failed, attempt 2 stored it, then indexed |
| **MongoDB** unavailable, Design A (`-search-index snapshots`) | the same for tasks; the search instances cannot read the snapshot pointer, keep answering from the snapshot they hold and stay ready (`DECISIONS.md` #25) | nothing: answers from the last loaded snapshot, each with its `X-Index-Version` | as above | `TestSharedFailuresNeverMakeAFollowerUnready`; not induced in the lab: no run of Design A took the MongoDB majority away |
| **Garage** unavailable, Design A | the same for tasks; publish tasks fail and are offered again after T_max; search instances cannot download a newer snapshot and stay ready with the one they hold | nothing; answers may be stale (older `X-Index-Version`) until Garage returns | no | `TestSharedFailuresNeverMakeAFollowerUnready`, `TestAnExistingPublishTaskIsOnlyOfferedAgainOnceFailedLongEnough`; not induced in the lab: Garage is outside the fault plan |
| **Consul** unavailable | consul-template keeps the last pool it rendered and keeps retrying; workers keep retrying registration every 10 s; new instances are not routed to and dead ones are only covered by the gateway's retry | nothing while the routed instances stay healthy | — | observed: Consul stopped 23 s, 40 of 40 searches answered |
| **Consul** restarted empty | workers notice their entry is gone and re-register within 10 s; if consul-template reads the empty catalog first, the pool is empty until then | possibly `503 no_ready_instance` for up to ~12 s | — | observed: re-registered after ~11 s, 150 of 150 searches answered (consul-template did not see the empty catalog); not guaranteed |
| **Gateway** unavailable | nothing reroutes: it is the single public entry | connection refused | — | by construction |
| Control dies or is interrupted | the submitted tasks stay in the task list and the workers finish them | — | no; a new `control` run with the same books skips the done ones and waits for the rest | `TestRunSubmitsTheBooksNotYetIndexedAndWaitsForThem`; `scripts/e2e_compose.sh` (replayed run) |

## What the designs still add

The common base removes every single point of failure among the **workers**. Among the **support
infrastructure**:

| Piece | Today | Pending | Where it is decided |
|---|---|---|---|
| MongoDB | a replica set of 3 members on the `data` machines (`DECISIONS.md` #26, implemented); losing one keeps everything working, losing two stops task claims (a limit test) | Design B shards it (two shards of 3 members and 3 config servers, #3); in Design A, searches no longer depend on it (#25) | `DECISIONS.md` #26, #3 |
| Garage | one node, one copy, on the infrastructure machine, a declared dependency outside the failure limit; a long outage fails tasks until `-retry-failed` | 3 copies on the `data` machines: future work in the report (not done for lack of time, `DECISIONS.md` #26) | `DECISIONS.md` #14, #26 |
| Consul | one server, on the infrastructure machine, a declared dependency outside the failure limit | three servers: future work in the report | `DECISIONS.md` #20, #26 |
| Gateway | one, on the infrastructure machine, a declared dependency outside the failure limit | one per machine with the load generator spreading requests: future work in the report | `DECISIONS.md` #26 |

So the fault runs of both designs stopped only **worker** computers (`pc-1424`, `pc-1423`, `pc-1415`,
`pc-1416`), never the infrastructure computer `pc-1427`; the declared failure limits of
[design_a.md](design_a.md) and [design_b.md](design_b.md) and the report state which support pieces
stayed outside the fault plan and why.
