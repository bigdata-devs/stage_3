# Run lab-2026-12-09-a-levels

|  |  |
|---|---|
| Block | scaling, batch scaling-1 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-09T13:34:22.301Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 warmup | 0.001 | 40.788 | 0 |
| k6 levels-1 | 40.793 | 295.206 | 0 |
| k6 update | 295.210 | 354.273 | 103 |
| control batch | 306.295 | 352.910 | 0 |

## Threads per worker (§2.1)

| Machine | Node | Roles | Ingest claim loops (-workers) | Index concurrency (-max-concurrent-updates) | GOMAXPROCS | CPUs |
|---|---|---|---|---|---|---|
| pc-1415 | pc-1415 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1416 | pc-1416 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1423 | pc-1423 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 8 | 8 |

One process per worker; each search request runs on its own goroutine. Last start of each worker.

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| searches recorded per request | 295.437 | 352.917 | 57.5 | 21104.3 | 1213078 | 0 | 0 | 0.00 | 0.7 | 1.5 | 211.2 | 0 | 9980 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: none.

- Seconds with a stale answer (an older snapshot than one already served; Design A): 2 s in 1 periods: [350, 351]

Retried searches by the instance tried first: 4.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.79:7000 | 18 |
| 10.22.146.80:7000 | 10 |
| 10.22.146.87:7000 | 7 |
| 10.22.146.88:7000 | 13 |

The gateway logs whole seconds: its counts per window start at the second the window starts in. k6 counts a retried search that ended well as answered.

## Scaling levels (§4.2)

Mean over the repetitions ± the half-width of its 95 % confidence interval (Student's t).

| Clients | Repetitions | Searches/s | Mean ms | p95 ms | Max ms | Error % | Little (rps × mean / clients) | p95 ≤ 500 ms, errors < 1 % |
|---|---|---|---|---|---|---|---|---|
| 1 | 1 | 1127.4 | 0.8 | 0.9 | 3.5 | 0.00 | 0.86 | yes |
| 25 | 1 | 26212.8 | 0.7 | 1.1 | 9.8 | 0.00 | 0.78 | yes |
| 100 | 1 | 32440.6 | 2.6 | 5.0 | 1001.1 | 0.00 | 0.85 | yes |
| 200 | 1 | 31926.5 | 4.6 | 11.5 | 1006.0 | 0.00 | 0.74 | yes |
| 400 | 1 | 29207.5 | 10.1 | 29.9 | 1023.1 | 0.00 | 0.74 | yes |
| 800 | 1 | 31846.7 | 15.7 | 39.9 | 1068.2 | 0.00 | 0.62 | yes |

**Capacity with guarantee:** 32440.6 searches/s at 100 clients (p95 5.0 ms).
**Cost per capacity:** 0.47 CPU cores and 901 MB of memory per 1,000 searches/s (the cluster used 15.09 cores and 29223 MB on 5 computers).

### Latency by Design B shard

Searches whose words all sit below the split term, above it, on both sides, or none (a lone stop word). In Design A this is a control.

| Clients | Shard | Searches | Mean ms | p95 ms |
|---|---|---|---|---|
| 1 | lower | 11941 | 0.8 | 0.9 |
| 1 | upper | 18241 | 0.8 | 0.9 |
| 1 | both | 3476 | 0.8 | 0.9 |
| 1 | none | 165 | 0.5 | 0.6 |
| 25 | lower | 278444 | 0.7 | 1.1 |
| 25 | upper | 422543 | 0.7 | 1.1 |
| 25 | both | 81836 | 0.8 | 1.1 |
| 25 | none | 3562 | 0.5 | 0.8 |
| 100 | lower | 344655 | 2.6 | 5.0 |
| 100 | upper | 522456 | 2.6 | 5.0 |
| 100 | both | 101502 | 2.6 | 5.0 |
| 100 | none | 4604 | 2.3 | 4.1 |
| 200 | lower | 338831 | 4.6 | 11.5 |
| 200 | upper | 515113 | 4.6 | 11.6 |
| 200 | both | 99427 | 4.6 | 11.4 |
| 200 | none | 4425 | 3.3 | 7.2 |
| 400 | lower | 310027 | 10.1 | 29.8 |
| 400 | upper | 471067 | 10.2 | 30.0 |
| 400 | both | 91018 | 10.1 | 29.6 |
| 400 | none | 4113 | 9.0 | 26.4 |
| 800 | lower | 338710 | 15.6 | 39.6 |
| 800 | upper | 513678 | 15.7 | 40.1 |
| 800 | both | 98738 | 15.9 | 40.5 |
| 800 | none | 4274 | 12.9 | 28.8 |

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | 5 | 1.67 | 28895 | 10.64 |
| 25 clients | 5 | 12.43 | 29007 | 237.80 |
| 100 clients | 5 | 15.09 | 29223 | 294.26 |
| 200 clients | 5 | 15.09 | 29358 | 289.65 |
| 400 clients | 5 | 13.39 | 29536 | 260.86 |
| 800 clients | 5 | 14.80 | 29520 | 291.44 |
| update batch, 25 clients | 5 | 13.08 | 29396 | 229.25 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | pc-1415 | 0.28 | 3102 | 0.88 |
| 1 clients | pc-1416 | 0.27 | 3209 | 0.88 |
| 1 clients | pc-1423 | 0.27 | 7403 | 0.90 |
| 1 clients | pc-1424 | 0.38 | 7757 | 0.88 |
| 1 clients | pc-1426 | 0.50 | 4913 | 3.48 |
| 1 clients | pc-1427 | 0.47 | 7424 | 7.10 |
| 25 clients | pc-1415 | 2.59 | 3107 | 19.51 |
| 25 clients | pc-1416 | 2.70 | 3192 | 19.29 |
| 25 clients | pc-1423 | 2.64 | 7406 | 19.38 |
| 25 clients | pc-1424 | 2.65 | 7745 | 19.43 |
| 25 clients | pc-1426 | 8.10 | 6077 | 80.30 |
| 25 clients | pc-1427 | 1.86 | 7558 | 160.19 |
| 100 clients | pc-1415 | 3.09 | 3144 | 23.97 |
| 100 clients | pc-1416 | 3.25 | 3260 | 23.85 |
| 100 clients | pc-1423 | 3.22 | 7425 | 23.94 |
| 100 clients | pc-1424 | 3.15 | 7802 | 24.10 |
| 100 clients | pc-1426 | 10.68 | 6483 | 99.37 |
| 100 clients | pc-1427 | 2.38 | 7592 | 198.40 |
| 200 clients | pc-1415 | 3.06 | 3157 | 23.63 |
| 200 clients | pc-1416 | 3.26 | 3298 | 23.86 |
| 200 clients | pc-1423 | 3.16 | 7477 | 23.54 |
| 200 clients | pc-1424 | 3.07 | 7790 | 23.46 |
| 200 clients | pc-1426 | 11.37 | 6770 | 97.86 |
| 200 clients | pc-1427 | 2.54 | 7636 | 195.16 |
| 400 clients | pc-1415 | 1.56 | 3167 | 10.80 |
| 400 clients | pc-1416 | 4.95 | 3352 | 40.68 |
| 400 clients | pc-1423 | 2.42 | 7528 | 17.64 |
| 400 clients | pc-1424 | 2.15 | 7814 | 15.72 |
| 400 clients | pc-1426 | 10.24 | 7103 | 88.28 |
| 400 clients | pc-1427 | 2.31 | 7674 | 176.02 |
| 800 clients | pc-1415 | 3.36 | 3203 | 27.51 |
| 800 clients | pc-1416 | 2.10 | 3302 | 14.19 |
| 800 clients | pc-1423 | 3.43 | 7547 | 27.11 |
| 800 clients | pc-1424 | 3.40 | 7803 | 27.27 |
| 800 clients | pc-1426 | 11.73 | 7364 | 98.21 |
| 800 clients | pc-1427 | 2.52 | 7666 | 195.38 |
| update batch, 25 clients | pc-1415 | 2.29 | 3115 | 17.68 |
| update batch, 25 clients | pc-1416 | 2.37 | 3244 | 17.08 |
| update batch, 25 clients | pc-1423 | 2.64 | 7472 | 18.05 |
| update batch, 25 clients | pc-1424 | 3.04 | 8005 | 25.68 |
| update batch, 25 clients | pc-1426 | 8.22 | 3357 | 69.04 |
| update batch, 25 clients | pc-1427 | 2.74 | 7561 | 150.76 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| 1 clients | 0.50 | 4913 |
| 25 clients | 8.10 | 6077 |
| 100 clients | 10.68 | 6483 |
| 200 clients | 11.37 | 6770 |
| 400 clients | 10.24 | 7103 |
| 800 clients | 11.73 | 7364 |
| update batch, 25 clients | 8.22 | 3357 |

Every computer and container, window by window, is in resources.csv.

## Batch scaling-1 (freshness)

|  |  |
|---|---|
| Submitted (s) | 306.645 |
| Visible everywhere (s) | 352.750 |
| books | 35 |
| ingested | 35 |
| indexed | 35 |
| visible_on_all | 35 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 43.355s |
| freshness_p95 | 45.352s |
| freshness_max | 45.352s |
| ingest_books_per_second | 68.09 |
| index_postings_per_second | 39100 |
| probe_queries | 2996 |
| probe_query_errors | 0 |

