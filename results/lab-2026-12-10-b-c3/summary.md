# Run lab-2026-12-10-b-c3

|  |  |
|---|---|
| Block | scaling, batch scaling-2 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T20:10:20.794Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 warmup | 0.001 | 42.563 | 0 |
| k6 levels-1 | 42.567 | 215.235 | 99 |
| k6 levels-2 | 215.239 | 387.916 | 99 |
| k6 levels-3 | 387.919 | 560.734 | 99 |
| k6 update | 560.738 | 581.233 | 103 |
| control batch | 573.807 | 580.901 | 0 |

## Threads per worker (§2.1)

Not recorded: no worker log of this run holds a `[WORKER] concurrency` line.

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| searches recorded per request | 563.058 | 580.899 | 17.8 | 144.9 | 2585 | 0 | 0 | 0.00 | 94.9 | 343.2 | 587.5 | 0 | 0 |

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
| 1 | 3 | 29.5 ± 0.2 | 33.6 ± 0.3 | 52.9 ± 0.7 | 76.5 | 0.00 | 0.99 | yes |
| 25 | 3 | 194.0 ± 3.5 | 128.7 ± 2.5 | 209.9 ± 2.1 | 325.4 | 0.00 | 1.00 | yes |
| 100 | 3 | 189.8 ± 2.8 | 527.8 ± 7.2 | 848.5 ± 16.3 | 1150.3 | 0.00 | 1.00 | no |
| 200 | 3 | 189.7 ± 0.5 | 1055.3 ± 3.2 | 1699.0 ± 14.0 | 2239.5 | 0.00 | 1.00 | no |

**Capacity with guarantee:** 194.0 ± 3.5 searches/s at 25 clients (p95 209.9 ± 2.1 ms).
**Cost per capacity:** 71.78 CPU cores and 140577 MB of memory per 1,000 searches/s (the cluster used 13.92 cores and 27267 MB on 5 computers).

### Latency by Design B shard

Searches whose words all sit below the split term, above it, on both sides, or none (a lone stop word). In Design A this is a control.

| Clients | Shard | Searches | Mean ms | p95 ms |
|---|---|---|---|---|
| 1 | lower | 976 | 30.1 ± 0.7 | 49.5 ± 2.2 |
| 1 | upper | 1392 | 36.5 ± 1.1 | 55.1 ± 0.7 |
| 1 | both | 272 | 33.8 ± 1.9 | 47.7 ± 3.4 |
| 1 | none | 18 | 0.9 ± 0.2 | 1.2 ± 0.1 |
| 25 | lower | 6237 | 124.5 ± 2.7 | 202.0 ± 2.0 |
| 25 | upper | 9306 | 132.0 ± 2.0 | 214.5 ± 4.2 |
| 25 | both | 1836 | 132.1 ± 5.2 | 207.6 ± 10.3 |
| 25 | none | 78 | 0.7 ± 0.1 | 0.8 ± 0.1 |
| 100 | lower | 6002 | 517.7 ± 7.8 | 830.8 ± 16.1 |
| 100 | upper | 9253 | 535.6 ± 7.0 | 861.5 ± 9.7 |
| 100 | both | 1740 | 548.4 ± 22.3 | 822.4 ± 33.3 |
| 100 | none | 91 | 0.7 ± 0.1 | 0.9 ± 0.2 |
| 200 | lower | 6090 | 1042.5 ± 8.7 | 1670.4 ± 16.4 |
| 200 | upper | 9230 | 1073.5 ± 8.6 | 1728.7 ± 16.8 |
| 200 | both | 1675 | 1051.0 ± 21.9 | 1619.4 ± 29.2 |
| 200 | none | 79 | 0.7 ± 0.2 | 1.0 ± 0.7 |

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | 5 | 2.58 | 27331 | 1.48 |
| 25 clients | 5 | 13.92 | 27267 | 7.12 |
| 100 clients | 5 | 13.99 | 27305 | 7.05 |
| 200 clients | 5 | 14.03 | 27414 | 7.07 |
| update batch, 25 clients | 5 | 16.47 | 27430 | 25.23 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | pc-1415 | 0.33 | 4631 | 0.37 |
| 1 clients | pc-1416 | 0.24 | 5182 | 0.16 |
| 1 clients | pc-1423 | 0.40 | 5635 | 0.18 |
| 1 clients | pc-1424 | 0.35 | 4167 | 0.03 |
| 1 clients | pc-1426 | 0.15 | 3245 | 0.10 |
| 1 clients | pc-1427 | 1.25 | 7715 | 0.75 |
| 25 clients | pc-1415 | 0.85 | 4624 | 2.02 |
| 25 clients | pc-1416 | 0.35 | 5178 | 0.65 |
| 25 clients | pc-1423 | 0.48 | 5622 | 0.67 |
| 25 clients | pc-1424 | 0.32 | 4121 | 0.02 |
| 25 clients | pc-1426 | 0.22 | 3378 | 0.61 |
| 25 clients | pc-1427 | 11.93 | 7722 | 3.76 |
| 100 clients | pc-1415 | 0.83 | 4665 | 2.03 |
| 100 clients | pc-1416 | 0.35 | 5162 | 0.63 |
| 100 clients | pc-1423 | 0.51 | 5610 | 0.65 |
| 100 clients | pc-1424 | 0.32 | 4134 | 0.03 |
| 100 clients | pc-1426 | 0.22 | 3367 | 0.60 |
| 100 clients | pc-1427 | 11.97 | 7733 | 3.73 |
| 200 clients | pc-1415 | 0.89 | 4681 | 1.99 |
| 200 clients | pc-1416 | 0.38 | 5157 | 0.65 |
| 200 clients | pc-1423 | 0.48 | 5615 | 0.66 |
| 200 clients | pc-1424 | 0.30 | 4175 | 0.03 |
| 200 clients | pc-1426 | 0.22 | 3416 | 0.61 |
| 200 clients | pc-1427 | 11.98 | 7787 | 3.74 |
| update batch, 25 clients | pc-1415 | 1.18 | 4616 | 6.36 |
| update batch, 25 clients | pc-1416 | 1.34 | 5225 | 3.11 |
| update batch, 25 clients | pc-1423 | 1.43 | 5809 | 4.14 |
| update batch, 25 clients | pc-1424 | 0.61 | 4149 | 1.62 |
| update batch, 25 clients | pc-1426 | 0.25 | 2888 | 0.37 |
| update batch, 25 clients | pc-1427 | 11.91 | 7632 | 10.00 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| 1 clients | 0.15 | 3245 |
| 25 clients | 0.22 | 3378 |
| 100 clients | 0.22 | 3367 |
| 200 clients | 0.22 | 3416 |
| update batch, 25 clients | 0.25 | 2888 |

Every computer and container, window by window, is in resources.csv.

## Batch scaling-2 (freshness)

|  |  |
|---|---|
| Submitted (s) | 574.034 |
| Visible everywhere (s) | 580.801 |
| books | 35 |
| ingested | 35 |
| indexed | 35 |
| visible_on_all | 35 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 2ms |
| freshness_p95 | 73ms |
| freshness_max | 119ms |
| ingest_books_per_second | 44.33 |
| index_postings_per_second | 29363 |
| probe_queries | 105 |
| probe_query_errors | 0 |

