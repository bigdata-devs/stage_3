# Run lab-2026-12-10-a-c4

|  |  |
|---|---|
| Block | scaling, batch scaling-1 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T15:47:11.493Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 warmup | 0.001 | 40.817 | 0 |
| k6 levels-1 | 40.822 | 213.559 | 0 |
| k6 levels-2 | 213.563 | 386.296 | 0 |
| k6 levels-3 | 386.299 | 559.021 | 0 |
| k6 update | 559.025 | 631.499 | 103 |
| control batch | 570.095 | 629.946 | 0 |

## Threads per worker (§2.1)

Not recorded: no worker log of this run holds a `[WORKER] concurrency` line.

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| searches recorded per request | 559.285 | 629.953 | 70.7 | 21576.2 | 1524749 | 0 | 0 | 0.00 | 0.7 | 1.6 | 219.3 | 0 | 17018 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: none.

- Seconds with a stale answer (an older snapshot than one already served; Design A): 2 s in 1 periods: [627, 628]

Searches the gateway retried on another instance in the windows above: 0.

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Scaling levels (§4.2)

Mean over the repetitions ± the half-width of its 95 % confidence interval (Student's t).

| Clients | Repetitions | Searches/s | Mean ms | p95 ms | Max ms | Error % | Little (rps × mean / clients) | p95 ≤ 500 ms, errors < 1 % |
|---|---|---|---|---|---|---|---|---|
| 1 | 3 | 1116.5 ± 11.1 | 0.8 ± 0.0 | 0.9 ± 0.0 | 54.1 | 0.00 | 0.86 | yes |
| 25 | 3 | 26333.1 ± 183.4 | 0.7 ± 0.0 | 1.1 ± 0.0 | 14.1 | 0.00 | 0.78 | yes |
| 100 | 3 | 33575.9 ± 75.8 | 2.6 ± 0.0 | 4.6 ± 0.5 | 1007.0 | 0.00 | 0.87 | yes |
| 200 | 3 | 33781.3 ± 461.6 | 4.8 ± 0.2 | 11.9 ± 0.9 | 1007.6 | 0.00 | 0.80 | yes |

**Capacity with guarantee:** 33781.3 ± 461.6 searches/s at 200 clients (p95 11.9 ± 0.9 ms).
**Cost per capacity:** 0.47 CPU cores and 865 MB of memory per 1,000 searches/s (the cluster used 15.86 cores and 29204 MB on 5 computers).

### Latency by Design B shard

Searches whose words all sit below the split term, above it, on both sides, or none (a lone stop word). In Design A this is a control.

| Clients | Shard | Searches | Mean ms | p95 ms |
|---|---|---|---|---|
| 1 | lower | 35706 | 0.8 ± 0.0 | 0.9 ± 0.0 |
| 1 | upper | 53855 | 0.8 ± 0.0 | 0.9 ± 0.0 |
| 1 | both | 10446 | 0.8 ± 0.0 | 0.9 ± 0.0 |
| 1 | none | 477 | 0.5 ± 0.0 | 0.6 ± 0.0 |
| 25 | lower | 838711 | 0.7 ± 0.0 | 1.1 ± 0.0 |
| 25 | upper | 1274209 | 0.7 ± 0.0 | 1.1 ± 0.0 |
| 25 | both | 246264 | 0.8 ± 0.0 | 1.1 ± 0.0 |
| 25 | none | 10796 | 0.5 ± 0.0 | 0.8 ± 0.0 |
| 100 | lower | 1070337 | 2.6 ± 0.0 | 4.6 ± 0.5 |
| 100 | upper | 1622289 | 2.6 ± 0.0 | 4.6 ± 0.5 |
| 100 | both | 314987 | 2.6 ± 0.1 | 4.6 ± 0.5 |
| 100 | none | 14221 | 2.3 ± 0.3 | 4.0 ± 0.2 |
| 200 | lower | 1075569 | 4.8 ± 0.2 | 11.9 ± 0.9 |
| 200 | upper | 1634465 | 4.8 ± 0.2 | 12.0 ± 0.9 |
| 200 | both | 316303 | 4.8 ± 0.2 | 11.8 ± 1.0 |
| 200 | none | 13984 | 3.4 ± 0.5 | 7.1 ± 0.7 |

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | 5 | 1.53 | 28520 | 10.51 |
| 25 clients | 5 | 12.60 | 28704 | 238.70 |
| 100 clients | 5 | 16.45 | 29308 | 304.15 |
| 200 clients | 5 | 15.86 | 29204 | 306.38 |
| update batch, 25 clients | 5 | 15.00 | 30886 | 226.56 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | pc-1415 | 0.21 | 3217 | 0.87 |
| 1 clients | pc-1416 | 0.22 | 3116 | 0.87 |
| 1 clients | pc-1423 | 0.26 | 7247 | 0.88 |
| 1 clients | pc-1424 | 0.29 | 7362 | 0.86 |
| 1 clients | pc-1426 | 0.55 | 3234 | 3.44 |
| 1 clients | pc-1427 | 0.55 | 7578 | 7.03 |
| 25 clients | pc-1415 | 2.67 | 3220 | 19.41 |
| 25 clients | pc-1416 | 2.60 | 3177 | 19.47 |
| 25 clients | pc-1423 | 2.63 | 7293 | 19.41 |
| 25 clients | pc-1424 | 2.62 | 7407 | 19.52 |
| 25 clients | pc-1426 | 7.96 | 3593 | 79.63 |
| 25 clients | pc-1427 | 2.07 | 7608 | 160.88 |
| 100 clients | pc-1415 | 3.33 | 3282 | 25.27 |
| 100 clients | pc-1416 | 3.81 | 3496 | 23.69 |
| 100 clients | pc-1423 | 3.29 | 7327 | 25.18 |
| 100 clients | pc-1424 | 3.27 | 7460 | 25.08 |
| 100 clients | pc-1426 | 10.49 | 3886 | 102.74 |
| 100 clients | pc-1427 | 2.73 | 7743 | 204.92 |
| 200 clients | pc-1415 | 3.30 | 3302 | 24.86 |
| 200 clients | pc-1416 | 3.21 | 3215 | 25.01 |
| 200 clients | pc-1423 | 3.30 | 7367 | 25.08 |
| 200 clients | pc-1424 | 3.28 | 7488 | 24.99 |
| 200 clients | pc-1426 | 11.17 | 4223 | 103.46 |
| 200 clients | pc-1427 | 2.78 | 7833 | 206.44 |
| update batch, 25 clients | pc-1415 | 4.66 | 5192 | 20.18 |
| update batch, 25 clients | pc-1416 | 2.43 | 3197 | 18.61 |
| update batch, 25 clients | pc-1423 | 2.82 | 7334 | 19.47 |
| update batch, 25 clients | pc-1424 | 2.76 | 7516 | 19.43 |
| update batch, 25 clients | pc-1426 | 8.03 | 3210 | 68.82 |
| update batch, 25 clients | pc-1427 | 2.34 | 7646 | 148.88 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| 1 clients | 0.55 | 3234 |
| 25 clients | 7.96 | 3593 |
| 100 clients | 10.49 | 3886 |
| 200 clients | 11.17 | 4223 |
| update batch, 25 clients | 8.03 | 3210 |

Every computer and container, window by window, is in resources.csv.

## Batch scaling-1 (freshness)

|  |  |
|---|---|
| Submitted (s) | 570.397 |
| Visible everywhere (s) | 629.784 |
| books | 35 |
| ingested | 35 |
| indexed | 35 |
| visible_on_all | 35 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 56.636s |
| freshness_p95 | 58.387s |
| freshness_max | 58.637s |
| ingest_books_per_second | 68.49 |
| index_postings_per_second | 41084 |
| probe_queries | 3832 |
| probe_query_errors | 0 |

