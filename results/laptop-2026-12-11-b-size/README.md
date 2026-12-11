# Run `laptop-2026-12-11-b-size`: size of the MongoDB database with the whole corpus

Not a lab run. The lab sessions did not record how much disk the MongoDB database takes, which the
corpus scale analysis (`scripts/corpus_scale.py`) needs. The size depends on the data and on the
MongoDB version, not on the computer, so it was measured on the Integrador's laptop: a single-host
Design B rehearsal (`deploy/cluster/single-host-b.example.hosts`) with the same images as the lab
and the same 1,220 books. Its timings mean nothing: nine `mongod` and four workers shared one
laptop. Only the sizes are used.

| | |
|---|---|
| Date | 2026-12-11, 17:39:42 to 17:46:45 UTC |
| Computer | the Integrador's laptop, Windows 11 with Docker Desktop (WSL2) |
| Code | branch `main` at `c91f790`; since `lab-2026-12-10` only `internal/runreport` changed |
| Images | `boogle-engine/worker` and `boogle-engine/control` loaded from the `lab-2026-12-10` bundle (SHA-256 checked against its `manifest.txt`); `mongo:7`, MongoDB 7.0.45, the version of the lab |
| Layout | the lab's Design B: shards `boogle` and `boogle-rs1`, 3 members each, split at `lentement`, config server replica set, WiredTiger cache 0.25 GB |
| Corpus | the `smoke`, `base` and `update` sets of `corpus/manifest.csv`: 20 + 1,000 + 200 books from the mirror |

## Commands

From the repository root, with the local compose stack stopped (`docker compose stop`), as
`RUNBOOK.md` asks for a single-host rehearsal:

```bash
F=deploy/cluster/single-host-b.hosts
for m in b-infra b-w1 b-w2 b-w3 b-w4; do scripts/node.sh data $m $F; done
scripts/node.sh init b-infra $F
for m in b-infra b-w1 b-w2 b-w3 b-w4 b-lg; do scripts/node.sh up $m $F; done
for set in smoke base update; do
  scripts/node.sh control b-lg $F -- -ids "$(awk -F, -v s=$set 'NR > 1 && $1 == s { print $2 }' corpus/manifest.csv | paste -sd, -)"
done
scripts/node.sh control b-lg $F -- -check-queries /usr/share/boogle/expected/smoke+base+update.json
```

Then `collStats` and `dbStats` through `mongos`, and `du -sb` of `/data/db` in every `mongod`
container. Afterwards the rehearsal was removed with `docker compose -p <machine> down -v`.

## Files

- `load.txt`: the `run finished` line of each set and the query check, filtered from the output
  of `node.sh control`.
- `stats.txt`: MongoDB version; `collStats` of every collection of the database `boogle`, in total
  and per shard; `dbStats`; the exact count of postings in total and on each side of the split.
- `disk.txt`: bytes of `/data/db` and of its journal in each `mongod` container.

## Results

- **Load:** 1,220 books indexed, none failed; 29 of 29 queries with the expected answers.
- **One copy of the database is 1.53 GB:** postings data 238 MB on disk (446 MB before
  compression), postings indexes 1.29 GB, books and tasks under 2 MB. The indexes are 84 % of it.
- **Postings:** 7,285,222, the same count as Design A's snapshot of 1,220 books in the lab. The
  shards hold 3,636,953 (`boogle`, below `lentement`) and 3,648,269 (`boogle-rs1`).
- **The lab counts of `boogle-rs1` were low.** `pc-1427/status.txt` of `lab-2026-12-11-b-f3` and
  `lab-2026-12-11-b-f4`, with these same 1,220 books, gives 3,636,953 postings on `boogle`, exactly
  as here, but 3,397,364 on `boogle-rs1`: 250,905 fewer. That count comes from `$collStats`, the
  collection's metadata, which MongoDB documents as possibly inaccurate after an unclean shutdown,
  and the member of `boogle-rs1` on `pc-1415` crashed during `lab-2026-12-11-b-load`. The query
  check after `b-f3`'s recovery found no wrong answer either: 29 of 29.
- **Data directories** (`disk.txt`) are larger than the `collStats` sizes: each one also holds a
  300 MB journal, the oplog and the `config` and `local` databases.
