# Run `lab-2026-12-10-a-base`: Design A with one worker

Fourth scaling block of Design A in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 2.5, #6 of the queue). The base configuration: `pc-1424`, `pc-1423` and
`pc-1415` were paused with `scripts/node.sh pause`, so only `pc-1416` serves searches.

| | |
|---|---|
| Date | 2026-12-10, 16:47:21 (second 0) to 16:57:53 UTC |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-a-load`, after `a-c2` |
| Command | `scripts/block.sh scaling lab-2026-12-10-a-base pc-1426 scaling-4 deploy/cluster/lab.hosts`, on `pc-1426` |
| Settings | levels `1,25,100,200`, 3 repetitions, ramp 10 s, hold 30 s, warm-up 20 s at 25 clients |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Clients | Searches/s | Mean ms | p95 ms | Errors |
|---|---|---|---|---|
| 1 | 1,151.6 ± 26.4 | 0.7 | 0.9 | 0 % |
| 25 | 18,842.2 ± 93.0 | 1.1 | 2.6 | 0 % |
| 100 | 19,945.1 ± 298.4 | 4.7 | 14.7 | 0 % |
| 200 | **20,127.1 ± 84.5** | 9.5 | 29.6 | 0 % |

- **Here the worker is the limit.** At 200 clients `pc-1416` uses 7.8 CPU cores of its 8, while
  `pc-1426` uses 6.3 of its 12 (`summary.md`, "Resources"). This is the only Design A
  configuration whose capacity is set by the cluster and not by the load generator.
- **Batch `scaling-4` at 25 clients:** 35 of 35 books visible on `pc-1416`, freshness median
  54.9 s, max 55.9 s. Index throughput 54,177 postings/s. The probe sent 924 queries, with no
  errors.
- No stale answer: with one worker there is no older snapshot to serve.
- `k6 update` ends with exit 103: expected, `block.sh` stops it once the batch is visible.

## Files

As in `lab-2026-12-10-a-c4`.

## Large files

2 files (504 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-10` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-10 --pattern 'lab-2026-12-10-a-base.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-10-a-base/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-10-a-base/$path"; done
```

| File | MB |
|---|---|
| `pc-1416/boogle-pc-1416-worker-1.txt.gz` | 205 |
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 298 |
