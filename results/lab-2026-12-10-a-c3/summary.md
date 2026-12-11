# Run lab-2026-12-10-a-c3

|  |  |
|---|---|
| Block | scaling, batch scaling-2 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-10T16:10:51.459Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 warmup | 0.002 | 40.776 | 0 |
| k6 levels-1 | 40.780 | 213.486 | 0 |
| k6 levels-2 | 213.490 | 386.228 | 0 |
| k6 levels-3 | 386.231 | 558.949 | 0 |
| k6 update | 558.953 | 619.243 | 103 |
| control batch | 570.022 | 617.850 | 0 |

## Threads per worker (§2.1)

Not recorded: no worker log of this run holds a `[WORKER] concurrency` line.

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| searches recorded per request | 559.179 | 617.857 | 58.7 | 21028.9 | 1233936 | 0 | 0 | 0.00 | 0.7 | 1.5 | 264.7 | 0 | 2362 |

- Seconds with no answered search, while k6 had clients (no service): none.

- Seconds with at least one failed search: none.

- Seconds with a search the gateway retried on another instance: none.

- Seconds with a stale answer (an older snapshot than one already served; Design A): 1 s in 1 periods: [616, 616]

Searches the gateway retried on another instance in the windows above: 0.

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Scaling levels (§4.2)

Mean over the repetitions ± the half-width of its 95 % confidence interval (Student's t).

| Clients | Repetitions | Searches/s | Mean ms | p95 ms | Max ms | Error % | Little (rps × mean / clients) | p95 ≤ 500 ms, errors < 1 % |
|---|---|---|---|---|---|---|---|---|
| 1 | 3 | 1114.9 ± 6.6 | 0.8 ± 0.0 | 0.9 ± 0.0 | 4.4 | 0.00 | 0.86 | yes |
| 25 | 3 | 26079.1 ± 35.8 | 0.8 ± 0.0 | 1.1 ± 0.0 | 208.5 | 0.00 | 0.78 | yes |
| 100 | 3 | 33416.2 ± 421.5 | 2.6 ± 0.0 | 4.7 ± 0.2 | 1001.1 | 0.00 | 0.87 | yes |
| 200 | 3 | 33654.2 ± 381.9 | 4.8 ± 0.1 | 12.0 ± 0.3 | 1008.6 | 0.00 | 0.80 | yes |

**Capacity with guarantee:** 33654.2 ± 381.9 searches/s at 200 clients (p95 12.0 ± 0.3 ms).
**Cost per capacity:** 0.46 CPU cores and 875 MB of memory per 1,000 searches/s (the cluster used 15.53 cores and 29441 MB on 5 computers).

### Latency by Design B shard

Searches whose words all sit below the split term, above it, on both sides, or none (a lone stop word). In Design A this is a control.

| Clients | Shard | Searches | Mean ms | p95 ms |
|---|---|---|---|---|
| 1 | lower | 35485 | 0.8 ± 0.0 | 0.9 ± 0.0 |
| 1 | upper | 54106 | 0.8 ± 0.0 | 0.9 ± 0.0 |
| 1 | both | 10286 | 0.8 ± 0.0 | 0.9 ± 0.0 |
| 1 | none | 465 | 0.6 ± 0.0 | 0.7 ± 0.1 |
| 25 | lower | 831203 | 0.7 ± 0.0 | 1.1 ± 0.0 |
| 25 | upper | 1261112 | 0.8 ± 0.0 | 1.1 ± 0.0 |
| 25 | both | 244132 | 0.8 ± 0.0 | 1.1 ± 0.0 |
| 25 | none | 10670 | 0.5 ± 0.0 | 0.8 ± 0.1 |
| 100 | lower | 1064894 | 2.6 ± 0.0 | 4.7 ± 0.2 |
| 100 | upper | 1614852 | 2.6 ± 0.0 | 4.7 ± 0.2 |
| 100 | both | 313603 | 2.6 ± 0.0 | 4.7 ± 0.2 |
| 100 | none | 14109 | 2.2 ± 0.2 | 3.8 ± 0.3 |
| 200 | lower | 1070920 | 4.8 ± 0.2 | 12.0 ± 0.4 |
| 200 | upper | 1629280 | 4.8 ± 0.1 | 12.1 ± 0.2 |
| 200 | both | 314751 | 4.8 ± 0.1 | 11.9 ± 0.3 |
| 200 | none | 13929 | 3.5 ± 0.3 | 7.0 ± 0.5 |

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | 5 | 1.54 | 28613 | 10.43 |
| 25 clients | 5 | 12.36 | 28736 | 237.06 |
| 100 clients | 5 | 15.45 | 29436 | 300.80 |
| 200 clients | 5 | 15.53 | 29441 | 305.95 |
| update batch, 25 clients | 5 | 12.60 | 29245 | 226.50 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| 1 clients | pc-1415 | 0.31 | 3276 | 1.14 |
| 1 clients | pc-1416 | 0.25 | 3249 | 1.14 |
| 1 clients | pc-1423 | 0.31 | 7336 | 1.15 |
| 1 clients | pc-1424 | 0.20 | 7203 | 0.01 |
| 1 clients | pc-1426 | 0.54 | 3239 | 3.43 |
| 1 clients | pc-1427 | 0.48 | 7548 | 6.99 |
| 25 clients | pc-1415 | 3.57 | 3294 | 25.54 |
| 25 clients | pc-1416 | 3.39 | 3243 | 25.91 |
| 25 clients | pc-1423 | 3.43 | 7359 | 25.83 |
| 25 clients | pc-1424 | 0.22 | 7199 | 0.01 |
| 25 clients | pc-1426 | 7.90 | 3594 | 80.09 |
| 25 clients | pc-1427 | 1.75 | 7641 | 159.77 |
| 100 clients | pc-1415 | 4.39 | 3451 | 32.86 |
| 100 clients | pc-1416 | 4.19 | 3376 | 32.93 |
| 100 clients | pc-1423 | 4.22 | 7504 | 33.00 |
| 100 clients | pc-1424 | 0.35 | 7332 | 0.01 |
| 100 clients | pc-1426 | 10.56 | 3906 | 101.25 |
| 100 clients | pc-1427 | 2.30 | 7773 | 202.00 |
| 200 clients | pc-1415 | 4.41 | 3502 | 32.96 |
| 200 clients | pc-1416 | 4.27 | 3401 | 33.85 |
| 200 clients | pc-1423 | 4.19 | 7501 | 33.02 |
| 200 clients | pc-1424 | 0.17 | 7226 | 0.01 |
| 200 clients | pc-1426 | 11.20 | 4221 | 103.44 |
| 200 clients | pc-1427 | 2.49 | 7810 | 206.10 |
| update batch, 25 clients | pc-1415 | 3.16 | 3357 | 22.52 |
| update batch, 25 clients | pc-1416 | 2.97 | 3252 | 22.78 |
| update batch, 25 clients | pc-1423 | 3.73 | 7691 | 31.87 |
| update batch, 25 clients | pc-1424 | 0.33 | 7245 | 0.37 |
| update batch, 25 clients | pc-1426 | 8.04 | 3174 | 67.63 |
| update batch, 25 clients | pc-1427 | 2.40 | 7700 | 148.97 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| 1 clients | 0.54 | 3239 |
| 25 clients | 7.90 | 3594 |
| 100 clients | 10.56 | 3906 |
| 200 clients | 11.20 | 4221 |
| update batch, 25 clients | 8.04 | 3174 |

Every computer and container, window by window, is in resources.csv.

## Batch scaling-2 (freshness)

|  |  |
|---|---|
| Submitted (s) | 570.337 |
| Visible everywhere (s) | 617.697 |
| books | 35 |
| ingested | 35 |
| indexed | 35 |
| visible_on_all | 35 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 43.856s |
| freshness_p95 | 45.859s |
| freshness_max | 45.859s |
| ingest_books_per_second | 34.53 |
| index_postings_per_second | 47642 |
| probe_queries | 2290 |
| probe_query_errors | 0 |

