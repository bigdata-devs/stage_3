# Run `lab-2026-12-10-a-c3`: Design A with three workers

Second scaling block of Design A in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 2.5, #4 of the queue). Configuration C3: `pc-1424` was paused before it with
`scripts/node.sh pause` (only its worker stops; its MongoDB member keeps running), so three
workers serve searches: `pc-1423`, `pc-1415` and `pc-1416`.

| | |
|---|---|
| Date | 2026-12-10, 16:10:51 (second 0) to 16:21:18 UTC |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-a-load`, after `a-c4` |
| Command | `scripts/block.sh scaling lab-2026-12-10-a-c3 pc-1426 scaling-2 deploy/cluster/lab.hosts`, on `pc-1426` |
| Settings | levels `1,25,100,200`, 3 repetitions, ramp 10 s, hold 30 s, warm-up 20 s at 25 clients |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Clients | Searches/s | Mean ms | p95 ms | Errors |
|---|---|---|---|---|
| 1 | 1,114.9 ± 6.6 | 0.8 | 0.9 | 0 % |
| 25 | 26,079.1 ± 35.8 | 0.8 | 1.1 | 0 % |
| 100 | 33,416.2 ± 421.5 | 2.6 | 4.7 | 0 % |
| 200 | **33,654.2 ± 381.9** | 4.8 | 12.0 | 0 % |

- **Same capacity as C4, because the load generator is still the limit:** at 200 clients
  `pc-1426` uses 11.2 CPU cores of its 12, and each of the three workers about 4.3 of its 8
  (`summary.md`, "Resources"). The workers carry more load each than in C4 (3.3 cores), but
  still have room.
- **Batch `scaling-2` at 25 clients:** 35 of 35 books visible on the three workers, freshness
  median 43.9 s, max 45.9 s. Index throughput 47,642 postings/s. The probe sent 2,290 queries,
  with no errors.
- **Stale answers:** 2,362, in second 616, while the workers switched snapshots (see `a-c4`).
- `k6 update` ends with exit 103: expected, `block.sh` stops it once the batch is visible.

## Files

As in `lab-2026-12-10-a-c4`. `pc-1424/status.txt` lists its Consul agent, MongoDB member and sampler, and no worker.

## Large files

4 files (750 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-10` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-10 --pattern 'lab-2026-12-10-a-c3.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-10-a-c3/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-10-a-c3/$path"; done
```

| File | MB |
|---|---|
| `pc-1415/boogle-pc-1415-worker-1.txt.gz` | 103 |
| `pc-1416/boogle-pc-1416-worker-1.txt.gz` | 105 |
| `pc-1423/boogle-pc-1423-worker-1.txt.gz` | 101 |
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 442 |
