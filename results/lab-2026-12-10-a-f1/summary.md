# Run lab-2026-12-10-a-f1

|  |  |
|---|---|
| Block | fault, batch fault-1 |
| Failed machines | pc-1424 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T17:20:10.000Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 fault | -29.997 | 507.771 | 0 |
| control batch | 0.006 | 480.250 | 0 |
| control reconcile-during | 150.006 | 155.097 | 0 |
| control reconcile-after | 576.716 | 580.931 | 0 |

## Threads per worker (§2.1)

| Machine | Node | Roles | Ingest claim loops (-workers) | Index concurrency (-max-concurrent-updates) | GOMAXPROCS | CPUs |
|---|---|---|---|---|---|---|
| pc-1415 | pc-1415 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1423 | pc-1423 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 8 | 8 |

One process per worker; each search request runs on its own goroutine. Last start of each worker.

## Fault

| Machine | Planned kill | Kill started | Killed containers | Restore started | Healthy | Down for (s) |
|---|---|---|---|---|---|---|
| pc-1424 | 60.000 | 60.002 | boogle-pc-1424-worker-1, boogle-pc-1424-consul-1, boogle-pc-1424-mongo-1 | 180.003 | 186.221 | 126.219 |

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| before the fault | 0.000 | 60.002 | 60.0 | 24004.5 | 1440316 | 0 | 0 | 0.00 | 0.7 | 1.3 | 210.9 | 0 | 0 |
| down | 60.002 | 180.003 | 120.0 | 22056.0 | 2646738 | 0 | 0 | 0.00 | 0.8 | 1.8 | 212.1 | 6 | 22453 |
| recovering | 180.003 | 186.221 | 6.2 | 24923.8 | 154976 | 0 | 0 | 0.00 | 0.7 | 1.3 | 16.6 | 6 | 0 |
| after | 186.221 | 490.217 | 304.0 | 24059.1 | 7313882 | 0 | 0 | 0.00 | 0.7 | 1.3 | 47.4 | 0 | 0 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: 2 s in 2 periods: [60, 60] [180, 180]

- Seconds with a stale answer (an older snapshot than one already served; Design A): 3 s in 2 periods: [108, 108] [144, 145]

Searches the gateway retried on another instance in the windows above: 12.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.88:7000 | 12 |

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | 5 | 16.27 | 30596 | 221.15 |
| down | 5 | 15.97 | 26599 | 225.21 |
| recovering | 5 | 14.57 | 26850 | 237.78 |
| after | 5 | 13.39 | 27095 | 221.30 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | pc-1415 | 5.39 | 3705 | 16.35 |
| before the fault | pc-1416 | 2.75 | 3256 | 18.71 |
| before the fault | pc-1423 | 2.81 | 7685 | 18.50 |
| before the fault | pc-1424 | 2.66 | 8015 | 18.81 |
| before the fault | pc-1426 | 9.10 | 4007 | 74.87 |
| before the fault | pc-1427 | 2.66 | 7935 | 148.80 |
| down | pc-1415 | 5.97 | 3985 | 23.13 |
| down | pc-1416 | 3.62 | 3458 | 27.79 |
| down | pc-1423 | 3.59 | 7826 | 24.27 |
| down | pc-1424 | 0.09 | 3350 | 0.00 |
| down | pc-1426 | 7.76 | 4216 | 72.51 |
| down | pc-1427 | 2.71 | 7979 | 150.02 |
| recovering | pc-1415 | 3.17 | 3727 | 19.65 |
| recovering | pc-1416 | 3.08 | 3318 | 19.61 |
| recovering | pc-1423 | 3.43 | 7884 | 23.26 |
| recovering | pc-1424 | 2.09 | 4017 | 13.80 |
| recovering | pc-1426 | 8.18 | 4173 | 80.14 |
| recovering | pc-1427 | 2.80 | 7903 | 161.45 |
| after | pc-1415 | 2.75 | 3536 | 18.05 |
| after | pc-1416 | 2.75 | 3301 | 18.09 |
| after | pc-1423 | 2.82 | 7815 | 17.90 |
| after | pc-1424 | 2.76 | 4489 | 18.11 |
| after | pc-1426 | 9.27 | 7159 | 75.01 |
| after | pc-1427 | 2.30 | 7954 | 149.14 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| before the fault | 9.10 | 4007 |
| down | 7.76 | 4216 |
| recovering | 8.18 | 4173 |
| after | 9.27 | 7159 |

Every computer and container, window by window, is in resources.csv.

## Readiness and routing (§3.3)

|  | Ready instances (probe) | Routing pool (gateway) |
|---|---|---|
| Size before the fault → while down | 4 → 3 | 4 → 3 |
| First left (s after the kill) | 6.031 | 5.798 |
| All failed ones left (s after the kill) | 6.031 | 5.798 |
| First back (s after healthy) | -5.659 | -5.815 |
| All back (s after healthy) | -5.659 | -5.815 |

Kill: the first kill started; healthy: the last failed machine passed its health checks again. A negative delay means the pool changed before that moment.

## Integrity (§5.3)

| Books | reconcile-during | reconcile-after |
|---|---|---|
| books | 1180 | 1180 |
| lost | 0 | 0 |
| corrupt | 0 | 0 |
| duplicated | 0 | 0 |
| unpublished | 0 | 0 |
| not_visible | 0 | 0 |
| inaccessible | 0 | 0 |
| stale | 0 | 0 |
| failed | 0 | 0 |
| in_progress | 0 | 0 |
| intact | 1180 | 1180 |
| retried_tasks | 4 | 4 |
| stored_books | 1180 | 1180 |
| unlisted | 0 | 0 |
| unchecked_digests | 0 | 0 |

Tasks with more than one attempt (reconcile-after): 4.

| kind | book_id | attempts | state | owner | claimed_at | completed_at | last_error |
|---|---|---|---|---|---|---|---|
| index | 12780 | 2 | done | pc-1423 | 2026-12-10T17:21:39.207Z | 2026-12-10T17:21:40.732Z |  |
| index | 21553 | 2 | done | pc-1415 | 2026-12-10T17:21:39.207Z | 2026-12-10T17:21:40.278Z |  |
| index | 45075 | 2 | done | pc-1423 | 2026-12-10T17:21:39.818Z | 2026-12-10T17:21:40.618Z |  |
| index | 56441 | 2 | done | pc-1423 | 2026-12-10T17:21:39.819Z | 2026-12-10T17:21:40.921Z |  |

Books not intact (reconcile-after): 0.

## Batch fault-1 (freshness)

|  |  |
|---|---|
| Submitted (s) | 59.016 |
| Visible everywhere (s) | 145.974 |
| books | 20 |
| ingested | 20 |
| indexed | 20 |
| visible_on_all | 20 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 49.124s |
| freshness_p95 | 55.138s |
| freshness_max | 55.638s |
| ingest_books_per_second | 39.21 |
| index_postings_per_second | 3690 |
| probe_queries | 4204 |
| probe_query_errors | 28 |

