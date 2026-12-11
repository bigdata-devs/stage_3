# Run lab-2026-12-10-a-base

|  |  |
|---|---|
| Block | scaling, batch scaling-4 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T16:47:20.876Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 warmup | 0.001 | 40.668 | 0 |
| k6 levels-1 | 40.672 | 212.526 | 0 |
| k6 levels-2 | 212.529 | 384.389 | 0 |
| k6 levels-3 | 384.392 | 556.268 | 0 |
| k6 update | 556.272 | 625.777 | 103 |
| control batch | 567.338 | 624.657 | 0 |

## Threads per worker (§2.1)

Not recorded: no worker log of this run holds a `[WORKER] concurrency` line.

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| searches recorded per request | 556.485 | 624.662 | 68.2 | 16201.3 | 1104558 | 0 | 0 | 0.00 | 0.9 | 3.1 | 211.0 | 0 | 0 |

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
| 1 | 3 | 1151.6 ± 26.4 | 0.7 ± 0.0 | 0.9 ± 0.0 | 41.1 | 0.00 | 0.85 | yes |
| 25 | 3 | 18842.2 ± 93.0 | 1.1 ± 0.0 | 2.6 ± 0.0 | 211.0 | 0.00 | 0.85 | yes |
| 100 | 3 | 19945.1 ± 298.4 | 4.7 ± 0.1 | 14.7 ± 0.1 | 218.7 | 0.00 | 0.94 | yes |
| 200 | 3 | 20127.1 ± 84.5 | 9.5 ± 0.0 | 29.6 ± 0.0 | 137.2 | 0.00 | 0.95 | yes |

**Capacity with guarantee:** 20127.1 ± 84.5 searches/s at 200 clients (p95 29.6 ± 0.0 ms).
**Cost per capacity:** 0.49 CPU cores and 1456 MB of memory per 1,000 searches/s (the cluster used 9.77 cores and 29309 MB on 5 computers).

### Latency by Design B shard

Searches whose words all sit below the split term, above it, on both sides, or none (a lone stop word). In Design A this is a control.

| Clients | Shard | Searches | Mean ms | p95 ms |
|---|---|---|---|---|
| 1 | lower | 36785 | 0.7 ± 0.0 | 0.9 ± 0.0 |
| 1 | upper | 55627 | 0.7 ± 0.0 | 0.9 ± 0.0 |
| 1 | both | 10748 | 0.8 ± 0.0 | 0.9 ± 0.0 |
| 1 | none | 482 | 0.5 ± 0.0 | 0.7 ± 0.1 |
| 25 | lower | 600660 | 1.1 ± 0.0 | 2.5 ± 0.0 |
| 25 | upper | 912022 | 1.1 ± 0.0 | 2.6 ± 0.0 |
| 25 | both | 175360 | 1.2 ± 0.0 | 2.6 ± 0.0 |
| 25 | none | 7752 | 0.9 ± 0.1 | 2.1 ± 0.3 |
| 100 | lower | 634458 | 4.7 ± 0.1 | 14.7 ± 0.1 |
| 100 | upper | 964292 | 4.7 ± 0.1 | 14.7 ± 0.1 |
| 100 | both | 188089 | 4.8 ± 0.1 | 15.0 ± 0.3 |
| 100 | none | 8223 | 4.3 ± 0.2 | 13.4 ± 0.9 |
| 200 | lower | 641794 | 9.5 ± 0.0 | 29.5 ± 0.1 |
| 200 | upper | 971903 | 9.5 ± 0.0 | 29.6 ± 0.1 |
| 200 | both | 189118 | 9.5 ± 0.0 | 29.7 ± 0.1 |
| 200 | none | 8626 | 9.0 ± 0.4 | 28.6 ± 1.0 |

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | 5 | 1.84 | 29082 | 10.81 |
| 25 clients | 5 | 9.11 | 29346 | 171.94 |
| 100 clients | 5 | 9.66 | 29209 | 182.42 |
| 200 clients | 5 | 9.77 | 29309 | 185.42 |
| update batch, 25 clients | 5 | 9.63 | 29279 | 172.92 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | pc-1415 | 0.04 | 3039 | 0.00 |
| 1 clients | pc-1416 | 0.82 | 3248 | 3.45 |
| 1 clients | pc-1423 | 0.12 | 7296 | 0.01 |
| 1 clients | pc-1424 | 0.12 | 7360 | 0.01 |
| 1 clients | pc-1426 | 0.60 | 3323 | 3.56 |
| 1 clients | pc-1427 | 0.74 | 8139 | 7.34 |
| 25 clients | pc-1415 | 0.04 | 3036 | 0.00 |
| 25 clients | pc-1416 | 7.18 | 3373 | 55.50 |
| 25 clients | pc-1423 | 0.12 | 7284 | 0.01 |
| 25 clients | pc-1424 | 0.12 | 7320 | 0.01 |
| 25 clients | pc-1426 | 5.64 | 3559 | 58.24 |
| 25 clients | pc-1427 | 1.65 | 8333 | 116.42 |
| 100 clients | pc-1415 | 0.04 | 3035 | 0.00 |
| 100 clients | pc-1416 | 7.75 | 3402 | 59.45 |
| 100 clients | pc-1423 | 0.12 | 7291 | 0.01 |
| 100 clients | pc-1424 | 0.11 | 7292 | 0.01 |
| 100 clients | pc-1426 | 6.21 | 3769 | 61.59 |
| 100 clients | pc-1427 | 1.65 | 8189 | 122.95 |
| 200 clients | pc-1415 | 0.04 | 3038 | 0.00 |
| 200 clients | pc-1416 | 7.82 | 3436 | 59.92 |
| 200 clients | pc-1423 | 0.11 | 7292 | 0.01 |
| 200 clients | pc-1424 | 0.11 | 7352 | 0.01 |
| 200 clients | pc-1426 | 6.26 | 3958 | 62.08 |
| 200 clients | pc-1427 | 1.69 | 8191 | 125.48 |
| update batch, 25 clients | pc-1415 | 0.04 | 3037 | 0.00 |
| update batch, 25 clients | pc-1416 | 6.94 | 3681 | 59.47 |
| update batch, 25 clients | pc-1423 | 0.34 | 7370 | 0.58 |
| update batch, 25 clients | pc-1424 | 0.35 | 7428 | 0.29 |
| update batch, 25 clients | pc-1426 | 5.68 | 3056 | 52.43 |
| update batch, 25 clients | pc-1427 | 1.96 | 7763 | 112.58 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| 1 clients | 0.60 | 3323 |
| 25 clients | 5.64 | 3559 |
| 100 clients | 6.21 | 3769 |
| 200 clients | 6.26 | 3958 |
| update batch, 25 clients | 5.68 | 3056 |

Every computer and container, window by window, is in resources.csv.

## Batch scaling-4 (freshness)

|  |  |
|---|---|
| Submitted (s) | 567.615 |
| Visible everywhere (s) | 624.504 |
| books | 35 |
| ingested | 35 |
| indexed | 35 |
| visible_on_all | 35 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 54.892s |
| freshness_p95 | 55.888s |
| freshness_max | 55.89s |
| ingest_books_per_second | 45.94 |
| index_postings_per_second | 54177 |
| probe_queries | 924 |
| probe_query_errors | 0 |

