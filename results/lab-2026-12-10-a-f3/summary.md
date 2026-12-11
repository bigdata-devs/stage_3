# Run lab-2026-12-10-a-f3

|  |  |
|---|---|
| Block | fault, batch fault-3 |
| Failed machines | pc-1424, pc-1415, pc-1416 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T18:07:19.000Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 fault | -29.997 | 507.048 | 0 |
| control batch | 0.004 | 480.326 | 0 |
| control reconcile-during | 150.004 | 155.518 | 0 |
| control reconcile-after | 572.134 | 576.503 | 0 |

## Threads per worker (§2.1)

| Machine | Node | Roles | Ingest claim loops (-workers) | Index concurrency (-max-concurrent-updates) | GOMAXPROCS | CPUs |
|---|---|---|---|---|---|---|
| pc-1415 | pc-1415 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1416 | pc-1416 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 8 | 8 |

One process per worker; each search request runs on its own goroutine. Last start of each worker.

## Fault

| Machine | Planned kill | Kill started | Killed containers | Restore started | Healthy | Down for (s) |
|---|---|---|---|---|---|---|
| pc-1415 | 60.000 | 60.003 | boogle-pc-1415-worker-1, boogle-pc-1415-consul-1 | 180.002 | 185.440 | 125.437 |
| pc-1416 | 60.000 | 60.002 | boogle-pc-1416-worker-1, boogle-pc-1416-consul-1 | 180.003 | 185.541 | 125.539 |
| pc-1424 | 60.000 | 60.004 | boogle-pc-1424-worker-1, boogle-pc-1424-consul-1, boogle-pc-1424-mongo-1 | 180.003 | 186.189 | 126.185 |

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| before the fault | 0.000 | 60.002 | 60.0 | 24204.7 | 1452331 | 0 | 0 | 0.00 | 0.7 | 1.3 | 254.8 | 0 | 0 |
| down | 60.002 | 180.002 | 120.0 | 16520.0 | 1982408 | 2 | 0 | 0.00 | 0.9 | 3.6 | 512.8 | 44 | 5 |
| recovering | 180.002 | 186.189 | 6.2 | 21276.1 | 131637 | 2 | 0 | 0.00 | 0.8 | 3.0 | 22.4 | 27 | 0 |
| after | 186.189 | 490.229 | 304.0 | 23978.4 | 7290386 | 0 | 0 | 0.00 | 0.7 | 1.3 | 142.5 | 0 | 0 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: 2 s in 2 periods: [67, 67] [180, 180]

- Seconds with a search the gateway retried on another instance: 4 s in 4 periods: [60, 60] [67, 67] [69, 69] [180, 180]

- Seconds with a stale answer (an older snapshot than one already served; Design A): 1 s in 1 periods: [158, 158]

Searches the gateway retried on another instance in the windows above: 71.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.79:7000 | 30 |
| 10.22.146.80:7000 | 16 |
| 10.22.146.88:7000 | 25 |

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | 5 | 12.42 | 27625 | 222.96 |
| down | 5 | 8.47 | 26232 | 173.45 |
| recovering | 5 | 13.16 | 27452 | 254.97 |
| after | 5 | 12.73 | 27647 | 221.39 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | pc-1415 | 2.69 | 3761 | 18.26 |
| before the fault | pc-1416 | 2.58 | 3315 | 18.37 |
| before the fault | pc-1423 | 2.73 | 7901 | 18.17 |
| before the fault | pc-1424 | 2.64 | 4558 | 18.32 |
| before the fault | pc-1426 | 9.26 | 4191 | 75.64 |
| before the fault | pc-1427 | 1.78 | 8090 | 149.86 |
| down | pc-1415 | 0.03 | 3252 | 0.00 |
| down | pc-1416 | 0.02 | 2949 | 0.00 |
| down | pc-1423 | 6.80 | 8527 | 58.03 |
| down | pc-1424 | 0.08 | 3448 | 0.00 |
| down | pc-1426 | 5.48 | 3898 | 55.62 |
| down | pc-1427 | 1.54 | 8055 | 115.41 |
| recovering | pc-1415 | 2.09 | 3669 | 21.54 |
| recovering | pc-1416 | 1.81 | 3418 | 19.53 |
| recovering | pc-1423 | 5.38 | 8026 | 36.05 |
| recovering | pc-1424 | 2.18 | 4225 | 14.87 |
| recovering | pc-1426 | 6.43 | 4159 | 80.48 |
| recovering | pc-1427 | 1.72 | 8115 | 162.99 |
| after | pc-1415 | 2.74 | 3636 | 18.13 |
| after | pc-1416 | 2.70 | 3329 | 18.11 |
| after | pc-1423 | 2.79 | 8021 | 17.93 |
| after | pc-1424 | 2.84 | 4590 | 18.01 |
| after | pc-1426 | 9.30 | 7059 | 75.05 |
| after | pc-1427 | 1.66 | 8070 | 149.21 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| before the fault | 9.26 | 4191 |
| down | 5.48 | 3898 |
| recovering | 6.43 | 4159 |
| after | 9.30 | 7059 |

Every computer and container, window by window, is in resources.csv.

## Readiness and routing (§3.3)

|  | Ready instances (probe) | Routing pool (gateway) |
|---|---|---|
| Size before the fault → while down | 4 → 1 | 4 → 1 |
| First left (s after the kill) | 7.288 | 7.168 |
| All failed ones left (s after the kill) | 15.559 | 15.384 |
| First back (s after healthy) | -5.808 | -5.851 |
| All back (s after healthy) | -3.055 | -3.228 |

Kill: the first kill started; healthy: the last failed machine passed its health checks again. A negative delay means the pool changed before that moment.

The gateway logs its routing pool only when it changes, and its log of this run records no change before the kill: the routing pool before the fault is the 4 backends that answered searches through the gateway in the 30 s before the kill (10.22.146.79:7000, 10.22.146.80:7000, 10.22.146.87:7000, 10.22.146.88:7000).

## Integrity (§5.3)

| Books | reconcile-during | reconcile-after |
|---|---|---|
| books | 1220 | 1220 |
| lost | 0 | 0 |
| corrupt | 0 | 0 |
| duplicated | 0 | 0 |
| unpublished | 0 | 0 |
| not_visible | 0 | 0 |
| inaccessible | 0 | 0 |
| stale | 9 | 0 |
| failed | 0 | 0 |
| in_progress | 0 | 0 |
| intact | 1211 | 1220 |
| retried_tasks | 20 | 20 |
| stored_books | 1220 | 1220 |
| unlisted | 0 | 0 |
| unchecked_digests | 0 | 0 |

Tasks with more than one attempt (reconcile-after): 20.

| kind | book_id | attempts | state | owner | claimed_at | completed_at | last_error |
|---|---|---|---|---|---|---|---|
| index | 5314 | 2 | done | pc-1415 | 2026-12-10T17:48:16.973Z | 2026-12-10T17:48:17.992Z |  |
| index | 11357 | 2 | done | pc-1423 | 2026-12-10T18:08:49.976Z | 2026-12-10T18:08:51.094Z |  |
| index | 12780 | 2 | done | pc-1423 | 2026-12-10T17:21:39.207Z | 2026-12-10T17:21:40.732Z |  |
| index | 14540 | 2 | done | pc-1423 | 2026-12-10T18:08:48.731Z | 2026-12-10T18:08:50.12Z |  |
| index | 21096 | 2 | done | pc-1415 | 2026-12-10T17:48:16.328Z | 2026-12-10T17:48:17.28Z |  |
| index | 21553 | 2 | done | pc-1415 | 2026-12-10T17:21:39.207Z | 2026-12-10T17:21:40.278Z |  |
| index | 23193 | 2 | done | pc-1423 | 2026-12-10T17:48:16.341Z | 2026-12-10T17:48:17.487Z |  |
| index | 33672 | 2 | done | pc-1415 | 2026-12-10T17:48:16.419Z | 2026-12-10T17:48:17.043Z |  |
| index | 39866 | 2 | done | pc-1423 | 2026-12-10T18:08:48.82Z | 2026-12-10T18:08:50.358Z |  |
| index | 45075 | 2 | done | pc-1423 | 2026-12-10T17:21:39.818Z | 2026-12-10T17:21:40.618Z |  |
| index | 53263 | 2 | done | pc-1423 | 2026-12-10T18:08:48.877Z | 2026-12-10T18:08:50.452Z |  |
| index | 56441 | 2 | done | pc-1423 | 2026-12-10T17:21:39.819Z | 2026-12-10T17:21:40.921Z |  |
| index | 62905 | 2 | done | pc-1423 | 2026-12-10T18:08:48.686Z | 2026-12-10T18:08:50.225Z |  |
| index | 62964 | 2 | done | pc-1423 | 2026-12-10T18:08:48.737Z | 2026-12-10T18:08:49.933Z |  |
| index | 66342 | 2 | done | pc-1423 | 2026-12-10T17:48:16.687Z | 2026-12-10T17:48:17.635Z |  |
| index | 67338 | 2 | done | pc-1423 | 2026-12-10T18:08:48.786Z | 2026-12-10T18:08:50.296Z |  |
| index | 68315 | 2 | done | pc-1415 | 2026-12-10T17:48:16.972Z | 2026-12-10T17:48:17.977Z |  |
| index | 70731 | 2 | done | pc-1423 | 2026-12-10T18:08:48.885Z | 2026-12-10T18:08:51.335Z |  |
| index | 73953 | 2 | done | pc-1423 | 2026-12-10T18:08:48.877Z | 2026-12-10T18:08:51.086Z |  |
| index | 78894 | 2 | done | pc-1415 | 2026-12-10T17:48:16.617Z | 2026-12-10T17:48:17.345Z |  |

Books not intact (reconcile-after): 0.

## Batch fault-3 (freshness)

|  |  |
|---|---|
| Submitted (s) | 59.016 |
| Visible everywhere (s) | 158.847 |
| books | 20 |
| ingested | 20 |
| indexed | 20 |
| visible_on_all | 20 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 57.146s |
| freshness_p95 | 1m7.25s |
| freshness_max | 1m7.498s |
| ingest_books_per_second | 39.12 |
| index_postings_per_second | 3904 |
| probe_queries | 1834 |
| probe_query_errors | 132 |

