# Run lab-2026-12-11-b-f3

|  |  |
|---|---|
| Block | fault, batch fault-3 |
| Failed machines | pc-1424, pc-1415, pc-1416 |
| Ran from | pc-1426 (pc-1426) |
| Second 0 | 2026-12-11T10:05:19.000Z |
| Gateway | http://10.22.146.91:7003 |
| k6 | grafana/k6:2.4.0 (docker) |
| Clocks | records of other machines aligned with clocks.txt |

Times are seconds from second 0, on the clock of pc-1426.

## Steps

| Step | Started (s) | Finished (s) | Exit |
|---|---|---|---|
| k6 fault | -29.997 | 492.816 | 99 |
| control batch | 0.003 | 480.305 | 0 |
| control reconcile-during | 150.002 | 155.691 | 0 |
| control reconcile-after | 493.384 | 498.001 | 0 |

## Threads per worker (§2.1)

| Machine | Node | Roles | Ingest claim loops (-workers) | Index concurrency (-max-concurrent-updates) | GOMAXPROCS | CPUs |
|---|---|---|---|---|---|---|
| pc-1415 | pc-1415 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1416 | pc-1416 | ingestion,indexing,search | 8 | 8 | 8 | 8 |
| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 8 | 8 |

One process per worker; each search request runs on its own goroutine. Last start of each worker.

## Fault

| Machine | Planned kill | Kill started | Killed containers | Restore started | Healthy | Down for (s) |
|---|---|---|---|---|---|---|
| pc-1415 | 60.000 | 60.003 | boogle-pc-1415-worker-1, boogle-pc-1415-consul-1, boogle-pc-1415-mongos-1, boogle-pc-1415-mongo-rs1-1 | 180.003 | 190.298 | 130.295 |
| pc-1416 | 60.000 | 60.002 | boogle-pc-1416-worker-1, boogle-pc-1416-mongos-1, boogle-pc-1416-consul-1, boogle-pc-1416-mongo-rs1-1 | 180.003 | 190.392 | 130.390 |
| pc-1424 | 60.000 | 60.002 | boogle-pc-1424-worker-1, boogle-pc-1424-mongos-1, boogle-pc-1424-consul-1, boogle-pc-1424-mongo-1, boogle-pc-1424-mongo-config-1 | 180.003 | 190.561 | 130.559 |

## Availability (§5.2)

| Window | From (s) | To (s) | Length (s) | Answered/s | Searches | Failed | Timed out | Error % | p50 ms | p95 ms | max ms | Retried by the gateway | Stale answers |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| before the fault | 0.000 | 60.002 | 60.0 | 180.1 | 10804 | 0 | 0 | 0.00 | 142.7 | 228.3 | 445.9 | 0 | 0 |
| down | 60.002 | 180.003 | 120.0 | 171.4 | 20572 | 2 | 0 | 0.01 | 150.7 | 242.0 | 727.8 | 25 | 0 |
| recovering | 180.003 | 190.561 | 10.6 | 40.7 | 11379 | 10949 | 0 | 96.22 | 164.2 | 7436.1 | 7835.2 | 4 | 0 |
| after | 190.561 | 492.465 | 301.9 | 171.1 | 51649 | 0 | 0 | 0.00 | 148.3 | 238.9 | 627.0 | 0 | 0 |

- Seconds with no answered search, while k6 had clients (no service): 6 s in 1 periods: [183, 188]

- Seconds with at least one failed search: 2 s in 2 periods: [67, 67] [189, 189]

- Seconds with a search the gateway retried on another instance: 5 s in 3 periods: [60, 60] [67, 69] [180, 180]

- Seconds with a stale answer (an older snapshot than one already served; Design A): none.

Searches the gateway retried on another instance in the windows above: 29.

| Instance tried first | Retried searches |
|---|---|
| 10.22.146.79:7000 | 10 |
| 10.22.146.80:7000 | 7 |
| 10.22.146.88:7000 | 12 |

The gateway logs whole seconds: an answer in the second where two windows meet counts in the later one, so each answer counts once. k6 counts a retried search that ended well as answered.

## Resources (§4.2)

Whole cluster, computers summed, without the load generator pc-1426:

| Window | Computers | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | 5 | 13.93 | 25526 | 7.85 |
| down | 5 | 12.71 | 21862 | 8.78 |
| recovering | 5 | 4.59 | 23088 | 2.13 |
| after | 5 | 14.02 | 24048 | 6.85 |

Each computer:

| Window | Computer | CPU cores | Memory MB | Network MB/s |
|---|---|---|---|---|
| before the fault | pc-1415 | 0.82 | 5110 | 2.03 |
| before the fault | pc-1416 | 0.32 | 3522 | 0.60 |
| before the fault | pc-1423 | 0.46 | 5541 | 0.66 |
| before the fault | pc-1424 | 0.40 | 4079 | 0.48 |
| before the fault | pc-1426 | 0.23 | 2813 | 0.76 |
| before the fault | pc-1427 | 11.94 | 7273 | 4.08 |
| down | pc-1415 | 0.03 | 2941 | 0.01 |
| down | pc-1416 | 0.03 | 2875 | 0.01 |
| down | pc-1423 | 0.68 | 5533 | 1.94 |
| down | pc-1424 | 0.03 | 3199 | 0.01 |
| down | pc-1426 | 0.30 | 2802 | 4.83 |
| down | pc-1427 | 11.94 | 7314 | 6.80 |
| recovering | pc-1415 | 0.29 | 3251 | 0.13 |
| recovering | pc-1416 | 0.34 | 3216 | 0.02 |
| recovering | pc-1423 | 0.47 | 5564 | 0.63 |
| recovering | pc-1424 | 0.73 | 3852 | 0.70 |
| recovering | pc-1426 | 0.15 | 2771 | 0.03 |
| recovering | pc-1427 | 2.76 | 7205 | 0.64 |
| after | pc-1415 | 0.82 | 3834 | 1.78 |
| after | pc-1416 | 0.42 | 3415 | 0.50 |
| after | pc-1423 | 0.44 | 5484 | 0.48 |
| after | pc-1424 | 0.49 | 4012 | 0.47 |
| after | pc-1426 | 0.24 | 2801 | 0.61 |
| after | pc-1427 | 11.84 | 7302 | 3.62 |

Load generator pc-1426, to check it was not the bottleneck:

| Window | CPU cores | Memory MB |
|---|---|---|
| before the fault | 0.23 | 2813 |
| down | 0.30 | 2802 |
| recovering | 0.15 | 2771 |
| after | 0.24 | 2801 |

Every computer and container, window by window, is in resources.csv.

## Readiness and routing (§3.3)

|  | Ready instances (probe) | Routing pool (gateway) |
|---|---|---|
| Size before the fault → while down | 4 → 1 | 4 → 1 |
| First left (s after the kill) | 7.805 | 7.564 |
| All failed ones left (s after the kill) | 11.813 | 11.663 |
| First back (s after healthy) | -0.970 | -10.224 |
| All back (s after healthy) | 0.289 | 0.119 |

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
| failed | 0 | 6 |
| in_progress | 15 | 0 |
| intact | 1205 | 1214 |
| retried_tasks | 27 | 27 |
| stored_books | 1220 | 1220 |
| unlisted | 0 | 0 |
| unchecked_digests | 0 | 0 |

Tasks with more than one attempt (reconcile-after): 27.

| kind | book_id | attempts | state | owner | claimed_at | completed_at | last_error |
|---|---|---|---|---|---|---|---|
| index | 8106 | 5 | done | pc-1423 | 2026-12-11T10:08:23.688Z | 2026-12-11T10:08:30.926Z | write book 8106 to the index: index version 1: drop previous postings of book 8106: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 11357 | 5 | failed | pc-1423 | 2026-12-11T10:08:08.634Z | 2026-12-11T10:08:23.681Z | write book 11357 to the index: index version 1: drop previous postings of book 11357: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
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
| index | 61933 | 5 | failed | pc-1423 | 2026-12-11T10:08:04.833Z | 2026-12-11T10:08:19.87Z | write book 61933 to the index: index version 1: drop previous postings of book 61933: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 62137 | 5 | failed | pc-1423 | 2026-12-11T10:08:04.763Z | 2026-12-11T10:08:19.794Z | write book 62137 to the index: index version 1: drop previous postings of book 62137: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 62364 | 5 | failed | pc-1423 | 2026-12-11T10:08:08.431Z | 2026-12-11T10:08:23.51Z | write book 62364 to the index: index version 1: drop previous postings of book 62364: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 62905 | 5 | failed | pc-1423 | 2026-12-11T10:08:07.583Z | 2026-12-11T10:08:22.627Z | write book 62905 to the index: index version 1: drop previous postings of book 62905: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 62964 | 5 | done | pc-1423 | 2026-12-11T10:08:23.504Z | 2026-12-11T10:08:29.935Z | write book 62964 to the index: index version 1: drop previous postings of book 62964: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 66342 | 2 | done | pc-1423 | 2026-12-11T09:49:30.406Z | 2026-12-11T09:49:34.322Z |  |
| index | 67338 | 5 | failed | pc-1423 | 2026-12-11T10:08:08.424Z | 2026-12-11T10:08:23.497Z | write book 67338 to the index: index version 1: drop previous postings of book 67338: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 68315 | 2 | done | pc-1415 | 2026-12-11T09:49:30.428Z | 2026-12-11T09:49:34.417Z |  |
| index | 69303 | 5 | done | pc-1423 | 2026-12-11T10:08:22.635Z | 2026-12-11T10:08:28.957Z | write book 69303 to the index: index version 1: drop previous postings of book 69303: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 70731 | 5 | done | pc-1424 | 2026-12-11T10:08:28.73Z | 2026-12-11T10:08:34.309Z | write book 70731 to the index: index version 1: drop previous postings of book 70731: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 70843 | 2 | done | pc-1415 | 2026-12-11T09:49:30.389Z | 2026-12-11T09:49:31.348Z |  |
| index | 73953 | 5 | done | pc-1423 | 2026-12-11T10:08:23.515Z | 2026-12-11T10:08:32.587Z | write book 73953 to the index: index version 1: drop previous postings of book 73953: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] |
| index | 78894 | 2 | done | pc-1415 | 2026-12-11T09:49:30.417Z | 2026-12-11T09:49:32.638Z |  |

Books not intact (reconcile-after): 6.

| book_id | class | details | ingest | index |
|---|---|---|---|---|
| 11357 | failed | task failed: write book 11357 to the index: index version 1: drop previous postings of book 11357: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] | done by pc-1416 after 1 attempt(s) | failed by pc-1423 after 5 attempt(s) |
| 61933 | failed | task failed: write book 61933 to the index: index version 1: drop previous postings of book 61933: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] | done by pc-1424 after 1 attempt(s) | failed by pc-1423 after 5 attempt(s) |
| 62137 | failed | task failed: write book 62137 to the index: index version 1: drop previous postings of book 62137: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] | done by pc-1423 after 1 attempt(s) | failed by pc-1423 after 5 attempt(s) |
| 62364 | failed | task failed: write book 62364 to the index: index version 1: drop previous postings of book 62364: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] | done by pc-1415 after 1 attempt(s) | failed by pc-1423 after 5 attempt(s) |
| 62905 | failed | task failed: write book 62905 to the index: index version 1: drop previous postings of book 62905: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] | done by pc-1415 after 1 attempt(s) | failed by pc-1423 after 5 attempt(s) |
| 67338 | failed | task failed: write book 67338 to the index: index version 1: drop previous postings of book 67338: write exception: write errors: [Write results unavailable from failing to target a host in the shard boogle-rs1 :: caused by :: Could not find host matching read preference { mode: "primary" } for set boogle-rs1] | done by pc-1424 after 1 attempt(s) | failed by pc-1423 after 5 attempt(s) |

## Batch fault-3 (freshness)

|  |  |
|---|---|
| Submitted (s) | 59.030 |
| Visible everywhere (s) | 195.355 |
| books | 20 |
| ingested | 20 |
| indexed | 14 |
| visible_on_all | 14 |
| failed | 6 |
| never_visible | [] |
| freshness_median | 2ms |
| freshness_p95 | 55ms |
| freshness_max | 55ms |
| ingest_books_per_second | 38.05 |
| index_postings_per_second | 611 |
| probe_queries | 138 |
| probe_query_errors | 82 |

