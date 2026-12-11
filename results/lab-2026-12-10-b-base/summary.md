# Run lab-2026-12-10-b-base

|  |  |
|---|---|
| Block | scaling, batch scaling-4 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T20:24:38.255Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 warmup | 0.001 | 42.623 | 0 |
| k6 levels-1 | 42.627 | 215.463 | 99 |
| k6 levels-2 | 215.466 | 388.335 | 99 |
| k6 levels-3 | 388.339 | 561.220 | 99 |
| k6 update | 561.224 | 585.445 | 103 |
| control batch | 574.293 | 585.120 | 0 |

## Threads per worker (§2.1)

Not recorded: no worker log of this run holds a `[WORKER] concurrency` line.

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| searches recorded per request | 563.513 | 585.119 | 21.6 | 142.9 | 3087 | 0 | 0 | 0.00 | 112.2 | 319.4 | 504.3 | 0 | 0 |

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
| 1 | 3 | 29.2 ± 0.9 | 34.0 ± 1.0 | 52.9 ± 1.2 | 70.2 | 0.00 | 0.99 | yes |
| 25 | 3 | 188.8 ± 2.7 | 132.3 ± 1.9 | 214.8 ± 2.7 | 337.9 | 0.00 | 1.00 | yes |
| 100 | 3 | 185.2 ± 2.1 | 540.0 ± 7.7 | 863.2 ± 13.5 | 1213.3 | 0.00 | 1.00 | no |
| 200 | 3 | 22078.3 ± 2398.1 | 1005.4 ± 23.3 | 1453.1 ± 49.8 | 1825.6 | 99.36 | 110.99 | no |

**Capacity with guarantee:** 188.8 ± 2.7 searches/s at 25 clients (p95 214.8 ± 2.7 ms).
**Cost per capacity:** 72.61 CPU cores and 146353 MB of memory per 1,000 searches/s (the cluster used 13.71 cores and 27625 MB on 5 computers).

### Latency by Design B shard

Searches whose words all sit below the split term, above it, on both sides, or none (a lone stop word). In Design A this is a control.

| Clients | Shard | Searches | Mean ms | p95 ms |
|---|---|---|---|---|
| 1 | lower | 924 | 31.4 ± 2.3 | 48.4 ± 2.2 |
| 1 | upper | 1437 | 36.0 ± 1.7 | 55.2 ± 2.5 |
| 1 | both | 254 | 33.8 ± 3.4 | 49.4 ± 4.3 |
| 1 | none | 13 | 0.8 ± 0.2 | 1.0 ± 0.5 |
| 25 | lower | 6050 | 128.2 ± 3.2 | 207.4 ± 1.5 |
| 25 | upper | 9079 | 135.5 ± 2.6 | 220.9 ± 4.6 |
| 25 | both | 1776 | 135.8 ± 2.2 | 208.6 ± 11.3 |
| 25 | none | 83 | 0.6 ± 0.1 | 0.8 ± 0.1 |
| 100 | lower | 5854 | 529.4 ± 6.4 | 847.6 ± 4.7 |
| 100 | upper | 9037 | 548.4 ± 8.6 | 880.0 ± 19.0 |
| 100 | both | 1685 | 559.8 ± 18.3 | 835.4 ± 21.0 |
| 100 | none | 89 | 0.6 ± 0.1 | 0.8 ± 0.1 |
| 200 | lower | 4497 | 991.1 ± 33.7 | 1434.9 ± 37.1 |
| 200 | upper | 6853 | 1022.7 ± 12.8 | 1468.2 ± 50.4 |
| 200 | both | 1296 | 1006.5 ± 25.8 | 1427.5 ± 43.1 |
| 200 | none | 55 | 2.5 ± 0.6 | 9.9 ± 8.1 |

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | 5 | 2.51 | 27560 | 1.28 |
| 25 clients | 5 | 13.71 | 27625 | 6.92 |
| 100 clients | 5 | 13.71 | 27590 | 6.84 |
| 200 clients | 5 | 11.91 | 27670 | 16.47 |
| update batch, 25 clients | 1 | 11.91 | 7914 | 10.34 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | pc-1415 | 0.32 | 4701 | 0.25 |
| 1 clients | pc-1416 | 0.32 | 5212 | 0.33 |
| 1 clients | pc-1423 | 0.30 | 5588 | 0.04 |
| 1 clients | pc-1424 | 0.34 | 4294 | 0.03 |
| 1 clients | pc-1426 | 0.15 | 3277 | 0.10 |
| 1 clients | pc-1427 | 1.23 | 7765 | 0.64 |
| 25 clients | pc-1415 | 0.61 | 4715 | 1.51 |
| 25 clients | pc-1416 | 0.55 | 5243 | 1.74 |
| 25 clients | pc-1423 | 0.31 | 5603 | 0.03 |
| 25 clients | pc-1424 | 0.29 | 4260 | 0.03 |
| 25 clients | pc-1426 | 0.21 | 3387 | 0.60 |
| 25 clients | pc-1427 | 11.94 | 7803 | 3.60 |
| 100 clients | pc-1415 | 0.61 | 4686 | 1.50 |
| 100 clients | pc-1416 | 0.54 | 5228 | 1.72 |
| 100 clients | pc-1423 | 0.30 | 5569 | 0.03 |
| 100 clients | pc-1424 | 0.29 | 4277 | 0.02 |
| 100 clients | pc-1426 | 0.22 | 3389 | 0.59 |
| 100 clients | pc-1427 | 11.98 | 7830 | 3.57 |
| 200 clients | pc-1415 | 0.53 | 4736 | 1.15 |
| 200 clients | pc-1416 | 0.46 | 5233 | 1.35 |
| 200 clients | pc-1423 | 0.33 | 5600 | 0.04 |
| 200 clients | pc-1424 | 0.31 | 4254 | 0.03 |
| 200 clients | pc-1426 | 4.85 | 3742 | 11.42 |
| 200 clients | pc-1427 | 10.27 | 7848 | 13.91 |
| update batch, 25 clients | pc-1415 | 0.00 | 0 | 0.00 |
| update batch, 25 clients | pc-1416 | 0.00 | 0 | 0.00 |
| update batch, 25 clients | pc-1423 | 0.00 | 0 | 0.00 |
| update batch, 25 clients | pc-1424 | 0.00 | 0 | 0.00 |
| update batch, 25 clients | pc-1426 | 0.00 | 0 | 0.00 |
| update batch, 25 clients | pc-1427 | 11.91 | 7914 | 10.34 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| 1 clients | 0.15 | 3277 |
| 25 clients | 0.21 | 3387 |
| 100 clients | 0.22 | 3389 |
| 200 clients | 4.85 | 3742 |
| update batch, 25 clients | 0.00 | 0 |

Every computer and container, window by window, is in resources.csv.

## Batch scaling-4 (freshness)

|  |  |
|---|---|
| Submitted (s) | 574.488 |
| Visible everywhere (s) | 585.011 |
| books | 35 |
| ingested | 35 |
| indexed | 35 |
| visible_on_all | 35 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 1ms |
| freshness_p95 | 31ms |
| freshness_max | 31ms |
| ingest_books_per_second | 45.48 |
| index_postings_per_second | 18966 |
| probe_queries | 35 |
| probe_query_errors | 0 |

