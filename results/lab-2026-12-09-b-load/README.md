# Run `lab-2026-12-09-b-load`: Design B deployed with the sixth computer, and the base load

Last run of the rehearsal of 2026-12-09 (`RUNBOOK.md`, "Rehearsal lab session (2026-12-09)", step
6.2). It rehearses the switch from Design A to Design B and B's base load with the sixth computer,
`pc-1426`, as the load generator.

| | |
|---|---|
| Date | 2026-12-09, 15:02–15:24 UTC: Design A down at about 15:02:09, Design B checked at about 15:13, loads 15:15–15:20 |
| Tag / commit | `lab-2026-12-09` / `8bc801a1d75db70e97f06d5aa1b4c7bbbfb9ca35` (every `*/collect.txt`) |
| Cluster file | `deploy/cluster/lab-b.hosts` as committed in `0902884`, with `pc-1426` as `loadgen` (see `lab-2026-12-09-a-load`) |
| Machines | `docs/cluster/inventory.md`, session 2026-12-09 |
| Clocks | `clocks.txt` (read at 12:45); at 15:13 `node.sh status` gave a largest `offset_ms` of 1 |
| Corpus | smoke set (20 books), then base set (1,000 books), from the mirror on `pc-1426` |

## Topology

| Machine | LAN IP | Kind | Roles | MongoDB members |
|---|---|---|---|---|
| `pc-1427` | 10.22.146.91 | infra | – | `boogle`, `boogle-config`, `boogle-rs1` |
| `pc-1424` | 10.22.146.88 | worker | ingestion, indexing, search | `boogle`, `boogle-config` |
| `pc-1423` | 10.22.146.87 | worker | ingestion, indexing, search | `boogle`, `boogle-config` |
| `pc-1415` | 10.22.146.79 | worker | ingestion, indexing, search | `boogle-rs1` (preferred primary) |
| `pc-1416` | 10.22.146.80 | worker | ingestion, indexing, search | `boogle-rs1` |
| `pc-1426` | 10.22.146.90 | loadgen | – | – (book mirror, Consul agent, `mongos`, `control`) |

`node.sh status` at about 15:13: six Consul members `alive`, three replica sets with a primary
(`boogle-rs1` on `pc-1415`), chunks `MinKey → lentement` on `boogle` and `lentement → MaxKey` on
`boogle-rs1`, balancer off, four workers in the routing pool.

## Results

| Step | Control output (`pc-1426/`) | Result |
|---|---|---|
| Smoke load | `control-20261209T151559Z.txt` | 20 of 20 indexed, 0 failed, 4.023 s (4.97 books/s) |
| Base load | `control-20261209T151705Z.txt` | 1,000 of 1,000 indexed, 0 failed, **2 min 0.092 s (8.33 books/s)** |
| Query check | `control-20261209T151950Z.txt` | **29 of 29** expected answers, 0 mismatched, 1,020 books |

- **The switch from A to B took about 11.5 min**, from the first `node.sh down` to Design B
  checked. `RUNBOOK.md` uses that figure for Thursday.
- The base load took 1.7 times as long as in Design A (`lab-2026-12-09-a-load`: 1 min 10.5 s).
  The mean index step was 3.66 s against 2.16 s in A. These are single loads, so they are not a
  measured comparison (statement §4.1); the paired runs are Thursday's.
- `runreport` does not apply: this run has no experiment block.
- At the end, `node.sh down` on the six machines and `bundle.sh stop` on the laptop.

## Files

One folder per machine: the docker logs (with `mongos` and the MongoDB members), `status.txt`,
`collect.txt`, `samples.csv`, `sampler-meta.txt` and `SHA256SUMS`. `pc-1426/` also has the
three control outputs.
