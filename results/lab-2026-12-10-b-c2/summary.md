# Run lab-2026-12-10-b-c2

|  |  |
|---|---|
| Block | scaling, batch scaling-3 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T19:29:06.233Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 warmup | 0.001 | 42.565 | 0 |
| k6 levels-1 | 42.569 | 215.229 | 99 |
| k6 levels-2 | 215.232 | 387.926 | 99 |
| k6 levels-3 | 387.930 | 560.560 | 99 |
| k6 update | 560.564 | 582.563 | 103 |
| control batch | 573.631 | 582.237 | 0 |

## Threads per worker (§2.1)

Not recorded: no worker log of this run holds a `[WORKER] concurrency` line.

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| searches recorded per request | 562.788 | 582.240 | 19.5 | 146.9 | 2857 | 0 | 0 | 0.00 | 96.3 | 321.6 | 630.9 | 0 | 0 |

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
| 1 | 3 | 30.2 ± 0.2 | 32.9 ± 0.1 | 51.1 ± 1.0 | 75.0 | 0.00 | 0.99 | yes |
| 25 | 3 | 200.7 ± 2.5 | 124.4 ± 1.4 | 203.3 ± 0.6 | 360.1 | 0.00 | 1.00 | yes |
| 100 | 3 | 197.3 ± 1.0 | 506.8 ± 3.3 | 814.6 ± 16.1 | 1155.7 | 0.00 | 1.00 | no |
| 200 | 3 | 195.6 ± 4.4 | 1022.0 ± 18.2 | 1647.0 ± 15.3 | 2376.8 | 0.00 | 1.00 | no |

**Capacity with guarantee:** 200.7 ± 2.5 searches/s at 25 clients (p95 203.3 ± 0.6 ms).
**Cost per capacity:** 70.31 CPU cores and 146127 MB of memory per 1,000 searches/s (the cluster used 14.11 cores and 29331 MB on 5 computers).

### Latency by Design B shard

Searches whose words all sit below the split term, above it, on both sides, or none (a lone stop word). In Design A this is a control.

| Clients | Shard | Searches | Mean ms | p95 ms |
|---|---|---|---|---|
| 1 | lower | 940 | 30.4 ± 1.3 | 48.1 ± 2.5 |
| 1 | upper | 1482 | 34.7 ± 0.4 | 52.8 ± 0.7 |
| 1 | both | 286 | 32.7 ± 2.1 | 48.5 ± 0.9 |
| 1 | none | 10 | 0.8 ± 0.5 | 0.9 ± 0.6 |
| 25 | lower | 6438 | 120.0 ± 2.1 | 196.8 ± 5.0 |
| 25 | upper | 9628 | 127.6 ± 1.2 | 210.7 ± 4.6 |
| 25 | both | 1918 | 128.1 ± 3.7 | 197.8 ± 3.6 |
| 25 | none | 81 | 0.6 ± 0.1 | 0.8 ± 0.2 |
| 100 | lower | 6246 | 493.6 ± 1.2 | 794.6 ± 14.3 |
| 100 | upper | 9574 | 517.3 ± 3.0 | 831.1 ± 13.0 |
| 100 | both | 1846 | 522.3 ± 7.6 | 784.4 ± 23.8 |
| 100 | none | 92 | 0.6 ± 0.0 | 0.8 ± 0.1 |
| 200 | lower | 6234 | 1003.4 ± 18.0 | 1607.5 ± 37.2 |
| 200 | upper | 9579 | 1041.3 ± 19.9 | 1678.6 ± 20.2 |
| 200 | both | 1715 | 1026.6 ± 39.6 | 1582.4 ± 70.4 |
| 200 | none | 76 | 0.6 ± 0.1 | 0.8 ± 0.3 |

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | 5 | 2.80 | 29233 | 1.37 |
| 25 clients | 5 | 14.11 | 29331 | 7.05 |
| 100 clients | 5 | 14.17 | 29270 | 7.01 |
| 200 clients | 5 | 14.08 | 29252 | 6.96 |
| update batch, 25 clients | 5 | 17.89 | 29642 | 23.87 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | pc-1415 | 0.33 | 4714 | 0.40 |
| 1 clients | pc-1416 | 0.33 | 5196 | 0.20 |
| 1 clients | pc-1423 | 0.41 | 5465 | 0.03 |
| 1 clients | pc-1424 | 0.41 | 6138 | 0.03 |
| 1 clients | pc-1426 | 0.15 | 3233 | 0.10 |
| 1 clients | pc-1427 | 1.32 | 7719 | 0.71 |
| 25 clients | pc-1415 | 0.90 | 4755 | 2.25 |
| 25 clients | pc-1416 | 0.49 | 5223 | 0.96 |
| 25 clients | pc-1423 | 0.42 | 5481 | 0.03 |
| 25 clients | pc-1424 | 0.37 | 6142 | 0.03 |
| 25 clients | pc-1426 | 0.22 | 3348 | 0.63 |
| 25 clients | pc-1427 | 11.93 | 7731 | 3.78 |
| 100 clients | pc-1415 | 0.90 | 4704 | 2.26 |
| 100 clients | pc-1416 | 0.48 | 5215 | 0.95 |
| 100 clients | pc-1423 | 0.42 | 5455 | 0.03 |
| 100 clients | pc-1424 | 0.40 | 6116 | 0.03 |
| 100 clients | pc-1426 | 0.22 | 3344 | 0.62 |
| 100 clients | pc-1427 | 11.97 | 7781 | 3.75 |
| 200 clients | pc-1415 | 0.89 | 4712 | 2.23 |
| 200 clients | pc-1416 | 0.44 | 5204 | 0.95 |
| 200 clients | pc-1423 | 0.39 | 5448 | 0.03 |
| 200 clients | pc-1424 | 0.38 | 6119 | 0.03 |
| 200 clients | pc-1426 | 0.22 | 3412 | 0.63 |
| 200 clients | pc-1427 | 11.98 | 7769 | 3.72 |
| update batch, 25 clients | pc-1415 | 2.36 | 4873 | 6.21 |
| update batch, 25 clients | pc-1416 | 1.74 | 5327 | 3.84 |
| update batch, 25 clients | pc-1423 | 1.05 | 5504 | 2.27 |
| update batch, 25 clients | pc-1424 | 0.85 | 6154 | 1.04 |
| update batch, 25 clients | pc-1426 | 0.25 | 2872 | 0.39 |
| update batch, 25 clients | pc-1427 | 11.89 | 7783 | 10.51 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| 1 clients | 0.15 | 3233 |
| 25 clients | 0.22 | 3348 |
| 100 clients | 0.22 | 3344 |
| 200 clients | 0.22 | 3412 |
| update batch, 25 clients | 0.25 | 2872 |

Every computer and container, window by window, is in resources.csv.

## Batch scaling-3 (freshness)

|  |  |
|---|---|
| Submitted (s) | 573.847 |
| Visible everywhere (s) | 582.117 |
| books | 35 |
| ingested | 35 |
| indexed | 35 |
| visible_on_all | 35 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 1ms |
| freshness_p95 | 282ms |
| freshness_max | 300ms |
| ingest_books_per_second | 43.96 |
| index_postings_per_second | 23691 |
| probe_queries | 70 |
| probe_query_errors | 0 |

