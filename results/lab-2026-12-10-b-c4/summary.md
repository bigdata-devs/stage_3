# Run lab-2026-12-10-b-c4

|  |  |
|---|---|
| Block | scaling, batch scaling-1 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T19:12:14.985Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 warmup | 0.001 | 42.664 | 0 |
| k6 levels-1 | 42.668 | 215.339 | 99 |
| k6 levels-2 | 215.343 | 388.047 | 99 |
| k6 levels-3 | 388.051 | 560.721 | 99 |
| k6 update | 560.725 | 585.480 | 103 |
| control batch | 573.794 | 585.134 | 0 |

## Threads per worker (§2.1)

Not recorded: no worker log of this run holds a `[WORKER] concurrency` line.

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| searches recorded per request | 562.927 | 585.124 | 22.2 | 151.4 | 3360 | 0 | 0 | 0.00 | 104.1 | 319.9 | 534.0 | 0 | 0 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: none.

- Seconds with a stale answer (an older snapshot than one already served; Design A): none.

Searches the gateway retried on another instance in the windows above: 0.

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Scaling levels (§4.2)

Mean over the repetitions ± the half-width of its 95 % confidence interval (Student's t).

| Clients | Repetitions | Searches/s | Mean ms | p95 ms | Max ms | Error % | Little (rps × mean / clients) | p95 ≤ 500 ms, errors < 1 % |
|---|---|---|---|---|---|---|---|---|
| 1 | 3 | 30.2 ± 0.7 | 32.8 ± 0.7 | 50.8 ± 0.2 | 100.9 | 0.00 | 0.99 | yes |
| 25 | 3 | 205.9 ± 2.2 | 121.2 ± 1.3 | 199.1 ± 2.2 | 328.1 | 0.00 | 1.00 | yes |
| 100 | 3 | 202.1 ± 2.8 | 494.7 ± 8.2 | 801.1 ± 17.3 | 1299.2 | 0.00 | 1.00 | no |
| 200 | 3 | 201.7 ± 2.5 | 991.3 ± 10.1 | 1611.0 ± 33.4 | 2324.5 | 0.00 | 1.00 | no |

**Capacity with guarantee:** 205.9 ± 2.2 searches/s at 25 clients (p95 199.1 ± 2.2 ms).
**Cost per capacity:** 69.42 CPU cores and 140729 MB of memory per 1,000 searches/s (the cluster used 14.29 cores and 28973 MB on 5 computers).

### Latency by Design B shard

Searches whose words all sit below the split term, above it, on both sides, or none (a lone stop word). In Design A this is a control.

| Clients | Shard | Searches | Mean ms | p95 ms |
|---|---|---|---|---|
| 1 | lower | 942 | 30.5 ± 0.9 | 47.5 ± 2.7 |
| 1 | upper | 1489 | 34.4 ± 1.4 | 53.1 ± 1.3 |
| 1 | both | 281 | 33.2 ± 3.4 | 47.3 ± 3.3 |
| 1 | none | 10 | 0.8 ± 0.7 | 0.9 ± 0.9 |
| 25 | lower | 6604 | 116.2 ± 1.6 | 189.6 ± 2.6 |
| 25 | upper | 9902 | 124.8 ± 1.6 | 204.4 ± 5.4 |
| 25 | both | 1941 | 125.0 ± 3.9 | 195.9 ± 9.2 |
| 25 | none | 82 | 0.7 ± 0.1 | 1.0 ± 0.6 |
| 100 | lower | 6332 | 483.3 ± 9.9 | 779.0 ± 41.4 |
| 100 | upper | 9891 | 503.9 ± 10.0 | 814.2 ± 11.1 |
| 100 | both | 1873 | 509.4 ± 9.8 | 781.1 ± 14.1 |
| 100 | none | 95 | 0.6 ± 0.1 | 0.8 ± 0.3 |
| 200 | lower | 6361 | 973.3 ± 8.8 | 1571.8 ± 11.8 |
| 200 | upper | 9888 | 1008.9 ± 12.9 | 1643.5 ± 25.6 |
| 200 | both | 1816 | 1006.0 ± 16.0 | 1560.3 ± 58.9 |
| 200 | none | 88 | 0.7 ± 0.2 | 0.9 ± 0.1 |

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | 5 | 3.03 | 29092 | 1.59 |
| 25 clients | 5 | 14.29 | 28973 | 7.46 |
| 100 clients | 5 | 14.34 | 29197 | 7.44 |
| 200 clients | 5 | 14.35 | 29328 | 7.44 |
| update batch, 25 clients | 5 | 17.81 | 29934 | 21.41 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | pc-1415 | 0.46 | 4724 | 0.35 |
| 1 clients | pc-1416 | 0.40 | 5115 | 0.14 |
| 1 clients | pc-1423 | 0.36 | 5562 | 0.15 |
| 1 clients | pc-1424 | 0.47 | 6147 | 0.15 |
| 1 clients | pc-1426 | 0.15 | 3284 | 0.10 |
| 1 clients | pc-1427 | 1.34 | 7544 | 0.80 |
| 25 clients | pc-1415 | 0.93 | 4667 | 1.92 |
| 25 clients | pc-1416 | 0.47 | 5121 | 0.52 |
| 25 clients | pc-1423 | 0.44 | 5463 | 0.53 |
| 25 clients | pc-1424 | 0.54 | 6067 | 0.54 |
| 25 clients | pc-1426 | 0.23 | 3380 | 0.65 |
| 25 clients | pc-1427 | 11.92 | 7655 | 3.94 |
| 100 clients | pc-1415 | 0.95 | 4698 | 1.94 |
| 100 clients | pc-1416 | 0.44 | 5141 | 0.53 |
| 100 clients | pc-1423 | 0.44 | 5532 | 0.53 |
| 100 clients | pc-1424 | 0.54 | 6138 | 0.52 |
| 100 clients | pc-1426 | 0.22 | 3375 | 0.64 |
| 100 clients | pc-1427 | 11.97 | 7688 | 3.92 |
| 200 clients | pc-1415 | 0.99 | 4700 | 1.91 |
| 200 clients | pc-1416 | 0.43 | 5146 | 0.53 |
| 200 clients | pc-1423 | 0.42 | 5568 | 0.54 |
| 200 clients | pc-1424 | 0.53 | 6165 | 0.55 |
| 200 clients | pc-1426 | 0.23 | 3434 | 0.64 |
| 200 clients | pc-1427 | 11.98 | 7750 | 3.92 |
| update batch, 25 clients | pc-1415 | 2.30 | 4850 | 4.75 |
| update batch, 25 clients | pc-1416 | 1.52 | 5270 | 2.64 |
| update batch, 25 clients | pc-1423 | 1.03 | 5645 | 2.25 |
| update batch, 25 clients | pc-1424 | 1.06 | 6363 | 2.66 |
| update batch, 25 clients | pc-1426 | 0.25 | 2925 | 0.48 |
| update batch, 25 clients | pc-1427 | 11.90 | 7806 | 9.12 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| 1 clients | 0.15 | 3284 |
| 25 clients | 0.23 | 3380 |
| 100 clients | 0.22 | 3375 |
| 200 clients | 0.23 | 3434 |
| update batch, 25 clients | 0.25 | 2925 |

Every computer and container, window by window, is in resources.csv.

## Batch scaling-1 (freshness)

|  |  |
|---|---|
| Submitted (s) | 574.000 |
| Visible everywhere (s) | 585.027 |
| books | 35 |
| ingested | 35 |
| indexed | 35 |
| visible_on_all | 35 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 4ms |
| freshness_p95 | 74ms |
| freshness_max | 77ms |
| ingest_books_per_second | 65.49 |
| index_postings_per_second | 19122 |
| probe_queries | 140 |
| probe_query_errors | 0 |

