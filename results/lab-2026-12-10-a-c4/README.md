# Run `lab-2026-12-10-a-c4`: Design A with four workers

First scaling block of Design A in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 2.4, #2 of the queue). Configuration C4: the four workers serve searches.

| | |
|---|---|
| Date | 2026-12-10, 15:47:11 (second 0) to 15:57:52 UTC |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-a-load`, right after it: snapshot 2, 1,020 books |
| Command | `scripts/block.sh scaling lab-2026-12-10-a-c4 pc-1426 scaling-1 deploy/cluster/lab.hosts`, on `pc-1426` |
| Settings | levels `1,25,100,200`, 3 repetitions, ramp 10 s, hold 30 s, warm-up 20 s at 25 clients |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Clients | Searches/s | Mean ms | p95 ms | Errors |
|---|---|---|---|---|
| 1 | 1,116.5 ± 11.1 | 0.8 | 0.9 | 0 % |
| 25 | 26,333.1 ± 183.4 | 0.7 | 1.1 | 0 % |
| 100 | 33,575.9 ± 75.8 | 2.6 | 4.6 | 0 % |
| 200 | **33,781.3 ± 461.6** | 4.8 | 11.9 | 0 % |

- **The load generator is the limit, not the cluster.** At 200 clients `pc-1426` uses 11.2 CPU
  cores of its 12, each worker about 3.3 of its 8 and `pc-1427` 2.8 (`summary.md`,
  "Resources"). As in the rehearsal (`lab-2026-12-09-a-levels`), 33,781 searches/s is a lower
  bound for Design A, set by k6 (`DECISIONS.md` #28).
- From 100 clients up the largest latency is about 1 s (1,007 ms), while the p95 stays at 12 ms.
  This is left for the analysis of the results.
- **Batch `scaling-1` at 25 clients:** 35 of 35 books visible on the four workers, freshness
  median 56.6 s, max 58.6 s. Index throughput 41,084 postings/s. The probe sent 3,832 queries,
  with no errors.
- **Stale answers:** 17,018 answers from an older snapshot than one already served, in seconds
  627–628, while the four workers switched to the snapshot with the batch, as in the rehearsal.
  Left for the analysis of the results.
- `k6 update` ends with exit 103: expected, `block.sh` stops it once the batch is visible.

## Video

Scene 4 of `docs/video_script.md` (workload and healthy routing) was filmed during this block
with the screen recorder of `pc-1427`. The recorder uses some CPU on `pc-1427`, which at 2.8 cores
of 12 was not the limit.

## Files

- `pc-1426/`: `block.txt`, the k6 outputs (`k6-*.csv`, `.json`, `.txt`; the per-request
  `k6-*-raw.csv.gz`), the control output of the batch, and the machine's logs and samples.
- One folder per machine: the docker logs, `status.txt`, `collect.txt`, `samples.csv`,
  `sampler-meta.txt` and `SHA256SUMS`.
- `clocks.txt`: the offsets of the session, read at 14:58–14:59 UTC (see `lab-2026-12-10-a-load`).

## Large files

5 files (774 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-10` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-10 --pattern 'lab-2026-12-10-a-c4.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-10-a-c4/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-10-a-c4/$path"; done
```

| File | MB |
|---|---|
| `pc-1415/boogle-pc-1415-worker-1.txt.gz` | 78 |
| `pc-1416/boogle-pc-1416-worker-1.txt.gz` | 79 |
| `pc-1423/boogle-pc-1423-worker-1.txt.gz` | 80 |
| `pc-1424/boogle-pc-1424-worker-1.txt.gz` | 81 |
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 456 |
