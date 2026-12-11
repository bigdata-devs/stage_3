# Run lab-2026-12-11-b-f2

|  |  |
|---|---|
| Block | fault, batch fault-2 |
| Failed machines | pc-1424, pc-1416 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-11T09:48:01.000Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 fault | -29.993 | 492.968 | 0 |
| control batch | 0.003 | 480.326 | 0 |
| control reconcile-during | 150.002 | 155.776 | 0 |
| control reconcile-after | 493.503 | 498.041 | 0 |

## Threads per worker (§2.1)

| Machine | Node | Roles | Ingest claim loops (-workers) | Index concurrency (-max-concurrent-updates) | GOMAXPROCS | CPUs |
|---|---|---|---|---|---|---|
| pc-1416 | pc-1416 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 8 | 8 |

One process per worker; each search request runs on its own goroutine. Last start of each worker.

## Fault

| Machine | Planned kill | Kill started | Killed containers | Restore started | Healthy | Down for (s) |
|---|---|---|---|---|---|---|
| pc-1416 | 60.000 | 60.002 | boogle-pc-1416-worker-1, boogle-pc-1416-mongos-1, boogle-pc-1416-consul-1, boogle-pc-1416-mongo-rs1-1 | 180.003 | 186.395 | 126.393 |
| pc-1424 | 60.000 | 60.003 | boogle-pc-1424-worker-1, boogle-pc-1424-mongos-1, boogle-pc-1424-consul-1, boogle-pc-1424-mongo-1, boogle-pc-1424-mongo-config-1 | 180.003 | 186.547 | 126.544 |

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| before the fault | 0.000 | 60.002 | 60.0 | 182.8 | 10971 | 0 | 0 | 0.00 | 140.9 | 224.9 | 345.9 | 0 | 0 |
| down | 60.002 | 180.003 | 120.0 | 178.0 | 21363 | 0 | 0 | 0.00 | 144.4 | 233.5 | 505.6 | 15 | 0 |
| recovering | 180.003 | 186.547 | 6.5 | 180.3 | 1180 | 0 | 0 | 0.00 | 142.4 | 225.1 | 297.9 | 3 | 0 |
| after | 186.547 | 492.518 | 306.0 | 177.3 | 54263 | 0 | 0 | 0.00 | 143.7 | 229.5 | 389.3 | 0 | 0 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: 3 s in 3 periods: [60, 60] [65, 65] [180, 180]

- Seconds with a stale answer (an older snapshot than one already served; Design A): none.

Searches the gateway retried on another instance in the windows above: 18.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.80:7000 | 10 |
| 10.22.146.88:7000 | 8 |

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | 5 | 14.08 | 28452 | 7.42 |
| down | 5 | 13.74 | 23943 | 11.18 |
| recovering | 5 | 14.87 | 24868 | 9.41 |
| after | 5 | 14.19 | 25493 | 6.96 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | pc-1415 | 0.96 | 5185 | 1.89 |
| before the fault | pc-1416 | 0.32 | 5150 | 0.48 |
| before the fault | pc-1423 | 0.42 | 5368 | 0.68 |
| before the fault | pc-1424 | 0.45 | 5551 | 0.65 |
| before the fault | pc-1426 | 0.22 | 2701 | 0.59 |
| before the fault | pc-1427 | 11.92 | 7198 | 3.71 |
| down | pc-1415 | 1.20 | 5152 | 2.29 |
| down | pc-1416 | 0.04 | 3005 | 0.01 |
| down | pc-1423 | 0.56 | 5384 | 0.98 |
| down | pc-1424 | 0.02 | 3176 | 0.01 |
| down | pc-1426 | 0.30 | 2756 | 4.73 |
| down | pc-1427 | 11.93 | 7226 | 7.89 |
| recovering | pc-1415 | 1.03 | 5116 | 1.90 |
| recovering | pc-1416 | 0.61 | 3368 | 1.67 |
| recovering | pc-1423 | 0.47 | 5548 | 0.68 |
| recovering | pc-1424 | 0.84 | 3558 | 1.48 |
| recovering | pc-1426 | 0.21 | 2695 | 0.63 |
| recovering | pc-1427 | 11.93 | 7279 | 3.67 |
| after | pc-1415 | 0.92 | 5167 | 1.83 |
| after | pc-1416 | 0.47 | 3619 | 0.48 |
| after | pc-1423 | 0.41 | 5427 | 0.49 |
| after | pc-1424 | 0.51 | 4037 | 0.48 |
| after | pc-1426 | 0.23 | 2736 | 0.63 |
| after | pc-1427 | 11.88 | 7243 | 3.68 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| before the fault | 0.22 | 2701 |
| down | 0.30 | 2756 |
| recovering | 0.21 | 2695 |
| after | 0.23 | 2736 |

Every computer and container, window by window, is in resources.csv.

## Readiness and routing (§3.3)

|  | Ready instances (probe) | Routing pool (gateway) |
|---|---|---|
| Size before the fault → while down | 4 → 2 | 4 → 2 |
| First left (s after the kill) | 5.305 | 5.129 |
| All failed ones left (s after the kill) | 7.057 | 6.856 |
| First back (s after healthy) | -3.706 | -6.008 |
| All back (s after healthy) | -1.454 | -1.541 |

Kill: the first kill started; healthy: the last failed machine passed its health checks again. A negative delay means the pool changed before that moment.

The gateway logs its routing pool only when it changes, and its log of this run records no change before the kill: the routing pool before the fault is the 4 backends that answered searches through the gateway in the 30 s before the kill (10.22.146.79:7000, 10.22.146.80:7000, 10.22.146.87:7000, 10.22.146.88:7000).

## Integrity (§5.3)

| Books | reconcile-during | reconcile-after |
|---|---|---|
| books | 1200 | 1200 |
| lost | 0 | 0 |
| corrupt | 0 | 0 |
| duplicated | 0 | 0 |
| unpublished | 0 | 0 |
| not_visible | 0 | 0 |
| inaccessible | 0 | 0 |
| stale | 0 | 0 |
| failed | 0 | 0 |
| in_progress | 0 | 0 |
| intact | 1200 | 1200 |
| retried_tasks | 12 | 12 |
| stored_books | 1200 | 1200 |
| unlisted | 0 | 0 |
| unchecked_digests | 0 | 0 |

Tasks with more than one attempt (reconcile-after): 12.

| kind | book_id | attempts | state | owner | claimed_at | completed_at | last_error |
|---|---|---|---|---|---|---|---|
| index | 21198 | 2 | done | pc-1416 | 2026-12-11T09:34:54.926Z | 2026-12-11T09:34:57.241Z | write book 21198 to the index: index version 1: drop previous postings of book 21198: write exception: write errors: [Write results unavailable from 10.22.146.79:27018 :: caused by :: futurize :: caused by :: Connection reset by peer] |
| index | 22148 | 2 | done | pc-1424 | 2026-12-11T09:34:54.974Z | 2026-12-11T09:34:56.658Z | write book 22148 to the index: index version 1: drop previous postings of book 22148: write exception: write errors: [Write results unavailable from 10.22.146.79:27018 :: caused by :: futurize :: caused by :: Connection closed by peer] |
| index | 22215 | 2 | done | pc-1415 | 2026-12-11T09:34:54.975Z | 2026-12-11T09:34:57.374Z | write book 22215 to the index: index version 1: drop previous postings of book 22215: write exception: write errors: [Write results unavailable from 10.22.146.79:27018 :: caused by :: futurize :: caused by :: Connection reset by peer] |
| index | 23193 | 2 | done | pc-1423 | 2026-12-11T09:49:30.247Z | 2026-12-11T09:49:34.314Z |  |
| index | 33672 | 2 | done | pc-1423 | 2026-12-11T09:49:30.263Z | 2026-12-11T09:49:31.672Z |  |
| index | 54188 | 2 | done | pc-1423 | 2026-12-11T09:49:30.35Z | 2026-12-11T09:49:34.47Z |  |
| index | 54514 | 2 | done | pc-1423 | 2026-12-11T09:49:30.373Z | 2026-12-11T09:49:34.476Z |  |
| index | 59870 | 2 | done | pc-1423 | 2026-12-11T09:49:30.397Z | 2026-12-11T09:49:35.013Z |  |
| index | 66342 | 2 | done | pc-1423 | 2026-12-11T09:49:30.406Z | 2026-12-11T09:49:34.322Z |  |
| index | 68315 | 2 | done | pc-1415 | 2026-12-11T09:49:30.428Z | 2026-12-11T09:49:34.417Z |  |
| index | 70843 | 2 | done | pc-1415 | 2026-12-11T09:49:30.389Z | 2026-12-11T09:49:31.348Z |  |
| index | 78894 | 2 | done | pc-1415 | 2026-12-11T09:49:30.417Z | 2026-12-11T09:49:32.638Z |  |

Books not intact (reconcile-after): 0.

## Batch fault-2 (freshness)

|  |  |
|---|---|
| Submitted (s) | 59.038 |
| Visible everywhere (s) | 94.123 |
| books | 20 |
| ingested | 20 |
| indexed | 20 |
| visible_on_all | 20 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 1ms |
| freshness_p95 | 24ms |
| freshness_max | 51ms |
| ingest_books_per_second | 37.18 |
| index_postings_per_second | 3464 |
| probe_queries | 127 |
| probe_query_errors | 47 |

