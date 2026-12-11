# Run lab-2026-12-10-a-f2

|  |  |
|---|---|
| Block | fault, batch fault-2 |
| Failed machines | pc-1424, pc-1416 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T17:46:47.000Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 fault | -29.997 | 508.236 | 0 |
| control batch | 0.014 | 480.254 | 0 |
| control reconcile-during | 150.025 | 155.218 | 0 |
| control reconcile-after | 576.267 | 580.546 | 0 |

## Threads per worker (§2.1)

| Machine | Node | Roles | Ingest claim loops (-workers) | Index concurrency (-max-concurrent-updates) | GOMAXPROCS | CPUs |
|---|---|---|---|---|---|---|
| pc-1416 | pc-1416 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 8 | 8 |

One process per worker; each search request runs on its own goroutine. Last start of each worker.

## Fault

| Machine | Planned kill | Kill started | Killed containers | Restore started | Healthy | Down for (s) |
|---|---|---|---|---|---|---|
| pc-1416 | 60.000 | 60.003 | boogle-pc-1416-worker-1, boogle-pc-1416-consul-1 | 180.003 | 185.487 | 125.484 |
| pc-1424 | 60.000 | 60.003 | boogle-pc-1424-worker-1, boogle-pc-1424-consul-1, boogle-pc-1424-mongo-1 | 180.003 | 186.234 | 126.231 |

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| before the fault | 0.000 | 60.003 | 60.0 | 24183.7 | 1451093 | 0 | 0 | 0.00 | 0.7 | 1.3 | 223.3 | 0 | 0 |
| down | 60.003 | 180.003 | 120.0 | 21953.4 | 2634406 | 0 | 0 | 0.00 | 0.8 | 1.7 | 212.8 | 20 | 16871 |
| recovering | 180.003 | 186.234 | 6.2 | 23883.9 | 148821 | 0 | 0 | 0.00 | 0.7 | 1.4 | 17.9 | 10 | 0 |
| after | 186.234 | 490.227 | 304.0 | 23964.2 | 7284944 | 0 | 0 | 0.00 | 0.7 | 1.3 | 28.5 | 0 | 0 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: 3 s in 3 periods: [60, 60] [66, 66] [180, 180]

- Seconds with a stale answer (an older snapshot than one already served; Design A): 2 s in 2 periods: [110, 110] [146, 146]

Searches the gateway retried on another instance in the windows above: 30.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.80:7000 | 19 |
| 10.22.146.88:7000 | 11 |

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | 5 | 12.38 | 27165 | 223.27 |
| down | 5 | 11.45 | 26296 | 223.71 |
| recovering | 5 | 13.72 | 27558 | 241.89 |
| after | 5 | 12.37 | 27346 | 221.14 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | pc-1415 | 2.67 | 3510 | 18.19 |
| before the fault | pc-1416 | 2.66 | 3374 | 18.17 |
| before the fault | pc-1423 | 2.70 | 7860 | 18.29 |
| before the fault | pc-1424 | 2.63 | 4444 | 18.29 |
| before the fault | pc-1426 | 9.27 | 4232 | 75.39 |
| before the fault | pc-1427 | 1.70 | 7975 | 150.33 |
| down | pc-1415 | 4.69 | 3794 | 37.20 |
| down | pc-1416 | 0.04 | 2959 | 0.00 |
| down | pc-1423 | 4.76 | 8174 | 37.36 |
| down | pc-1424 | 0.02 | 3397 | 0.00 |
| down | pc-1426 | 7.96 | 4513 | 72.29 |
| down | pc-1427 | 1.94 | 7973 | 149.14 |
| recovering | pc-1415 | 3.98 | 3654 | 25.40 |
| recovering | pc-1416 | 1.62 | 3376 | 17.35 |
| recovering | pc-1423 | 3.42 | 7956 | 19.43 |
| recovering | pc-1424 | 2.88 | 4563 | 19.38 |
| recovering | pc-1426 | 7.81 | 4181 | 79.80 |
| recovering | pc-1427 | 1.82 | 8009 | 160.34 |
| after | pc-1415 | 2.68 | 3594 | 17.91 |
| after | pc-1416 | 2.63 | 3317 | 18.08 |
| after | pc-1423 | 2.71 | 7905 | 17.91 |
| after | pc-1424 | 2.67 | 4505 | 18.06 |
| after | pc-1426 | 9.34 | 7332 | 74.39 |
| after | pc-1427 | 1.68 | 8025 | 149.17 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| before the fault | 9.27 | 4232 |
| down | 7.96 | 4513 |
| recovering | 7.81 | 4181 |
| after | 9.34 | 7332 |

Every computer and container, window by window, is in resources.csv.

## Readiness and routing (§3.3)

|  | Ready instances (probe) | Routing pool (gateway) |
|---|---|---|
| Size before the fault → while down | 4 → 2 | 4 → 2 |
| First left (s after the kill) | 6.033 | 6.245 |
| All failed ones left (s after the kill) | 11.043 | 10.800 |
| First back (s after healthy) | -5.676 | -5.865 |
| All back (s after healthy) | -3.673 | -5.853 |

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
| retried_tasks | 11 | 11 |
| stored_books | 1200 | 1200 |
| unlisted | 0 | 0 |
| unchecked_digests | 0 | 0 |

Tasks with more than one attempt (reconcile-after): 11.

| kind | book_id | attempts | state | owner | claimed_at | completed_at | last_error |
|---|---|---|---|---|---|---|---|
| index | 5314 | 2 | done | pc-1415 | 2026-12-10T17:48:16.973Z | 2026-12-10T17:48:17.992Z |  |
| index | 12780 | 2 | done | pc-1423 | 2026-12-10T17:21:39.207Z | 2026-12-10T17:21:40.732Z |  |
| index | 21096 | 2 | done | pc-1415 | 2026-12-10T17:48:16.328Z | 2026-12-10T17:48:17.28Z |  |
| index | 21553 | 2 | done | pc-1415 | 2026-12-10T17:21:39.207Z | 2026-12-10T17:21:40.278Z |  |
| index | 23193 | 2 | done | pc-1423 | 2026-12-10T17:48:16.341Z | 2026-12-10T17:48:17.487Z |  |
| index | 33672 | 2 | done | pc-1415 | 2026-12-10T17:48:16.419Z | 2026-12-10T17:48:17.043Z |  |
| index | 45075 | 2 | done | pc-1423 | 2026-12-10T17:21:39.818Z | 2026-12-10T17:21:40.618Z |  |
| index | 56441 | 2 | done | pc-1423 | 2026-12-10T17:21:39.819Z | 2026-12-10T17:21:40.921Z |  |
| index | 66342 | 2 | done | pc-1423 | 2026-12-10T17:48:16.687Z | 2026-12-10T17:48:17.635Z |  |
| index | 68315 | 2 | done | pc-1415 | 2026-12-10T17:48:16.972Z | 2026-12-10T17:48:17.977Z |  |
| index | 78894 | 2 | done | pc-1415 | 2026-12-10T17:48:16.617Z | 2026-12-10T17:48:17.345Z |  |

Books not intact (reconcile-after): 0.

## Batch fault-2 (freshness)

|  |  |
|---|---|
| Submitted (s) | 59.016 |
| Visible everywhere (s) | 146.975 |
| books | 20 |
| ingested | 20 |
| indexed | 20 |
| visible_on_all | 20 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 51.118s |
| freshness_p95 | 56.385s |
| freshness_max | 56.635s |
| ingest_books_per_second | 39.12 |
| index_postings_per_second | 3791 |
| probe_queries | 2939 |
| probe_query_errors | 71 |

