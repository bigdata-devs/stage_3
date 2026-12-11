# Run lab-2026-12-10-b-f1

|  |  |
|---|---|
| Block | fault, batch fault-1 |
| Failed machines | pc-1424 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T19:52:09.000Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 fault | -29.997 | 492.557 | 0 |
| control batch | 0.003 | 480.276 | 0 |
| control reconcile-during | 150.002 | 155.191 | 0 |
| control reconcile-after | 493.109 | 497.269 | 0 |

## Threads per worker (§2.1)

| Machine | Node | Roles | Ingest claim loops (-workers) | Index concurrency (-max-concurrent-updates) | GOMAXPROCS | CPUs |
|---|---|---|---|---|---|---|
| pc-1423 | pc-1423 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 8 | 8 |

One process per worker; each search request runs on its own goroutine. Last start of each worker.

## Fault

| Machine | Planned kill | Kill started | Killed containers | Restore started | Healthy | Down for (s) |
|---|---|---|---|---|---|---|
| pc-1424 | 60.000 | 60.003 | boogle-pc-1424-worker-1, boogle-pc-1424-consul-1, boogle-pc-1424-mongos-1, boogle-pc-1424-mongo-1, boogle-pc-1424-mongo-config-1 | 180.003 | 186.589 | 126.586 |

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| before the fault | 0.000 | 60.003 | 60.0 | 197.0 | 11823 | 0 | 0 | 0.00 | 130.7 | 211.6 | 380.2 | 0 | 0 |
| down | 60.003 | 180.003 | 120.0 | 189.5 | 22744 | 0 | 0 | 0.00 | 134.7 | 218.8 | 649.7 | 6 | 0 |
| recovering | 180.003 | 186.589 | 6.6 | 200.3 | 1319 | 0 | 0 | 0.00 | 129.5 | 208.6 | 271.5 | 3 | 0 |
| after | 186.589 | 492.207 | 305.6 | 186.1 | 56869 | 0 | 0 | 0.00 | 136.5 | 218.8 | 373.3 | 0 | 0 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: 2 s in 2 periods: [60, 60] [180, 180]

- Seconds with a stale answer (an older snapshot than one already served; Design A): none.

Searches the gateway retried on another instance in the windows above: 9.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.88:7000 | 9 |

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | 5 | 14.38 | 29462 | 7.82 |
| down | 5 | 14.37 | 27198 | 11.40 |
| recovering | 5 | 14.85 | 28259 | 7.87 |
| after | 5 | 14.34 | 27786 | 7.04 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | pc-1415 | 1.00 | 5020 | 2.07 |
| before the fault | pc-1416 | 0.45 | 5187 | 0.61 |
| before the fault | pc-1423 | 0.55 | 5493 | 0.65 |
| before the fault | pc-1424 | 0.45 | 5970 | 0.65 |
| before the fault | pc-1426 | 0.25 | 2936 | 0.62 |
| before the fault | pc-1427 | 11.93 | 7793 | 3.85 |
| down | pc-1415 | 1.19 | 5064 | 2.09 |
| down | pc-1416 | 0.56 | 5203 | 0.72 |
| down | pc-1423 | 0.64 | 5599 | 0.69 |
| down | pc-1424 | 0.04 | 3574 | 0.01 |
| down | pc-1426 | 0.31 | 2965 | 4.52 |
| down | pc-1427 | 11.93 | 7758 | 7.89 |
| recovering | pc-1415 | 0.94 | 5050 | 2.02 |
| recovering | pc-1416 | 0.48 | 5283 | 0.64 |
| recovering | pc-1423 | 0.56 | 5728 | 0.69 |
| recovering | pc-1424 | 0.95 | 4381 | 0.52 |
| recovering | pc-1426 | 0.23 | 2969 | 0.69 |
| recovering | pc-1427 | 11.92 | 7817 | 4.00 |
| after | pc-1415 | 1.07 | 5093 | 1.83 |
| after | pc-1416 | 0.43 | 5180 | 0.47 |
| after | pc-1423 | 0.54 | 5615 | 0.50 |
| after | pc-1424 | 0.41 | 4162 | 0.49 |
| after | pc-1426 | 0.24 | 2987 | 0.65 |
| after | pc-1427 | 11.88 | 7737 | 3.74 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| before the fault | 0.25 | 2936 |
| down | 0.31 | 2965 |
| recovering | 0.23 | 2969 |
| after | 0.24 | 2987 |

Every computer and container, window by window, is in resources.csv.

## Readiness and routing (§3.3)

|  | Ready instances (probe) | Routing pool (gateway) |
|---|---|---|
| Size before the fault → while down | 4 → 3 | 4 → 3 |
| First left (s after the kill) | 6.309 | 6.110 |
| All failed ones left (s after the kill) | 6.309 | 6.110 |
| First back (s after healthy) | -2.265 | -6.169 |
| All back (s after healthy) | -2.265 | -6.169 |

Kill: the first kill started; healthy: the last failed machine passed its health checks again. A negative delay means the pool changed before that moment.

## Integrity (§5.3)

| Books | reconcile-during | reconcile-after |
|---|---|---|
| books | 1110 | 1110 |
| lost | 0 | 0 |
| corrupt | 0 | 0 |
| duplicated | 0 | 0 |
| unpublished | 0 | 0 |
| not_visible | 0 | 0 |
| inaccessible | 0 | 0 |
| stale | 0 | 0 |
| failed | 0 | 0 |
| in_progress | 0 | 0 |
| intact | 1110 | 1110 |
| retried_tasks | 3 | 3 |
| stored_books | 1110 | 1110 |
| unlisted | 0 | 0 |
| unchecked_digests | 0 | 0 |

Tasks with more than one attempt (reconcile-after): 3.

| kind | book_id | attempts | state | owner | claimed_at | completed_at | last_error |
|---|---|---|---|---|---|---|---|
| index | 24967 | 2 | done | pc-1423 | 2026-12-10T19:53:38.143Z | 2026-12-10T19:53:39.451Z |  |
| index | 66337 | 2 | done | pc-1424 | 2026-12-10T19:01:43.483Z | 2026-12-10T19:01:49.91Z | write book 66337 to the index: index version 1: drop previous postings of book 66337: write exception: write errors: [Write results unavailable from 10.22.146.79:27018 :: caused by :: futurize :: caused by :: Connection closed by peer] |
| index | 66426 | 2 | done | pc-1424 | 2026-12-10T19:01:43.483Z | 2026-12-10T19:01:45.011Z | write book 66426 to the index: index version 1: drop previous postings of book 66426: write exception: write errors: [Write results unavailable from 10.22.146.79:27018 :: caused by :: futurize :: caused by :: Connection closed by peer] |

Books not intact (reconcile-after): 0.

## Batch fault-1 (freshness)

|  |  |
|---|---|
| Submitted (s) | 59.037 |
| Visible everywhere (s) | 90.608 |
| books | 20 |
| ingested | 20 |
| indexed | 20 |
| visible_on_all | 20 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 2ms |
| freshness_p95 | 36ms |
| freshness_max | 42ms |
| ingest_books_per_second | 37.50 |
| index_postings_per_second | 3749 |
| probe_queries | 105 |
| probe_query_errors | 25 |

