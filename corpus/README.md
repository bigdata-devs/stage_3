# Corpus

The fixed set of Project Gutenberg books that every Stage 3 experiment uses. The book files are
not in Git (about 0.5 GB); this folder holds what makes them reproducible and checkable:

| File | Contents |
|---|---|
| `manifest.csv` | One row per book: `set,book_id,bytes,sha256`, in selection order |
| `selection.json` | How the manifest was produced: date, seed, catalog URL and SHA-256, download source, set sizes, total bytes |
| `mirror/` (ignored) | The book files, laid out as `<id>/pg<id>.txt`, the URL layout of the Gutenberg cache |
| `cache/` (ignored) | The downloaded Gutenberg catalog and the log of the selection run |

The decisions behind it are `DECISIONS.md` #7 (sets and sizes) and #8 (download source).

## Sets

| Set | Books | Purpose |
|---|---|---|
| `smoke` | 20 | The books of the Stage 2 official session, with known expected search results |
| `base` | 1000 | The published index that search benchmarks run against |
| `update` | 200 | Books outside the base, for ingestion, indexing and index-freshness runs and for work in flight during fault injection |

The selection of 2026-11-14 holds 1220 books, 485,359,717 bytes (smoke 10.2 MB, base 398.7 MB,
update 76.4 MB); seven candidates were skipped because the mirror answered 404.

## How the books were selected

1. Download the public-domain Gutenberg catalog
   (`https://www.gutenberg.org/cache/epub/feeds/pg_catalog.csv`) and keep the rows whose `Type` is
   `Text`.
2. Remove the smoke books and rank the rest by the SHA-256 of `boogle-corpus:<seed>:<id>`
   (lowercase hexadecimal, ties broken by ID), with seed `2026`. The order depends only on the
   seed and the IDs, so anyone can recompute it with any SHA-256 tool.
3. Walk the ranking and download each book from the official Gutenberg mirror
   `https://gutenberg.pglaf.org/cache/epub/<id>/pg<id>.txt`, one download every 2 seconds, with up to
   3 attempts on transient errors. Skip any book the mirror does not serve or whose text lacks the
   `*** START OF THE PROJECT GUTENBERG EBOOK` / `*** END OF ...` markers, checked with the same
   splitter the crawler uses, so every selected book is one the system can ingest.
4. The first 1000 usable books form `base` and the next 200 form `update`. The language and size
   mix is Gutenberg's natural one: no filter by language or length.

Gutenberg's robot policy reserves `www.gutenberg.org` for people and directs automated downloads
to its mirrors, which is why the source is `gutenberg.pglaf.org`. The catalog is a single file the
site publishes for machine use.

## The checksums and the team archive

Gutenberg regenerates the files under `cache/epub` periodically, so a book downloaded later may
not match its checksum. The **team archive** (the `mirror/` folder packed with `tar`, kept on the
team drive) is therefore the canonical copy of the corpus, and the checksums are what proves any
copy is identical to it.

| Archive | Size | SHA-256 | Where |
|---|---|---|---|
| `boogle-corpus-mirror.tar.gz` | 179,555,058 bytes | `1024151372726534e7c34b3614803f4e916d4dee1330ba71e36b55d1e4c4360e` | `Boogle` folder of Tomás's Google Drive (ask him for access) |

```bash
tar -czf boogle-corpus-mirror.tar.gz -C corpus mirror      # pack (after a complete select)
tar -xzf boogle-corpus-mirror.tar.gz -C corpus              # unpack on another laptop
go run ./cmd/corpus verify                                  # prove the copy matches the manifest
```

## Commands

All commands run from the repository root; `-h` lists every flag of a command.

```bash
go run ./cmd/corpus select    # rebuild the manifest from the catalog (resumes: books already in mirror/ are not downloaded again)
go run ./cmd/corpus fetch     # without the archive: download every manifest book mirror/ lacks, checking each checksum
go run ./cmd/corpus verify    # check mirror/ against the manifest, offline; exit status 1 on any difference
go run ./cmd/corpus serve -addr :8080    # serve mirror/ over HTTP; GET /healthz answers 200
go run ./cmd/corpus expect -set smoke   # expected answers of queries.txt for a set, into expected/smoke.json
```

`fetch` lists the books the mirror now serves with different bytes, or no longer serves; for those,
only the team archive has the exact file.

## Expected query results

`queries.txt` is a fixed list of search queries, and `expected/<sets>.json` holds the answer each
one must get once those sets are indexed: the total and the ordered book IDs of the first page
(limit 20, the search API default). `expect` computes them without the cluster, from the books of
`mirror/` (each one checked against its checksum), with the same tokenizer as the services and
the ranking of the search API: books that contain every query word, by the sum of their
frequencies, highest first, ties by lowest book ID (`DECISIONS.md` #23).

```bash
go run ./cmd/corpus expect -set smoke            # -> expected/smoke.json
go run ./cmd/corpus expect -set base             # -> expected/base.json
go run ./cmd/corpus expect -set smoke,base       # both sets indexed together -> expected/smoke+base.json
```

Both files are committed and copied into the images at `/usr/share/boogle/expected`, so the lab
needs no Go. `control -check-queries` compares them with the gateway's answers
([docs/control.md](../docs/control.md#query-check-mode)). Changing `queries.txt`, the tokenizer,
the ranking or the manifest means regenerating them in the same commit.

## Using the local mirror

`serve` runs on the load-generator laptop, which is never fault-injected (`DECISIONS.md` #8). The
crawlers download from it exactly as they would from Gutenberg; only the base URL changes:

```bash
go run ./cmd/corpus serve -addr :8080
# crawler/ingestion flag on every node:
-base-url http://<laptop-lan-ip>:8080
```

With the single-host compose stack, the override `deploy/compose.local-mirror.yml` sets that flag
(`CORPUS_MIRROR_URL`, by default the corpus server on the machine running Docker).
`scripts/measure_corpus_load.sh [smoke|base|update]` uses it to load one set into a throwaway
compose project and print the Control Module's run summary; it is how the base load time in
`DECISIONS.md` #7 was measured.
