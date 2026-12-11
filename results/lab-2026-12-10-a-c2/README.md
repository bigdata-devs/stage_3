# Run `lab-2026-12-10-a-c2`: Design A with two workers

Third scaling block of Design A in the fifth lab session (`RUNBOOK.md`, "Fifth lab session
(2026-12-10)", step 2.5, #5 of the queue). Configuration C2: `pc-1424` (since `a-c3`) and `pc-1423`
were paused with `scripts/node.sh pause`, so two workers serve searches: `pc-1415` and `pc-1416`.

| | |
|---|---|
| Date | 2026-12-10, 16:27:36 (second 0) to 16:38:04 UTC |
| Tag / commit | `lab-2026-12-10` / `cce11a94f4b10855c514522e37972c7a71822a48` (every `*/collect.txt`) |
| Cluster | the deployment of `lab-2026-12-10-a-load`, after `a-c3` |
| Command | `scripts/block.sh scaling lab-2026-12-10-a-c2 pc-1426 scaling-3 deploy/cluster/lab.hosts`, on `pc-1426` |
| Settings | levels `1,25,100,200`, 3 repetitions, ramp 10 s, hold 30 s, warm-up 20 s at 25 clients |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Clients | Searches/s | Mean ms | p95 ms | Errors |
|---|---|---|---|---|
| 1 | 1,069.8 ± 236.7 | 0.8 | 1.2 | 0 % |
| 25 | 23,769.3 ± 3,122.1 | 0.9 | 1.4 | 0 % |
| 100 | 30,045.1 ± 3,184.5 | 2.9 | 7.3 | 0 % |
| 200 | **31,294.1 ± 2,565.4** | 5.6 | 12.7 | 0 % |

**Repetitions 2 and 3 are contaminated** (see "What went wrong"), which explains the wide
intervals. At 200 clients the three repetitions gave 32,354, 30,291 and 31,237 searches/s
(`pc-1426/k6-levels-{1,2,3}.txt`). **Repetition 1 is clean**: compare it with the other
configurations.

- At 200 clients each worker uses about 6.5–6.7 CPU cores of its 8 and `pc-1426` 9.9 of its 12
  (`summary.md`, "Resources"). With two workers the cluster comes close to being the limit.
- **Batch `scaling-3` at 25 clients:** 35 of 35 books visible on both workers, freshness median
  46.4 s, max 47.9 s. Index throughput 50,456 postings/s. The probe sent 1,590 queries, with no
  errors.
- **Stale answers:** 313, in second 617, while the workers switched snapshots (see `a-c4`).
- `k6 update` ends with exit 103: expected, `block.sh` stops it once the batch is visible.

## What went wrong

- **A teammate used `pc-1415` (a browser game) during the block**, from about 16:32 on. That
  computer is one of the two serving workers. Its CPU use outside the containers
  (`pc-1415/samples.csv`, the host line minus the containers) was 0.5–0.8 cores per minute during
  repetition 1 (16:28–16:31), and 1.5–2.3 cores per minute from 16:32, during repetitions 2 and
  3. Its memory at 200 clients is also about 1.7 GB above `pc-1416`'s.
- The block was not repeated: there was no spare update batch, and repeating it would have
  changed the index state of every later block. Repetition 1 is the clean measurement of C2.

## Files

As in `lab-2026-12-10-a-c4`.

## Large files

3 files (695 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-10` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-10 --pattern 'lab-2026-12-10-a-c2.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-10-a-c2/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-10-a-c2/$path"; done
```

| File | MB |
|---|---|
| `pc-1415/boogle-pc-1415-worker-1.txt.gz` | 127 |
| `pc-1416/boogle-pc-1416-worker-1.txt.gz` | 158 |
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 411 |
