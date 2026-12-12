# Recommendation: Design A for the tested workload

Written by hand from the generated tables, which hold every figure with its run ID and unit:
[`scaling.md`](scaling.md), [`faults.md`](faults.md) and [`corpus_scale.md`](corpus_scale.md).
When this file and a table disagree, the table wins: it is regenerated from `results/`.

## The question

Set before measuring (`DECISIONS.md` #28): a digital library puts its search engine into
production, with many searches and an update now and then (a base of 1,020 books, then batches of
the 200-book update). Which architecture should it deploy? Both designs share the corpus, the
tokenizer, the query mix and seed, the expected answers, the book store (Garage) and the task
list in a MongoDB replica set (#26), and the lab computers; only the index differs:

- **Design A** (#25): every search instance holds a full copy of the index in memory, loaded from
  versioned snapshots that a `publish` task exports to Garage.
- **Design B** (#3): the index lives in MongoDB, sharded by term in two shards of three members,
  and every search reads it through `mongos`.

## Results side by side

| Measure | Design A | Design B | Source |
|---|---|---|---|
| Capacity with p95 ≤ 500 ms and errors < 1 %, 4 workers (C4) | 33,781 ± 462 searches/s at 200 clients, p95 11.9 ms | 206 ± 2 searches/s at 25 clients, p95 199 ms | `lab-2026-12-10-a-c4`, `lab-2026-12-10-b-c4` ([`scaling.md`](scaling.md)) |
| Capacity, 1 worker to 4 | 20,127 → 33,781 searches/s | 189 → 206 searches/s | the four paired configurations |
| What stopped it | the load generator `pc-1426` from C3 on (11.2 of 12 cores) | one `mongod` on `pc-1427` (11.98 of 12 cores) at every size | "Where each design stops scaling" |
| CPU per 1,000 searches/s (C4) | 0.47 cores | 69 cores | "Cost of the capacity" |
| Network per 1,000 searches/s (C4), received plus sent | 9.1 MB/s | 36.2 MB/s | "Cost of the capacity" |
| Searches needing one shard against both (B's remote access), C4, 25 clients | 0.7–0.8 ms mean in every group (control) | 116 ms (lower) and 125 ms (upper) mean; 125 ms with both shards | "Remote access in Design B" |
| Median search latency by band, C4, 25 clients | 0.5–0.7 ms in every band | 0.7 ms (stop word) to 135 ms (common) | [`corpus_scale.md`](corpus_scale.md) |
| Freshness of a new book (median) | 44–57 s | 1–4 ms | "Freshness of the update batch" |
| Indexing rate during the update | 41,084–54,177 postings/s | 18,966–29,363 postings/s | same table |
| 1 computer down (F1) | no failed search, no second without service | no failed search, no second without service | `lab-2026-12-10-a-f1`, `lab-2026-12-10-b-f1` ([`faults.md`](faults.md)) |
| 2 computers down (F2) | no failed search | no failed search | `lab-2026-12-10-a-f2`, `lab-2026-12-11-b-f2` |
| 3 computers down (F3) | 4 failed of 2,114,045, no second without service (within A's limit) | 10,951 failed of 31,951, 6 s without service (limit test) | `lab-2026-12-10-a-f3`, `lab-2026-12-11-b-f3` |
| 2 of the 3 members of the shard `boogle` and of the config servers down (F4) | not run: a limit test of Design B only | 17,560 failed of 39,438, 16 s without service (limit test) | `lab-2026-12-11-b-f4` |
| Books lost after the fault | none in 3 runs | none in 4 runs; 6 index tasks failed in `b-f3` and were retried after the window | "Integrity (§5.3)" |
| Stale answers during the fault runs | 5 to 22,453 per run, while instances switch snapshots | none | "Availability (§5.2)" |
| Index memory in each search instance | ~285 KB per book (291 MB for 1,020 books) | none: the worker holds no index | [`corpus_scale.md`](corpus_scale.md) |
| MongoDB on disk, one copy | 1.26 MB per book, in both designs | 1.26 MB per book, half on each shard member except `pc-1427` | `laptop-2026-12-11-b-size` |

## The choice

**Design A**, for the workload of the question. What decided it:

1. **Capacity.** A serves between 107 and 173 times more searches per second than B at every
   size, and its measured ceiling is the load generator's, not its own. B does not scale with the
   workers at all: every search reads postings from the two shard primaries, and the busiest
   `mongod` saturates `pc-1427` with one worker as with four.
2. **Latency that does not depend on the word.** A answers a common word as fast as a rare one,
   because it reads a local map. B's time grows with the length of the postings list, about 11
   times from a rare word to a common one, and the list grows with the corpus.
3. **Availability under faults.** A kept serving with 3 of its 5 computers down, 4 failed searches
   in 2.1 million and no second without service. B was continuously available within its declared
   limit (2 computers), and lost service for 6 s and 16 s beyond it, when a shard had no primary.
4. **Cost.** A uses about 0.5 CPU cores per 1,000 searches/s against 69 for B, on the same five
   computers and about the same memory in total (29 GB, mostly the operating system and MongoDB).

The price is **freshness**: a new book becomes searchable in A after about a minute, the time to
export, publish and load a full snapshot, against milliseconds in B. For a library that adds
books now and then, a minute is acceptable; that is the trade-off we accept.

## Trade-offs that mattered

- **Speed against freshness.** A searches a local copy, so it is fast and independent of MongoDB
  while searching, and it pays with a minute of delay and with **stale answers** during a
  snapshot switch: for a few seconds one instance answers from the new version and another from
  the old one (the bounded lag of #25, counted in [`faults.md`](faults.md)). B always answers from
  the latest index.
- **Memory against a shared bottleneck.** A copies the whole index into every search instance; B
  keeps one sharded copy, but then every search depends on the shard primaries, and in this lab on
  one computer.
- **Indexing.** A indexed the update about twice as fast as B (41,084–54,177 against
  18,966–29,363 postings/s). Both write the postings to MongoDB; in B the writes go to the same
  shard primaries that every search reads, and the one on `pc-1427` was already saturated, which
  is the likely cause. These runs do not isolate it.

## Limits of the choice

- **The index must fit in each search instance's memory.** At about 285 KB per book, a worker's
  15.5 GiB holds about 58,000 books before counting the operating system, the other containers,
  Go's garbage collector and the second snapshot held during a switch; Project Gutenberg has
  about 70,000. Adding instances does not help: each one holds the whole index.
- **A minute of freshness, and stale answers while it passes.** Measured with batches of 35 books;
  a much larger update means a larger snapshot to export and load.
- **Components A still depends on.** The gateway, the Consul server and Garage, a single node
  since the cut of 2026-12-02 (#26), run on `pc-1427`: A's declared limit never includes it, and
  no fault test of either design stopped it. The MongoDB replica set needs two of its three members
  (`pc-1427`, `pc-1424`, `pc-1423`) for indexing and publishing to continue. Without that
  majority, A's searches should keep working from the last loaded snapshot while new books wait
  (#26); no test of A took the majority away.
- **A small corpus.** 1,220 books against about 70,000; the extrapolation assumes every size
  grows in proportion to the books ([`corpus_scale.md`](corpus_scale.md)).

## What would change the decision

- **A catalogue beyond about 50,000 books**, or search instances with less memory: A's full
  copies stop fitting. At 285 KB per book a worker's 15.5 GiB would hold about 58,000 books, but
  the operating system, the other containers, Go's garbage collector and the second snapshot of a
  switch need part of it, so the practical limit is lower. Then B, or a partitioned Design A that keeps each part in memory.
- **Updates that must be searchable within seconds**, such as a news archive: B, whose freshness
  was milliseconds.
- **A write-heavy workload** with frequent snapshots, where A's export and load would run almost
  continuously.

## Inconclusive results and the experiment that would resolve them

- **A's real capacity.** From C3 on, the load generator `pc-1426` used 11.2 of its 12 cores while
  A's busiest worker used 3.3 to 4.4 of 8, so 33,781 searches/s is a lower bound for 4 workers.
  Running k6 from two load-generator computers at once would find A's own ceiling.
- **B's capacity with other read settings.** B was limited by one `mongod` primary on `pc-1427`,
  read with `primaryPreferred`. Reading from secondaries (`nearest`), more shards, or moving the
  shard primaries off the infrastructure computer might raise it. A paired run with only that
  setting changed would tell how far.
- **The extrapolation to 70,000 books.** It is linear, from 1,220 books. Loading 10,000 real books
  in both designs and repeating the C4 run would test it, at the cost of hours of loading per
  design.

## The hypotheses of #28 (H14)

- **A searches faster and scales almost linearly with the instances:** faster, yes, by two orders
  of magnitude. Linear scaling could not be confirmed past C2, because the load generator saturated
  first.
- **A uses more memory and shows updates later (about 34 s to 2.5 min):** yes, about 285 KB per
  book in each instance and 44–57 s of freshness.
- **B sees updates within seconds:** yes, within milliseconds.
- **B can saturate on `pc-1427`, where every search is merged:** yes, but the saturation is the
  `mongod` primary of the shard `boogle` on that computer, not the `mongos` merging the results.
- **B's searches suffer while indexing:** partly. In C4 at 25 clients, B's p95 was 199 ms
  without a batch (`scaling.md`) and about 321 ms while the update batch was indexed, with the
  mean barely changing (121 to 128 ms); A's went from 1.1 to about 1.6 ms. The values while
  indexing are nearest-rank over every search of the update phase of
  `pc-1426/k6-update-raw.csv.gz` in `lab-2026-12-10-a-c4` and `lab-2026-12-10-b-c4`, not a
  generated table.
