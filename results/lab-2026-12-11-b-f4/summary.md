# Run lab-2026-12-11-b-f4

|  |  |
|---|---|
| Block | fault, batch fault-3 |
| Failed machines | pc-1424, pc-1423 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-11T10:29:48.000Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 fault | -29.997 | 492.816 | 99 |
| control batch | 0.003 | 0.272 | 1 |
| control reconcile-during | 150.002 | 155.852 | 0 |
| control reconcile-after | 493.424 | 498.047 | 0 |

## Threads per worker (§2.1)

| Machine | Node | Roles | Ingest claim loops (-workers) | Index concurrency (-max-concurrent-updates) | GOMAXPROCS | CPUs |
|---|---|---|---|---|---|---|
| pc-1423 | pc-1423 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 8 | 8 |

One process per worker; each search request runs on its own goroutine. Last start of each worker.

## Fault

| Machine | Planned kill | Kill started | Killed containers | Restore started | Healthy | Down for (s) |
|---|---|---|---|---|---|---|
| pc-1423 | 60.000 | 60.003 | boogle-pc-1423-worker-1, boogle-pc-1423-consul-1, boogle-pc-1423-mongos-1, boogle-pc-1423-mongo-config-1, boogle-pc-1423-mongo-1 | 180.003 | 200.673 | 140.670 |
| pc-1424 | 60.000 | 60.003 | boogle-pc-1424-worker-1, boogle-pc-1424-mongos-1, boogle-pc-1424-consul-1, boogle-pc-1424-mongo-1, boogle-pc-1424-mongo-config-1 | 180.003 | 200.771 | 140.768 |

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| before the fault | 0.000 | 60.003 | 60.0 | 178.2 | 10693 | 0 | 0 | 0.00 | 145.0 | 230.9 | 370.4 | 0 | 0 |
| down | 60.003 | 180.003 | 120.0 | 163.3 | 28536 | 8935 | 0 | 31.31 | 145.2 | 230.5 | 10134.3 | 16 | 0 |
| recovering | 180.003 | 200.771 | 20.8 | 109.6 | 10902 | 8625 | 0 | 79.11 | 145.1 | 234.9 | 8218.7 | 3 | 0 |
| after | 200.771 | 492.447 | 291.7 | 172.8 | 50406 | 0 | 0 | 0.00 | 147.0 | 235.3 | 392.3 | 0 | 0 |

- Seconds with no answered search, while k6 had clients (no service): 16 s in 2 periods: [70, 78] [190, 196]

- Seconds with at least one failed search: 2 s in 2 periods: [79, 79] [197, 197]

- Seconds with a search the gateway retried on another instance: 3 s in 3 periods: [60, 60] [65, 65] [180, 180]

- Seconds with a stale answer (an older snapshot than one already served; Design A): none.

Searches the gateway retried on another instance in the windows above: 19.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.87:7000 | 9 |
| 10.22.146.88:7000 | 10 |

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | 5 | 14.23 | 24509 | 6.99 |
| down | 5 | 12.31 | 20906 | 10.30 |
| recovering | 5 | 9.36 | 21866 | 4.10 |
| after | 5 | 14.14 | 22239 | 6.85 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | pc-1415 | 0.77 | 3770 | 1.84 |
| before the fault | pc-1416 | 0.65 | 3581 | 0.53 |
| before the fault | pc-1423 | 0.44 | 5601 | 0.49 |
| before the fault | pc-1424 | 0.43 | 4194 | 0.49 |
| before the fault | pc-1426 | 0.24 | 2802 | 0.57 |
| before the fault | pc-1427 | 11.94 | 7364 | 3.64 |
| down | pc-1415 | 0.81 | 3765 | 1.99 |
| down | pc-1416 | 0.49 | 3513 | 0.77 |
| down | pc-1423 | 0.03 | 3014 | 0.01 |
| down | pc-1424 | 0.03 | 3277 | 0.01 |
| down | pc-1426 | 0.31 | 2850 | 4.82 |
| down | pc-1427 | 10.97 | 7338 | 7.51 |
| recovering | pc-1415 | 0.59 | 3642 | 1.12 |
| recovering | pc-1416 | 0.43 | 3535 | 0.46 |
| recovering | pc-1423 | 0.43 | 3494 | 0.19 |
| recovering | pc-1424 | 0.43 | 3730 | 0.06 |
| recovering | pc-1426 | 0.30 | 2823 | 0.60 |
| recovering | pc-1427 | 7.47 | 7465 | 2.27 |
| after | pc-1415 | 0.84 | 3805 | 1.81 |
| after | pc-1416 | 0.61 | 3624 | 0.54 |
| after | pc-1423 | 0.40 | 3601 | 0.47 |
| after | pc-1424 | 0.40 | 3843 | 0.47 |
| after | pc-1426 | 0.22 | 2810 | 0.55 |
| after | pc-1427 | 11.88 | 7366 | 3.55 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| before the fault | 0.24 | 2802 |
| down | 0.31 | 2850 |
| recovering | 0.30 | 2823 |
| after | 0.22 | 2810 |

Every computer and container, window by window, is in resources.csv.

## Readiness and routing (§3.3)

|  | Ready instances (probe) | Routing pool (gateway) |
|---|---|---|
| Size before the fault → while down | not recorded | 4 → 0 |
| First left (s after the kill) | — | 5.506 |
| All failed ones left (s after the kill) | — | 11.965 |
| First back (s after healthy) | — | -20.444 |
| All back (s after healthy) | — | -1.993 |

Kill: the first kill started; healthy: the last failed machine passed its health checks again. A negative delay means the pool changed before that moment.

The gateway logs its routing pool only when it changes, and its log of this run records no change before the kill: the routing pool before the fault is the 4 backends that answered searches through the gateway in the 30 s before the kill (10.22.146.79:7000, 10.22.146.80:7000, 10.22.146.87:7000, 10.22.146.88:7000).

## Integrity (§5.3)

| Books | reconcile-during | reconcile-after |
|---|---|---|
| books | 1220 | 1220 |
| lost | 0 | 0 |
| corrupt | 0 | 0 |
| duplicated | 0 | 0 |
| unpublished | 0 | 0 |
| not_visible | 0 | 0 |
| inaccessible | 0 | 0 |
| stale | 0 | 0 |
| failed | 0 | 0 |
| in_progress | 0 | 0 |
| intact | 1220 | 1220 |
| retried_tasks | 21 | 21 |
| stored_books | 1220 | 1220 |
| unlisted | 0 | 0 |
| unchecked_digests | 0 | 0 |

Tasks with more than one attempt (reconcile-after): 21.

| kind | book_id | attempts | state | owner | claimed_at | completed_at | last_error |
|---|---|---|---|---|---|---|---|
| index | 8106 | 5 | done | pc-1423 | 2026-12-11T10:08:23.688Z | 2026-12-11T10:08:30.926Z | write book 8106 to the index: index version 1: drop previous postings of book 8106: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 14540 | 5 | done | pc-1423 | 2026-12-11T10:08:13.306Z | 2026-12-11T10:08:30.667Z | write book 14540 to the index: index version 1: drop previous postings of book 14540: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 21198 | 2 | done | pc-1416 | 2026-12-11T09:34:54.926Z | 2026-12-11T09:34:57.241Z | write book 21198 to the index: index version 1: drop previous postings of book 21198: write exception: write errors: [Write results unavailable from 10.22.146.79:27018 :: caused by :: futurize :: caused by :: Connection reset by peer] |
| index | 22148 | 2 | done | pc-1424 | 2026-12-11T09:34:54.974Z | 2026-12-11T09:34:56.658Z | write book 22148 to the index: index version 1: drop previous postings of book 22148: write exception: write errors: [Write results unavailable from 10.22.146.79:27018 :: caused by :: futurize :: caused by :: Connection closed by peer] |
| index | 22215 | 2 | done | pc-1415 | 2026-12-11T09:34:54.975Z | 2026-12-11T09:34:57.374Z | write book 22215 to the index: index version 1: drop previous postings of book 22215: write exception: write errors: [Write results unavailable from 10.22.146.79:27018 :: caused by :: futurize :: caused by :: Connection reset by peer] |
| index | 23193 | 2 | done | pc-1423 | 2026-12-11T09:49:30.247Z | 2026-12-11T09:49:34.314Z |  |
| index | 33672 | 2 | done | pc-1423 | 2026-12-11T09:49:30.263Z | 2026-12-11T09:49:31.672Z |  |
| index | 39866 | 5 | done | pc-1423 | 2026-12-11T10:08:19.813Z | 2026-12-11T10:08:31.024Z | write book 39866 to the index: index version 1: drop previous postings of book 39866: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 53263 | 5 | done | pc-1423 | 2026-12-11T10:08:20.07Z | 2026-12-11T10:08:30.761Z | write book 53263 to the index: index version 1: drop previous postings of book 53263: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 54188 | 2 | done | pc-1423 | 2026-12-11T09:49:30.35Z | 2026-12-11T09:49:34.47Z |  |
| index | 54514 | 2 | done | pc-1423 | 2026-12-11T09:49:30.373Z | 2026-12-11T09:49:34.476Z |  |
| index | 59143 | 5 | done | pc-1423 | 2026-12-11T10:08:19.887Z | 2026-12-11T10:08:29.642Z | write book 59143 to the index: index version 1: drop previous postings of book 59143: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 59870 | 2 | done | pc-1423 | 2026-12-11T09:49:30.397Z | 2026-12-11T09:49:35.013Z |  |
| index | 62964 | 5 | done | pc-1423 | 2026-12-11T10:08:23.504Z | 2026-12-11T10:08:29.935Z | write book 62964 to the index: index version 1: drop previous postings of book 62964: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 66342 | 2 | done | pc-1423 | 2026-12-11T09:49:30.406Z | 2026-12-11T09:49:34.322Z |  |
| index | 68315 | 2 | done | pc-1415 | 2026-12-11T09:49:30.428Z | 2026-12-11T09:49:34.417Z |  |
| index | 69303 | 5 | done | pc-1423 | 2026-12-11T10:08:22.635Z | 2026-12-11T10:08:28.957Z | write book 69303 to the index: index version 1: drop previous postings of book 69303: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 70731 | 5 | done | pc-1424 | 2026-12-11T10:08:28.73Z | 2026-12-11T10:08:34.309Z | write book 70731 to the index: index version 1: drop previous postings of book 70731: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 70843 | 2 | done | pc-1415 | 2026-12-11T09:49:30.389Z | 2026-12-11T09:49:31.348Z |  |
| index | 73953 | 5 | done | pc-1423 | 2026-12-11T10:08:23.515Z | 2026-12-11T10:08:32.587Z | write book 73953 to the index: index version 1: drop previous postings of book 73953: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 78894 | 2 | done | pc-1415 | 2026-12-11T09:49:30.417Z | 2026-12-11T09:49:32.638Z |  |

Books not intact (reconcile-after): 0.

## Batch  (freshness)

|  |  |
|---|---|
| Submitted (s) | — |
| Visible everywhere (s) | — |
| books | 0 |
| ingested | 0 |
| indexed | 0 |
| visible_on_all | 0 |
| failed | 0 |
| never_visible | [] |
| freshness_median | 0s |
| freshness_p95 | 0s |
| freshness_max | 0s |
| ingest_books_per_second | 0.00 |
| index_postings_per_second | 0 |
| probe_queries | 0 |
| probe_query_errors | 0 |

## Errors of the control steps

- control batch: control stopped: batch fault-3 stopped before every book was visible or failed: a book of the batch is already on the task list: book 62905 is indexed
