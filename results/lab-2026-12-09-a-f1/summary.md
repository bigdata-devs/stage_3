# Run lab-2026-12-09-a-f1

|  |  |
|---|---|
| Block | fault, batch fault-1 |
| Failed machines | pc-1424 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-09T13:56:42.000Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 fault | -29.997 | 518.819 | 0 |
| control batch | 0.005 | 480.159 | 0 |
| control reconcile-during | 150.007 | 154.776 | 0 |
| control reconcile-after | 587.338 | 591.262 | 0 |

## Threads per worker (§2.1)

| Machine | Node | Roles | Ingest claim loops (-workers) | Index concurrency (-max-concurrent-updates) | GOMAXPROCS | CPUs |
|---|---|---|---|---|---|---|
| pc-1415 | pc-1415 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1416 | pc-1416 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1423 | pc-1423 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 8 | 8 |

One process per worker; each search request runs on its own goroutine. Last start of each worker.

## Fault

| Machine | Planned kill | Kill started | Killed containers | Restore started | Healthy | Down for (s) |
|---|---|---|---|---|---|---|
| pc-1424 | — | 116.044 | boogle-pc-1424-worker-1, boogle-pc-1424-consul-1, boogle-pc-1424-mongo-1 | 198.478 | 204.672 | 88.628 |

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| before the fault | 0.000 | 116.044 | 116.0 | 23561.2 | 2734133 | 0 | 0 | 0.00 | 0.7 | 1.4 | 216.3 | 6 | 8954 |
| down | 116.044 | 198.478 | 82.4 | 23407.6 | 1929581 | 0 | 0 | 0.00 | 0.7 | 1.4 | 27.2 | 11 | 0 |
| recovering | 198.478 | 204.672 | 6.2 | 23645.5 | 146460 | 0 | 0 | 0.00 | 0.7 | 1.5 | 21.2 | 5 | 0 |
| after | 204.672 | 490.220 | 285.5 | 23049.9 | 6581845 | 0 | 0 | 0.00 | 0.7 | 1.5 | 29.9 | 0 | 0 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: 2 s in 2 periods: [116, 116] [198, 198]

- Seconds with a stale answer (an older snapshot than one already served; Design A): 2 s in 1 periods: [103, 104]

Retried searches by the instance tried first: 4.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.79:7000 | 18 |
| 10.22.146.80:7000 | 10 |
| 10.22.146.87:7000 | 7 |
| 10.22.146.88:7000 | 24 |

The gateway logs whole seconds: its counts per window start at the second the window starts in. k6 counts a retried search that ended well as answered.

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | 5 | 12.62 | 29280 | 224.11 |
| down | 5 | 11.49 | 24934 | 217.05 |
| recovering | 5 | 12.26 | 25477 | 223.59 |
| after | 5 | 11.49 | 25470 | 209.16 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | pc-1415 | 2.55 | 3176 | 17.83 |
| before the fault | pc-1416 | 2.49 | 3269 | 17.85 |
| before the fault | pc-1423 | 2.79 | 7547 | 21.34 |
| before the fault | pc-1424 | 2.76 | 7679 | 17.84 |
| before the fault | pc-1426 | 9.14 | 4940 | 72.36 |
| before the fault | pc-1427 | 2.03 | 7608 | 149.26 |
| down | pc-1415 | 3.23 | 3185 | 22.98 |
| down | pc-1416 | 3.16 | 3260 | 22.81 |
| down | pc-1423 | 3.22 | 7479 | 22.75 |
| down | pc-1424 | 0.14 | 3415 | 0.01 |
| down | pc-1426 | 9.26 | 6094 | 77.29 |
| down | pc-1427 | 1.74 | 7596 | 148.51 |
| recovering | pc-1415 | 2.97 | 3197 | 18.75 |
| recovering | pc-1416 | 3.08 | 3250 | 21.75 |
| recovering | pc-1423 | 3.13 | 7478 | 21.82 |
| recovering | pc-1424 | 1.20 | 4007 | 9.75 |
| recovering | pc-1426 | 9.35 | 6669 | 75.77 |
| recovering | pc-1427 | 1.88 | 7546 | 151.53 |
| after | pc-1415 | 2.50 | 3166 | 17.00 |
| after | pc-1416 | 2.42 | 3231 | 17.19 |
| after | pc-1423 | 2.50 | 7485 | 17.10 |
| after | pc-1424 | 2.42 | 3967 | 17.27 |
| after | pc-1426 | 9.86 | 9988 | 71.01 |
| after | pc-1427 | 1.64 | 7622 | 140.59 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| before the fault | 9.14 | 4940 |
| down | 9.26 | 6094 |
| recovering | 9.35 | 6669 |
| after | 9.86 | 9988 |

Every computer and container, window by window, is in resources.csv.

## Readiness and routing (§3.3)

|  | Ready instances (probe) | Routing pool (gateway) |
|---|---|---|
| Size before the fault → while down | 4 → 3 | 4 → 3 |
| First left (s after the kill) | 7.631 | 7.390 |
| All failed ones left (s after the kill) | 7.631 | 7.390 |
| First back (s after healthy) | -2.791 | -5.816 |
| All back (s after healthy) | -2.791 | -5.816 |

Kill: the first kill started; healthy: the last failed machine passed its health checks again. A negative delay means the pool changed before that moment.

## Integrity (§5.3)

| Books | reconcile-during | reconcile-after |
|---|---|---|
| books | 1075 | 1075 |
| lost | 0 | 0 |
| corrupt | 0 | 0 |
| duplicated | 0 | 0 |
| unpublished | 0 | 0 |
| not_visible | 0 | 0 |
| inaccessible | 0 | 0 |
| stale | 0 | 0 |
| failed | 0 | 0 |
| in_progress | 0 | 0 |
| intact | 1075 | 1075 |
| retried_tasks | 15 | 15 |
| stored_books | 1075 | 1075 |
| unlisted | 0 | 0 |
| unchecked_digests | 0 | 0 |

Tasks with more than one attempt (reconcile-after): 15.

| kind | book_id | attempts | state | owner | claimed_at | completed_at | last_error |
|---|---|---|---|---|---|---|---|
| index | 10825 | 2 | done | pc-1423 | 2026-12-09T13:22:19.634Z | 2026-12-09T13:22:22.077Z |  |
| index | 11321 | 2 | done | pc-1423 | 2026-12-09T13:22:19.81Z | 2026-12-09T13:22:21.098Z |  |
| index | 11766 | 2 | done | pc-1423 | 2026-12-09T13:22:19.832Z | 2026-12-09T13:22:22.458Z |  |
| index | 11771 | 2 | done | pc-1423 | 2026-12-09T13:22:20.037Z | 2026-12-09T13:22:23.223Z |  |
| index | 11842 | 2 | done | pc-1424 | 2026-12-09T13:22:19.952Z | 2026-12-09T13:22:22.396Z |  |
| index | 12035 | 2 | done | pc-1416 | 2026-12-09T13:22:19.95Z | 2026-12-09T13:22:21.337Z |  |
| index | 12407 | 2 | done | pc-1424 | 2026-12-09T13:22:19.833Z | 2026-12-09T13:22:19.938Z |  |
| index | 12459 | 2 | done | pc-1416 | 2026-12-09T13:22:19.955Z | 2026-12-09T13:22:21.601Z |  |
| ingest | 15450 | 2 | done | pc-1423 | 2026-12-09T13:22:19.839Z | 2026-12-09T13:22:19.923Z |  |
| ingest | 16034 | 2 | done | pc-1423 | 2026-12-09T13:22:20.07Z | 2026-12-09T13:22:20.106Z |  |
| ingest | 16234 | 2 | done | pc-1423 | 2026-12-09T13:22:20.127Z | 2026-12-09T13:22:20.199Z |  |
| ingest | 16828 | 2 | done | pc-1423 | 2026-12-09T13:22:20.218Z | 2026-12-09T13:22:20.308Z |  |
| ingest | 17174 | 2 | done | pc-1424 | 2026-12-09T13:22:20.308Z | 2026-12-09T13:22:20.401Z |  |
| ingest | 17177 | 2 | done | pc-1424 | 2026-12-09T13:22:20.308Z | 2026-12-09T13:22:20.373Z |  |
| ingest | 17406 | 2 | done | pc-1416 | 2026-12-09T13:22:20.309Z | 2026-12-09T13:22:20.39Z |  |

Books not intact (reconcile-after): 0.

## Batch fault-1 (freshness)

|  |  |
|---|---|
| Submitted (s) | 59.020 |
| Visible everywhere (s) | 105.381 |
| books | 20 |
| ingested | 20 |
| indexed | 20 |
| visible_on_all | 20 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 44.61s |
| freshness_p95 | 45.361s |
| freshness_max | 45.611s |
| ingest_books_per_second | 38.91 |
| index_postings_per_second | 46815 |
| probe_queries | 2932 |
| probe_query_errors | 0 |

