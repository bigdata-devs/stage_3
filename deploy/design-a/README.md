# Design A deployment: full local index copies

Every search instance holds a complete copy of the inverted index in memory. Indexing workers write
the index into the MongoDB datamart as in the common base, and publish it as a versioned snapshot in
Garage; every search instance downloads each new snapshot, checks it and swaps it in at once. The
design, its rules and its measurements are in [`docs/design_a.md`](../../docs/design_a.md) and
`DECISIONS.md` #25.

Design A is the common base (`deploy/compose.*.yml`, `scripts/node.sh`) plus the settings in
[`design.env`](design.env). It needs no compose file of its own. A cluster file selects it with one
line:

```
DESIGN=a
```

`scripts/node.sh env <machine>` then shows `design=a publish_quiet=10s publish_max_wait=2m
search_index=snapshots`. A key set in the cluster file itself (for example `PUBLISH_QUIET=30s`)
wins over `design.env`.

| Setting | Value | What it does |
|---|---|---|
| `PUBLISH_QUIET` | `10s` | X: publish 10 s after the last index task (`-publish-quiet`) |
| `PUBLISH_MAX_WAIT` | `2m` | T_max: publish at most 2 min after the first unpublished index task (`-publish-max-wait`) |
| `SEARCH_INDEX` | `snapshots` | search answers from the latest published snapshot held in memory (`-search-index`) |

To deploy it on the lab machines, follow `RUNBOOK.md` with a cluster file that has `DESIGN=a`, as
`deploy/cluster/lab.hosts` of the session of 2026-12-04.
