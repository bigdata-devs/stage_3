# Run lab-2026-12-09-a-f1-2

|  |  |
|---|---|
| Block | fault, batch fault-2 |
| Failed machines | pc-1424 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-09T14:34:23.000Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 fault | -29.997 | 510.892 | 0 |
| control batch | 0.003 | 480.167 | 0 |
| control reconcile-during | 150.004 | 154.913 | 0 |
| control reconcile-after | 580.103 | 584.084 | 0 |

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
| pc-1424 | 60.000 | 60.003 | boogle-pc-1424-worker-1, boogle-pc-1424-consul-1, boogle-pc-1424-mongo-1 | 180.003 | 186.245 | 126.242 |

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| before the fault | 0.000 | 60.003 | 60.0 | 24001.2 | 1440146 | 0 | 0 | 0.00 | 0.7 | 1.3 | 215.4 | 6 | 0 |
| down | 60.003 | 180.003 | 120.0 | 22502.4 | 2700293 | 0 | 0 | 0.00 | 0.7 | 1.6 | 213.1 | 11 | 11346 |
| recovering | 180.003 | 186.245 | 6.2 | 24783.1 | 154696 | 0 | 0 | 0.00 | 0.7 | 1.3 | 17.0 | 5 | 0 |
| after | 186.245 | 490.217 | 304.0 | 23748.3 | 7218808 | 0 | 0 | 0.00 | 0.7 | 1.4 | 212.8 | 0 | 0 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: 2 s in 2 periods: [60, 60] [180, 180]

- Seconds with a stale answer (an older snapshot than one already served; Design A): 4 s in 2 periods: [104, 105] [136, 137]

Retried searches by the instance tried first: 4.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.79:7000 | 18 |
| 10.22.146.80:7000 | 10 |
| 10.22.146.87:7000 | 7 |
| 10.22.146.88:7000 | 35 |

The gateway logs whole seconds: its counts per window start at the second the window starts in. k6 counts a retried search that ended well as answered.

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | 5 | 12.77 | 27702 | 219.68 |
| down | 5 | 12.70 | 27873 | 226.26 |
| recovering | 5 | 14.29 | 28096 | 239.06 |
| after | 5 | 12.24 | 28178 | 216.95 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | pc-1415 | 2.46 | 3144 | 18.14 |
| before the fault | pc-1416 | 2.51 | 3243 | 17.90 |
| before the fault | pc-1423 | 2.58 | 7516 | 17.83 |
| before the fault | pc-1424 | 2.88 | 4435 | 17.78 |
| before the fault | pc-1426 | 9.41 | 4380 | 73.96 |
| before the fault | pc-1427 | 2.35 | 9365 | 148.04 |
| down | pc-1415 | 3.24 | 3369 | 26.22 |
| down | pc-1416 | 3.07 | 3318 | 22.95 |
| down | pc-1423 | 3.38 | 7679 | 26.10 |
| down | pc-1424 | 0.45 | 3851 | 0.02 |
| down | pc-1426 | 8.53 | 4975 | 72.96 |
| down | pc-1427 | 2.56 | 9657 | 150.97 |
| recovering | pc-1415 | 2.85 | 3188 | 19.33 |
| recovering | pc-1416 | 3.09 | 3234 | 20.80 |
| recovering | pc-1423 | 3.14 | 7586 | 22.84 |
| recovering | pc-1424 | 2.76 | 4743 | 19.67 |
| recovering | pc-1426 | 8.55 | 4574 | 78.19 |
| recovering | pc-1427 | 2.44 | 9344 | 156.43 |
| after | pc-1415 | 2.47 | 3168 | 17.69 |
| after | pc-1416 | 2.49 | 3227 | 17.57 |
| after | pc-1423 | 2.56 | 7591 | 17.53 |
| after | pc-1424 | 2.59 | 4594 | 17.68 |
| after | pc-1426 | 9.47 | 8025 | 72.73 |
| after | pc-1427 | 2.12 | 9597 | 146.48 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| before the fault | 9.41 | 4380 |
| down | 8.53 | 4975 |
| recovering | 8.55 | 4574 |
| after | 9.47 | 8025 |

Every computer and container, window by window, is in resources.csv.

## Readiness and routing (§3.3)

|  | Ready instances (probe) | Routing pool (gateway) |
|---|---|---|
| Size before the fault → while down | 4 → 3 | 4 → 3 |
| First left (s after the kill) | 5.532 | 5.463 |
| All failed ones left (s after the kill) | 5.532 | 5.463 |
| First back (s after healthy) | -4.425 | -5.848 |
| All back (s after healthy) | -4.425 | -5.848 |

Kill: the first kill started; healthy: the last failed machine passed its health checks again. A negative delay means the pool changed before that moment.

## Integrity (§5.3)

| Books | reconcile-during | reconcile-after |
|---|---|---|
| books | 1095 | 1095 |
| lost | 0 | 0 |
| corrupt | 0 | 0 |
| duplicated | 0 | 0 |
| unpublished | 0 | 0 |
| not_visible | 0 | 0 |
| inaccessible | 0 | 0 |
| stale | 0 | 0 |
| failed | 0 | 0 |
| in_progress | 0 | 0 |
| intact | 1095 | 1095 |
| retried_tasks | 23 | 23 |
| stored_books | 1095 | 1095 |
| unlisted | 0 | 0 |
| unchecked_digests | 0 | 0 |

Tasks with more than one attempt (reconcile-after): 23.

| kind | book_id | attempts | state | owner | claimed_at | completed_at | last_error |
|---|---|---|---|---|---|---|---|
| index | 5314 | 2 | done | pc-1416 | 2026-12-09T14:35:52.579Z | 2026-12-09T14:35:53.78Z |  |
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
| index | 23193 | 2 | done | pc-1416 | 2026-12-09T14:35:52.579Z | 2026-12-09T14:35:53.73Z |  |
| index | 54188 | 2 | done | pc-1415 | 2026-12-09T14:35:52.623Z | 2026-12-09T14:35:53.898Z |  |
| index | 54514 | 2 | done | pc-1416 | 2026-12-09T14:35:52.681Z | 2026-12-09T14:35:53.849Z |  |
| index | 55937 | 2 | done | pc-1415 | 2026-12-09T14:35:52.621Z | 2026-12-09T14:35:54.038Z |  |
| index | 59870 | 2 | done | pc-1415 | 2026-12-09T14:35:52.682Z | 2026-12-09T14:35:54.195Z |  |
| index | 66342 | 2 | done | pc-1416 | 2026-12-09T14:35:52.681Z | 2026-12-09T14:35:53.855Z |  |
| index | 78894 | 2 | done | pc-1416 | 2026-12-09T14:35:52.681Z | 2026-12-09T14:35:53.595Z |  |

Books not intact (reconcile-after): 0.

## Batch fault-2 (freshness)

|  |  |
|---|---|
| Submitted (s) | 59.015 |
| Visible everywhere (s) | 137.966 |
| books | 20 |
| ingested | 20 |
| indexed | 20 |
| visible_on_all | 20 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 45.865s |
| freshness_p95 | 46.874s |
| freshness_max | 46.874s |
| ingest_books_per_second | 26.25 |
| index_postings_per_second | 3791 |
| probe_queries | 3833 |
| probe_query_errors | 21 |

