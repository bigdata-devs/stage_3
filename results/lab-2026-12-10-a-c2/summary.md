# Run lab-2026-12-10-a-c2

|  |  |
|---|---|
| Block | scaling, batch scaling-3 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T16:27:36.203Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 warmup | 0.001 | 40.766 | 0 |
| k6 levels-1 | 40.770 | 213.411 | 0 |
| k6 levels-2 | 213.415 | 385.956 | 0 |
| k6 levels-3 | 385.959 | 558.482 | 0 |
| k6 update | 558.486 | 620.332 | 103 |
| control batch | 569.566 | 618.935 | 0 |

## Threads per worker (§2.1)

Not recorded: no worker log of this run holds a `[WORKER] concurrency` line.

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| searches recorded per request | 558.703 | 618.941 | 60.2 | 20537.2 | 1237120 | 0 | 0 | 0.00 | 0.8 | 1.6 | 1001.0 | 1 | 313 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: 1 s in 1 periods: [570, 570]

- Seconds with a stale answer (an older snapshot than one already served; Design A): 1 s in 1 periods: [617, 617]

Searches the gateway retried on another instance in the windows above: 1.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.79:7000 | 1 |

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Scaling levels (§4.2)

Mean over the repetitions ± the half-width of its 95 % confidence interval (Student's t).

| Clients | Repetitions | Searches/s | Mean ms | p95 ms | Max ms | Error % | Little (rps × mean / clients) | p95 ≤ 500 ms, errors < 1 % |
|---|---|---|---|---|---|---|---|---|
| 1 | 3 | 1069.8 ± 236.7 | 0.8 ± 0.2 | 1.2 ± 1.1 | 8.6 | 0.00 | 0.87 | yes |
| 25 | 3 | 23769.3 ± 3122.1 | 0.9 ± 0.2 | 1.4 ± 0.6 | 210.3 | 0.00 | 0.81 | yes |
| 100 | 3 | 30045.1 ± 3184.5 | 2.9 ± 0.4 | 7.3 ± 2.7 | 229.6 | 0.00 | 0.89 | yes |
| 200 | 3 | 31294.1 ± 2565.4 | 5.6 ± 0.6 | 12.7 ± 2.5 | 1003.3 | 0.00 | 0.88 | yes |

**Capacity with guarantee:** 31294.1 ± 2565.4 searches/s at 200 clients (p95 12.7 ± 2.5 ms).
**Cost per capacity:** 0.50 CPU cores and 986 MB of memory per 1,000 searches/s (the cluster used 15.72 cores and 30863 MB on 5 computers).

### Latency by Design B shard

Searches whose words all sit below the split term, above it, on both sides, or none (a lone stop word). In Design A this is a control.

| Clients | Shard | Searches | Mean ms | p95 ms |
|---|---|---|---|---|
| 1 | lower | 34344 | 0.8 ± 0.2 | 1.2 ± 1.1 |
| 1 | upper | 51563 | 0.8 ± 0.2 | 1.2 ± 1.1 |
| 1 | both | 9937 | 0.8 ± 0.2 | 1.2 ± 1.2 |
| 1 | none | 436 | 0.6 ± 0.1 | 0.8 ± 0.8 |
| 25 | lower | 757430 | 0.8 ± 0.1 | 1.4 ± 0.5 |
| 25 | upper | 1149936 | 0.9 ± 0.1 | 1.4 ± 0.6 |
| 25 | both | 222118 | 0.9 ± 0.1 | 1.4 ± 0.6 |
| 25 | none | 9755 | 0.6 ± 0.1 | 1.1 ± 0.4 |
| 100 | lower | 957460 | 2.9 ± 0.4 | 7.3 ± 2.7 |
| 100 | upper | 1452092 | 3.0 ± 0.4 | 7.4 ± 2.7 |
| 100 | both | 281913 | 3.0 ± 0.4 | 7.3 ± 2.6 |
| 100 | none | 12593 | 2.6 ± 0.5 | 6.7 ± 2.7 |
| 200 | lower | 996254 | 5.6 ± 0.7 | 12.7 ± 2.5 |
| 200 | upper | 1513877 | 5.6 ± 0.5 | 12.7 ± 2.4 |
| 200 | both | 293216 | 5.6 ± 0.6 | 12.7 ± 2.5 |
| 200 | none | 13121 | 5.5 ± 1.0 | 11.1 ± 4.4 |

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | 5 | 2.02 | 29377 | 10.13 |
| 25 clients | 5 | 12.70 | 30059 | 217.24 |
| 100 clients | 5 | 15.43 | 31000 | 274.94 |
| 200 clients | 5 | 15.72 | 30863 | 287.86 |
| update batch, 25 clients | 5 | 12.46 | 29984 | 220.95 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | pc-1415 | 0.92 | 4140 | 1.74 |
| 1 clients | pc-1416 | 0.36 | 3222 | 1.64 |
| 1 clients | pc-1423 | 0.13 | 7160 | 0.01 |
| 1 clients | pc-1424 | 0.12 | 7204 | 0.01 |
| 1 clients | pc-1426 | 0.52 | 3262 | 3.33 |
| 1 clients | pc-1427 | 0.49 | 7651 | 6.73 |
| 25 clients | pc-1415 | 5.81 | 4615 | 30.95 |
| 25 clients | pc-1416 | 5.02 | 3322 | 39.37 |
| 25 clients | pc-1423 | 0.15 | 7135 | 0.01 |
| 25 clients | pc-1424 | 0.12 | 7234 | 0.01 |
| 25 clients | pc-1426 | 7.13 | 3580 | 73.40 |
| 25 clients | pc-1427 | 1.60 | 7752 | 146.91 |
| 100 clients | pc-1415 | 6.68 | 5362 | 37.66 |
| 100 clients | pc-1416 | 6.42 | 3405 | 52.09 |
| 100 clients | pc-1423 | 0.14 | 7151 | 0.01 |
| 100 clients | pc-1424 | 0.12 | 7205 | 0.01 |
| 100 clients | pc-1426 | 9.44 | 3885 | 92.78 |
| 100 clients | pc-1427 | 2.08 | 7877 | 185.17 |
| 200 clients | pc-1415 | 6.70 | 5188 | 41.88 |
| 200 clients | pc-1416 | 6.52 | 3434 | 52.42 |
| 200 clients | pc-1423 | 0.12 | 7115 | 0.01 |
| 200 clients | pc-1424 | 0.16 | 7256 | 0.01 |
| 200 clients | pc-1426 | 9.89 | 4163 | 95.78 |
| 200 clients | pc-1427 | 2.23 | 7871 | 193.53 |
| update batch, 25 clients | pc-1415 | 4.72 | 4130 | 32.65 |
| update batch, 25 clients | pc-1416 | 4.69 | 3561 | 41.47 |
| update batch, 25 clients | pc-1423 | 0.39 | 7141 | 0.73 |
| update batch, 25 clients | pc-1424 | 0.34 | 7321 | 0.38 |
| update batch, 25 clients | pc-1426 | 7.66 | 3144 | 66.34 |
| update batch, 25 clients | pc-1427 | 2.32 | 7832 | 145.72 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| 1 clients | 0.52 | 3262 |
| 25 clients | 7.13 | 3580 |
| 100 clients | 9.44 | 3885 |
| 200 clients | 9.89 | 4163 |
| update batch, 25 clients | 7.66 | 3144 |

Every computer and container, window by window, is in resources.csv.

## Batch scaling-3 (freshness)

|  |  |
|---|---|
| Submitted (s) | 569.901 |
| Visible everywhere (s) | 618.776 |
| books | 35 |
| ingested | 35 |
| indexed | 35 |
| visible_on_all | 35 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 46.378s |
| freshness_p95 | 47.622s |
| freshness_max | 47.874s |
| ingest_books_per_second | 34.48 |
| index_postings_per_second | 50456 |
| probe_queries | 1590 |
| probe_query_errors | 0 |

