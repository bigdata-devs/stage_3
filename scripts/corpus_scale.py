#!/usr/bin/env python3
"""Corpus scale analysis of Design A and Design B (DECISIONS.md #7, #29).

The corpus has 1,220 books, against about 70,000 in Project Gutenberg. This script
measures how the cost of each design depends on the corpus, and extrapolates it:

    1. search time by document-frequency band, from the per-request k6 results
       (k6-update-raw.csv.gz, 25 clients) of the paired scaling runs, with the
       number of books each band's queries match (corpus/workload.json);
    2. size per book: postings, Design A's snapshot (its export log lines in
       the Design A runs of 2026-12-10), Design A's index in each search instance's memory
       (worker containers of a-c4 against b-c4), and one copy of the MongoDB
       database (results/laptop-2026-12-11-b-size, measured on the laptop);
    3. the same sizes for 10,000 and 70,000 books, growing in proportion to the
       books, set against the lab computers in docs/cluster/inventory.md.

It writes docs/analysis/corpus_scale.md and corpus_scale.csv (the search time of
each band, design and configuration).

Usage, from the repository root:

    python scripts/corpus_scale.py

Requires Python 3.10 or later and nothing outside its standard library.
"""

from __future__ import annotations

import argparse
import csv
import gzip
import importlib.util
import json
import re
import statistics
import sys
from dataclasses import dataclass
from pathlib import Path


def load_comparison():
    path = Path(__file__).with_name("compare_designs.py")
    spec = importlib.util.spec_from_file_location("compare_designs", path)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    return module


compare = load_comparison()

BANDS = (
    ("stop_word", "a lone stop word, not indexed"),
    ("no_match", "matches no book"),
    ("rare", "in at most {rare:.0%} of the books"),
    ("mid", "in more than {rare:.0%} and less than {common:.0%} of the books"),
    ("common", "in at least {common:.0%} of the books"),
)
SNAPSHOT_RUNS = "lab-2026-12-10-a-*"
MEMORY_RUNS = {"A": "lab-2026-12-10-a-c4", "B": "lab-2026-12-10-b-c4"}
MEMORY_BOOKS = 1020
LAPTOP_RUN = "laptop-2026-12-11-b-size"
WORKER = "pc-1416"
INFRA = "pc-1427"
TARGETS = (10_000, 70_000)
MONGO_COPIES = 3
SEARCH_INSTANCES = 4
EXPORTED = re.compile(r'"\[PUBLISH\] snapshot exported".* books=(\d+) postings=(\d+) bytes=(\d+)')
STAT = re.compile(r"(\w+)=(\S+)")
MB = 1_000_000
GB = 1_000_000_000
GIB = 1024 ** 3


@dataclass
class BandTime:
    design: str
    config: str
    run_id: str
    band: str
    searches: int
    p50_ms: float
    p95_ms: float


@dataclass
class Sizes:
    books: int
    postings: int
    snapshot_points: list[tuple[int, int, int]]
    index_memory_mb: float
    mongo_total: int
    mongo_indexes: int
    mongo_postings_storage: int

    def snapshot_per_book(self) -> float:
        (first_books, _, first_bytes), (last_books, _, last_bytes) = self.snapshot_points[0], self.snapshot_points[-1]
        return (last_bytes - first_bytes) / (last_books - first_books)

    def memory_per_book(self) -> float:
        return self.index_memory_mb * MB / MEMORY_BOOKS


def percentile(sorted_values: list[float], share: float) -> float:
    return sorted_values[min(len(sorted_values) - 1, int(share * len(sorted_values)))]


def band_of(tags: str) -> str:
    return next((tag.split("=", 1)[1] for tag in tags.split("&") if tag.startswith("band=")), "")


def band_durations(raw: Path) -> dict[str, list[float]]:
    durations: dict[str, list[float]] = {}
    with gzip.open(raw, "rt", encoding="utf-8", newline="") as handle:
        for row in csv.DictReader(handle):
            if row["metric_name"] == "http_req_duration" and row["name"] == "GET /search":
                durations.setdefault(band_of(row["extra_tags"]), []).append(float(row["metric_value"]))
    return durations


def band_times(results: Path) -> list[BandTime]:
    times = []
    for config, suffix, _workers in compare.CONFIGS:
        for design in compare.DESIGNS:
            run_id = f"{compare.SESSION}-{design.lower()}-{suffix}"
            durations = band_durations(results / run_id / "pc-1426" / "k6-update-raw.csv.gz")
            for band, _rule in BANDS:
                values = sorted(durations.get(band, []))
                if values:
                    times.append(BandTime(design, config, run_id, band, len(values),
                                          percentile(values, 0.5), percentile(values, 0.95)))
    return times


def band_books(workload: dict) -> dict[str, tuple[int, float]]:
    matched = {}
    for band, _rule in BANDS:
        books = [query["books"] for query in workload["queries"] if query["band"] == band]
        matched[band] = (len(books), statistics.median(books) if books else 0)
    return matched


def snapshot_points(results: Path) -> list[tuple[int, int, int]]:
    points = set()
    for log in sorted(results.glob(f"{SNAPSHOT_RUNS}/pc-*/boogle-pc-*-worker-1.txt.gz")):
        with gzip.open(log, "rt", encoding="utf-8", errors="replace") as handle:
            points.update(tuple(map(int, match.groups())) for match in map(EXPORTED.search, handle) if match)
    return sorted(points)


def worker_memory_mb(results: Path, run_id: str) -> float:
    with (results / run_id / "resources.csv").open(encoding="utf-8") as handle:
        values = [float(row["mem_mb"]) for row in csv.DictReader(handle)
                  if row["window"].startswith("levels-") and row["scope"] == "container"
                  and row["name"].endswith("-worker-1")]
    return statistics.mean(values)


def laptop_stats(results: Path) -> dict[str, dict[str, str]]:
    stats = {}
    for line in (results / LAPTOP_RUN / "stats.txt").read_text(encoding="utf-8").splitlines():
        words = line.split()
        if words and words[0] in ("database", "collection"):
            stats[f"{words[0]} {words[1]}"] = dict(STAT.findall(line))
        elif words and words[0] == "postings":
            stats["postings"] = dict(STAT.findall(line))
    return stats


def measured_sizes(results: Path) -> Sizes:
    stats = laptop_stats(results)
    database, postings = stats["database boogle"], stats["collection postings_v1"]
    return Sizes(books=int(stats["collection books_v1"]["count"]), postings=int(stats["postings"]["exact_count"]),
                 snapshot_points=snapshot_points(results),
                 index_memory_mb=worker_memory_mb(results, MEMORY_RUNS["A"]) - worker_memory_mb(results, MEMORY_RUNS["B"]),
                 mongo_total=int(database["total_size"]), mongo_indexes=int(database["index_size"]),
                 mongo_postings_storage=int(postings["storage_size"]))


def computer(inventory: Path, name: str) -> dict[str, str]:
    for table in compare.tables_in(inventory.read_text(encoding="utf-8").splitlines()):
        for row in table:
            if row.get("hostname") == name and "RAM" in row:
                return row
    raise ValueError(f"{name} is not in {inventory}")


def capacity_bytes(cell: str) -> float:
    number = float(re.match(r"[\d.]+", cell).group())
    return number * GIB if "GiB" in cell or cell.endswith("G") else number


def free_disk(machine: dict[str, str]) -> str:
    return machine["disco libre"].replace("G", " GiB")


def thousands(value: float) -> str:
    return f"{round(value, -3):,.0f}"


def size(value: float) -> str:
    if value >= GB:
        return f"{value / GB:,.1f} GB"
    return f"{value / MB:,.0f} MB" if value >= 10 * MB else f"{value / MB:,.1f} MB"


def band_rule(band: str, workload: dict) -> str:
    rule = dict(BANDS)[band]
    return rule.format(rare=workload["rare_max_share"], common=workload["common_min_share"])


def bands_table(workload: dict, matched: dict[str, tuple[int, float]]) -> list[str]:
    header = ["Band", "Rule (share of the books a query matches)", "Queries",
              f"Median books matched (of {workload['books']:,})", "At 70,000 books"]
    rows = [[band, band_rule(band, workload), str(matched[band][0]), f"{matched[band][1]:,.0f}",
             f"{matched[band][1] * TARGETS[-1] / workload['books']:,.0f}"] for band, _rule in BANDS]
    return compare.table(header, rows)


def times_table(times: list[BandTime]) -> list[str]:
    header = ["Config", "Band", "A searches", "A p50 ms", "A p95 ms", "B searches", "B p50 ms", "B p95 ms", "B p50 / A p50"]
    by_key = {(time.config, time.band, time.design): time for time in times}
    rows = []
    for config, _suffix, _workers in compare.CONFIGS:
        for band, _rule in BANDS:
            time_a, time_b = by_key.get((config, band, "A")), by_key.get((config, band, "B"))
            if time_a and time_b:
                rows.append([config, band, f"{time_a.searches:,}", f"{time_a.p50_ms:.1f}", f"{time_a.p95_ms:.1f}",
                             f"{time_b.searches:,}", f"{time_b.p50_ms:.1f}", f"{time_b.p95_ms:.1f}",
                             f"{time_b.p50_ms / time_a.p50_ms:.0f}×"])
    return compare.table(header, rows)


def per_book_table(sizes: Sizes) -> list[str]:
    header = ["What", "Measured", "Books", "Per book", "Where it comes from"]
    first, last = sizes.snapshot_points[0], sizes.snapshot_points[-1]
    rows = [
        ["Postings", f"{sizes.postings:,}", f"{sizes.books:,}", f"{sizes.postings / sizes.books:,.0f}",
         f"`{LAPTOP_RUN}`; Design A's snapshot of 1,220 books in the lab had the same count"],
        ["Design A snapshot (gob + gzip, in Garage)", f"{size(first[2])} → {size(last[2])}", f"{first[0]:,} → {last[0]:,}",
         f"{sizes.snapshot_per_book() / 1000:,.1f} KB", "`[PUBLISH] snapshot exported` lines of the Design A runs of 2026-12-10, first and last"],
        ["Design A index in each search instance's memory", f"{sizes.index_memory_mb:,.0f} MB", f"{MEMORY_BOOKS:,}",
         f"{sizes.memory_per_book() / 1000:,.0f} KB",
         f"worker containers of `{MEMORY_RUNS['A']}` minus those of `{MEMORY_RUNS['B']}`, mean of the scaling levels"],
        ["MongoDB database, one copy", size(sizes.mongo_total), f"{sizes.books:,}",
         f"{sizes.mongo_total / sizes.books / MB:,.2f} MB",
         f"`{LAPTOP_RUN}`: data and indexes; the same in both designs"],
        ["  of which postings indexes", size(sizes.mongo_indexes), f"{sizes.books:,}",
         f"{sizes.mongo_indexes / sizes.books / MB:,.2f} MB", "`{term, book_id}` unique, `_id`, `book_id`"],
        ["  of which postings data (compressed)", size(sizes.mongo_postings_storage), f"{sizes.books:,}",
         f"{sizes.mongo_postings_storage / sizes.books / 1000:,.0f} KB", "WiredTiger with snappy"],
    ]
    return compare.table(header, rows)


def extrapolation_table(sizes: Sizes, worker: dict[str, str], infra: dict[str, str]) -> list[str]:
    books = (sizes.books, *TARGETS)
    snapshot = [sizes.snapshot_per_book() * count for count in books]
    memory = [sizes.memory_per_book() * count for count in books]
    mongo = [sizes.mongo_total / sizes.books * count for count in books]
    header = ["What", *[f"{count:,} books" for count in books], "Limit in the lab"]
    rows = [
        ["Postings", *[f"{sizes.postings / sizes.books * count / 1e6:,.1f} M" for count in books], "—"],
        ["A: snapshot, one copy in Garage", *map(size, snapshot), "—"],
        ["A: index in memory, each search instance", *map(size, memory), f"{worker['RAM']} of RAM on a worker"],
        ["A: index in memory, the 4 instances together", *[size(value * SEARCH_INSTANCES) for value in memory], "—"],
        ["MongoDB, one copy (A and B)", *map(size, mongo), "—"],
        ["MongoDB, the 3 copies (A and B)", *[size(value * MONGO_COPIES) for value in mongo], "—"],
        ["A: MongoDB on each data computer (a whole copy)", *map(size, mongo), f"{free_disk(worker)} free disk"],
        ["B: MongoDB on a shard member (half a copy)", *[size(value / 2) for value in mongo], f"{free_disk(worker)} free disk"],
        [f"B: MongoDB on {INFRA} (a member of both shards)", *map(size, mongo), f"{free_disk(infra)} free disk"],
    ]
    return compare.table(header, rows)


def fits_until(per_book: float, capacity: float) -> int:
    return int(capacity / per_book)


def report(workload: dict, matched, times: list[BandTime], sizes: Sizes, worker: dict[str, str],
           infra: dict[str, str]) -> str:
    memory_limit = fits_until(sizes.memory_per_book(), capacity_bytes(worker["RAM"]))
    disk_limit = fits_until(sizes.mongo_total / sizes.books, capacity_bytes(worker["disco libre"]))
    parts = [
        "# Corpus scale: how each design's cost grows with the number of books",
        "",
        "Generated by `scripts/corpus_scale.py`; do not edit by hand. The corpus has 1,220 books",
        "(`DECISIONS.md` #7); Project Gutenberg has about 70,000.",
        "",
        "## Search time by document-frequency band",
        "",
        "Each query of the workload (`corpus/workload.json`) has a band: the share of the books it matches,",
        f"measured on the {workload['books']:,} books loaded before the searches. The longer its postings list, the",
        "more a search reads.",
        "",
        *bands_table(workload, matched),
        "",
        "Searches of the update phase of each paired scaling run (25 clients, while a batch is indexed), from",
        "`pc-1426/k6-update-raw.csv.gz`. Percentiles are nearest-rank over every search of the band.",
        "",
        *times_table(times),
        "",
        "## Size per book",
        "",
        *per_book_table(sizes),
        "",
        "## Extrapolation",
        "",
        "Every size grows in proportion to the books: an assumption, since new books also bring new words.",
        "The lab computers are those of `docs/cluster/inventory.md`.",
        "",
        *extrapolation_table(sizes, worker, infra),
        "",
        f"- **Design A** keeps a whole index in each search instance's memory. At this rate it fills the",
        f"  {worker['RAM']} of a worker at about {thousands(memory_limit)} books, before counting the operating system,",
        "  the other containers, the room Go's garbage collector needs, and the second snapshot a worker",
        "  holds while it swaps versions. Adding search instances does not help: each one holds it all.",
        f"- **Both designs** keep the same MongoDB database, whose indexes are most of its size. One copy",
        f"  fills the {free_disk(worker)} free on a lab computer at about {thousands(disk_limit)} books. Design A puts a",
        "  whole copy on each data computer; Design B puts half a copy on each shard member, but",
        f"  `{INFRA}` holds a member of each shard, so a whole copy too. A third shard would halve it again.",
        "- **Design B** reads each word's postings from MongoDB for every search, so its time grows with",
        f"  the books a word matches: a median common query reads about {matched['common'][1]:,.0f} postings",
        f"  now and would read about {thousands(matched['common'][1] * TARGETS[-1] / workload['books'])} at "
        f"{TARGETS[-1]:,} books.",
        "",
    ]
    return "\n".join(parts)


def csv_rows(times: list[BandTime]) -> list[dict[str, object]]:
    return [time.__dict__ for time in times]


def write_csv(path: Path, rows: list[dict[str, object]]) -> None:
    with path.open("w", newline="", encoding="utf-8") as handle:
        writer = csv.DictWriter(handle, fieldnames=list(rows[0]), lineterminator="\n")
        writer.writeheader()
        writer.writerows(rows)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--results", type=Path, default=Path("results"))
    parser.add_argument("--workload", type=Path, default=Path("corpus/workload.json"))
    parser.add_argument("--inventory", type=Path, default=Path("docs/cluster/inventory.md"))
    parser.add_argument("--out", type=Path, default=Path("docs/analysis"))
    args = parser.parse_args()
    workload = json.loads(args.workload.read_text(encoding="utf-8"))
    times = band_times(args.results)
    sizes = measured_sizes(args.results)
    worker, infra = computer(args.inventory, WORKER), computer(args.inventory, INFRA)
    args.out.mkdir(parents=True, exist_ok=True)
    text = report(workload, band_books(workload), times, sizes, worker, infra)
    (args.out / "corpus_scale.md").write_text(text, encoding="utf-8", newline="\n")
    write_csv(args.out / "corpus_scale.csv", csv_rows(times))
    print(f"wrote {args.out / 'corpus_scale.md'} and {args.out / 'corpus_scale.csv'}")


if __name__ == "__main__":
    main()
