# Run `lab-2026-12-09-a-levels`: the short check that fixes the client levels

Second run of the rehearsal of 2026-12-09 (`RUNBOOK.md`, "Rehearsal lab session (2026-12-09)",
step 4). It is one scaling block of Design A in C4 (four workers). It uses six client levels and one
repetition, `LEVELS=1,25,100,200,400,800`, to find where the system saturates and choose the four
levels of Thursday (`DECISIONS.md` #28, "la prueba corta de los niveles de clientes").

| | |
|---|---|
| Date | 2026-12-09, 13:34:22 (second 0) to about 13:41 UTC |
| Tag / commit | `lab-2026-12-09` / `8bc801a1d75db70e97f06d5aa1b4c7bbbfb9ca35` (every `*/collect.txt`) |
| Cluster | as in `lab-2026-12-09-a-load`, same deployment, right after it |
| Command | `LEVELS=1,25,100,200,400,800 REPETITIONS=1 scripts/block.sh scaling lab-2026-12-09-a-levels pc-1426 scaling-1 deploy/cluster/lab.hosts`, on `pc-1426` |
| Index state | snapshot 2 (1,020 books), then the batch `scaling-1` (35 books) |
| Summary | `summary.md`, `timeline.csv` and `resources.csv`, written by `go run ./cmd/runreport` |

## Results

| Clients | Searches/s | p95 ms | Errors |
|---|---|---|---|
| 1 | 1,127 | 0.9 | 0 % |
| 25 | 26,213 | 1.1 | 0 % |
| 100 | **32,441** | 5.0 | 0 % |
| 200 | 31,927 | 11.5 | 0 % |
| 400 | 29,208 | 29.9 | 0 % |
| 800 | 31,847 | 39.9 | 0 % |

- **Saturated at 200 clients:** the searches/s do not grow from 100 to 200 (the rule of #28 asks
  for at least 10 %). So Thursday keeps the default levels, `1,25,100,200` (#28, "Elegidos").
- **The load generator saturates first, not the cluster.** From 100 clients up, `pc-1426` uses
  10.7–11.7 CPU cores of its 12 threads. Each worker uses about 3 of its 8 cores, and `pc-1427`
  about 2.5 (`summary.md`, "Resources", each computer). So 32,441 searches/s is a lower bound for
  Design A, set by k6. #28 records it as a declared limit of the comparison.
- From 100 clients up, the largest latency is about 1 s (1,001–1,068 ms) at every level, while
  the p95 stays under 40 ms. This is left for the analysis of the results (A1 in `PLAN.md`).
- **Batch `scaling-1` at 25 clients:** 35 of 35 books visible on the four workers, freshness median
  43.4 s, max 45.4 s. The index throughput was 39,100 postings/s. The probe sent 2,996 queries,
  with no errors.
- **Threads per worker (§2.1):** the four workers show 8 ingest claim loops, 8 concurrent index
  updates, `GOMAXPROCS` 8 and 8 CPUs. This is the first time the table comes out of a lab run.
- `k6 update` ends with exit 103: expected, `block.sh` stops it once the batch is visible.

## What went wrong

- **`collect.sh send` on `pc-1427` was refused with HTTP 413.** The gateway's log was 1.99 GB: it
  logs every search, and `collect.sh` sent the whole `docker logs`. Fixed in the room: the file was
  gzipped in the outbox, `SHA256SUMS` was recomputed and the upload was done by hand with `curl`.
  Fixed for good in `9ebfb5b` (L5): each send is gzipped and covers only its own run.
- The first `runreport` read no gateway lines, because it did not read `.gz` logs. The
  `summary.md` in this folder was written again on 2026-12-09 evening with `runreport` from `main`
  after L5, which reads them.

## Files

- `pc-1426/`: `block.txt`, the k6 outputs (`k6-*.csv`, `.json`, `.txt`; the per-request
  `k6-*-raw.csv.gz`), the control output of the batch, and the machine's logs and samples.
- One folder per machine: the docker logs, `status.txt`, `collect.txt`, `samples.csv`,
  `sampler-meta.txt` and `SHA256SUMS`.
- The four worker logs arrived uncompressed and were gzipped on the laptop after `accept`.
  `SHA256SUMS` still lists the uncompressed file: check them with `gzip -cd <file>.gz | sha256sum`.
- **Files too large for git** are listed in "Large files" below and kept as assets of a GitHub
  Release.

## Large files

5 files (475 MB) are over 25 MB and are not in git (`DECISIONS.md` #28, "Logs grandes").
They are assets of the GitHub Release `lab-2026-12-09` of this repository, named
`<run_id>.<machine>.<file>`. `large-files.txt` lists each one with its SHA-256 and size; the
`.gitignore` of this folder keeps the local copies out of commits. To restore them, from `results/`:

```bash
gh release download lab-2026-12-09 --pattern 'lab-2026-12-09-a-levels.*' --dir /tmp/assets
awk '!/^#/ { print $4, $3 }' lab-2026-12-09-a-levels/large-files.txt | while read asset path; do mv "/tmp/assets/$asset" "lab-2026-12-09-a-levels/$path"; done
```

| File | MB |
|---|---|
| `pc-1415/boogle-pc-1415-worker-1.txt.gz` | 44 |
| `pc-1416/boogle-pc-1416-worker-1.txt.gz` | 51 |
| `pc-1423/boogle-pc-1423-worker-1.txt.gz` | 52 |
| `pc-1424/boogle-pc-1424-worker-1.txt.gz` | 47 |
| `pc-1427/boogle-pc-1427-nginx-1.txt.gz` | 280 |
