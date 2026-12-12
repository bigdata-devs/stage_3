#!/usr/bin/env python3
"""Side-by-side scaling tables of Design A and Design B (DECISIONS.md #28, #29).

Reads the summary.md that `go run ./cmd/runreport` wrote for each paired scaling
run of the S3 lab session (2026-12-10) and writes:

    docs/analysis/scaling.md    the tables, with run IDs and units
    docs/analysis/scaling.csv   one row per design, configuration and client
                                level: the values behind the tables and figures

The core counts of each computer come from docs/cluster/inventory.md. Nothing is
measured again: every value is the one runreport already wrote for that run.

Usage, from the repository root:

    python scripts/compare_designs.py
    python scripts/compare_designs.py --results results --out docs/analysis

Requires Python 3.10 or later and nothing outside its standard library.
"""

from __future__ import annotations

import argparse
import csv
import re
from dataclasses import dataclass, field
from pathlib import Path

SESSION = "lab-2026-12-10"
CONFIGS = (
    ("Base", "base", 1),
    ("C2", "c2", 2),
    ("C3", "c3", 3),
    ("C4", "c4", 4),
)
DESIGNS = ("A", "B")
LOAD_GENERATOR = "pc-1426"
GUARANTEE = "p95 ≤ 500 ms and errors < 1 %"

CI_VALUE = re.compile(r"^\s*(-?[\d.]+)\s*(?:±\s*([\d.]+))?\s*$")
CAPACITY_LINE = re.compile(
    r"\*\*Capacity with guarantee:\*\* ([\d.]+) ± ([\d.]+) searches/s at (\d+) clients \(p95 ([\d.]+) ± ([\d.]+) ms\)"
)
COST_LINE = re.compile(
    r"\*\*Cost per capacity:\*\* ([\d.]+) CPU cores and (\d+) MB of memory per 1,000 searches/s "
    r"\(the cluster used ([\d.]+) cores and (\d+) MB on (\d+) computers\)"
)
SHARD_CLIENTS = 25
SPLIT_TERM = "lentement"
SHARDS = ("lower", "upper", "both", "none")
SHARD_NAMES = {"lower": "lower shard", "upper": "upper shard", "both": "both shards", "none": "none (stop word)"}
DURATION = re.compile(r"^([\d.]+)(ms|s)$")
NOTES = (
    "`lab-2026-12-10-a-c2`: repetitions 2 and 3 are contaminated by foreign use of `pc-1415`, one of",
    "its two workers; repetition 1 is the clean measurement (its README).",
    "`lab-2026-12-10-b-base` at 200 clients: the gateway lost its only search instance, whose readiness",
    "check timed out, and answered at once with errors: 99.36 % failed (its README).",
)

K6_TIMEOUT_S = 60

@dataclass
class Level:
    clients: int
    repetitions: int
    searches_per_s: float
    searches_per_s_ci: float
    mean_ms: float
    p95_ms: float
    p95_ms_ci: float
    max_ms: float
    error_pct: float
    meets_guarantee: bool


@dataclass
class Run:
    design: str
    config: str
    workers: int
    run_id: str
    levels: list[Level] = field(default_factory=list)
    capacity: dict[str, float] = field(default_factory=dict)
    cost: dict[str, float] = field(default_factory=dict)
    computers: dict[int, dict[str, float]] = field(default_factory=dict)
    network: dict[int, dict[str, float]] = field(default_factory=dict)
    cluster_network: dict[int, float] = field(default_factory=dict)
    shards: dict[int, dict[str, dict[str, float]]] = field(default_factory=dict)
    batch: dict[str, str] = field(default_factory=dict)


def section_lines(text: str, heading: str) -> list[str]:
    lines = text.splitlines()
    start = next(index for index, line in enumerate(lines) if line.startswith(heading))
    level = heading.split(" ")[0]
    body = []
    for line in lines[start + 1:]:
        marker = line.split(" ")[0]
        if set(marker) == {"#"} and len(marker) <= len(level):
            break
        body.append(line)
    return body


def tables_in(lines: list[str]) -> list[list[dict[str, str]]]:
    tables, header, rows = [], None, []
    for line in lines + [""]:
        if not line.startswith("|"):
            if header:
                tables.append(rows)
            header, rows = None, []
            continue
        cells = [cell.strip() for cell in line.strip().strip("|").split("|")]
        if header is None:
            header = cells
        elif not set("".join(cells)) <= {"-", ":"}:
            rows.append(dict(zip(header, cells)))
    return tables


def value_and_ci(cell: str) -> tuple[float, float]:
    match = CI_VALUE.match(cell)
    if match is None:
        raise ValueError(f"not a number: {cell!r}")
    return float(match.group(1)), float(match.group(2) or 0)


def seconds(duration: str) -> float:
    match = DURATION.match(duration.strip())
    if match is None:
        raise ValueError(f"not a duration: {duration!r}")
    value = float(match.group(1))
    return value / 1000 if match.group(2) == "ms" else value


def parse_levels(text: str) -> list[Level]:
    rows = tables_in(section_lines(text, "## Scaling levels"))[0]
    return [level_from(row) for row in rows]


def level_from(row: dict[str, str]) -> Level:
    searches, searches_ci = value_and_ci(row["Searches/s"])
    p95, p95_ci = value_and_ci(row["p95 ms"])
    return Level(
        clients=int(row["Clients"]), repetitions=int(row["Repetitions"]),
        searches_per_s=searches, searches_per_s_ci=searches_ci,
        mean_ms=value_and_ci(row["Mean ms"])[0], p95_ms=p95, p95_ms_ci=p95_ci,
        max_ms=float(row["Max ms"]), error_pct=float(row["Error %"]),
        meets_guarantee=row[next(key for key in row if key.startswith("p95 ≤"))] == "yes",
    )


def parse_capacity(text: str) -> dict[str, float]:
    match = CAPACITY_LINE.search(text)
    if match is None:
        raise ValueError("no capacity line")
    keys = ("searches_per_s", "searches_per_s_ci", "clients", "p95_ms", "p95_ms_ci")
    return dict(zip(keys, map(float, match.groups())))


def parse_cost(text: str) -> dict[str, float]:
    match = COST_LINE.search(text)
    if match is None:
        raise ValueError("no cost line")
    keys = ("cores_per_1000", "mb_per_1000", "cluster_cores", "cluster_mb", "computers")
    return dict(zip(keys, map(float, match.groups())))


def level_clients(window: str) -> int | None:
    count = window.split(" ")[0]
    return int(count) if window.endswith(" clients") and count.isdigit() else None


def parse_per_computer(text: str, column: str) -> dict[int, dict[str, float]]:
    rows = tables_in(section_lines(text, "## Resources"))[1]
    by_clients: dict[int, dict[str, float]] = {}
    for row in rows:
        clients = level_clients(row["Window"])
        if clients is not None:
            by_clients.setdefault(clients, {})[row["Computer"]] = float(row[column])
    return by_clients


def parse_cluster_network(text: str) -> dict[int, float]:
    rows = tables_in(section_lines(text, "## Resources"))[0]
    return {level_clients(row["Window"]): float(row["Network MB/s"]) for row in rows
            if level_clients(row["Window"]) is not None}


def parse_shards(text: str) -> dict[int, dict[str, dict[str, float]]]:
    rows = tables_in(section_lines(text, "### Latency by Design B shard"))[0]
    by_clients: dict[int, dict[str, dict[str, float]]] = {}
    for row in rows:
        mean, mean_ci = value_and_ci(row["Mean ms"])
        p95, p95_ci = value_and_ci(row["p95 ms"])
        by_clients.setdefault(int(row["Clients"]), {})[row["Shard"]] = {
            "searches": float(row["Searches"]), "mean_ms": mean, "mean_ms_ci": mean_ci, "p95_ms": p95, "p95_ms_ci": p95_ci}
    return by_clients


def parse_batch(text: str) -> dict[str, str]:
    heading = next(line for line in text.splitlines() if line.startswith("## Batch"))
    pairs = [[cell.strip() for cell in line.strip().strip("|").split("|")]
             for line in section_lines(text, heading) if line.startswith("|")]
    return {key: value for key, value in pairs if key and not set(key) <= {"-", ":"}}


def load_run(results: Path, design: str, config: str, suffix: str, workers: int) -> Run:
    run_id = f"{SESSION}-{design.lower()}-{suffix}"
    text = (results / run_id / "summary.md").read_text(encoding="utf-8")
    return Run(design=design, config=config, workers=workers, run_id=run_id,
               levels=parse_levels(text), capacity=parse_capacity(text), cost=parse_cost(text),
               computers=parse_per_computer(text, "CPU cores"), network=parse_per_computer(text, "Network MB/s"),
               cluster_network=parse_cluster_network(text), shards=parse_shards(text), batch=parse_batch(text))


def load_cores(inventory: Path) -> dict[str, int]:
    cores: dict[str, int] = {}
    for table in tables_in(inventory.read_text(encoding="utf-8").splitlines()):
        for row in table:
            if "núcleos" in row and row.get("hostname", "").startswith("pc-"):
                cores.setdefault(row["hostname"], int(row["núcleos"]))
    return cores


def number(value: float, decimals: int = 1) -> str:
    return f"{value:,.{decimals}f}"


def with_ci(value: float, ci: float, decimals: int = 1) -> str:
    return f"{number(value, decimals)} ± {number(ci, decimals)}"


def table(header: list[str], rows: list[list[str]]) -> list[str]:
    lines = ["| " + " | ".join(header) + " |", "|" + "---|" * len(header)]
    return lines + ["| " + " | ".join(row) + " |" for row in rows]


def capacity_table(pairs: list[tuple[Run, Run]]) -> list[str]:
    header = ["Config", "Workers", "A run", "A searches/s", "A clients", "A p95 ms",
              "B run", "B searches/s", "B clients", "B p95 ms", "A / B"]
    rows = []
    for run_a, run_b in pairs:
        cap_a, cap_b = run_a.capacity, run_b.capacity
        rows.append([run_a.config, str(run_a.workers),
                     f"`{run_a.run_id}`", with_ci(cap_a["searches_per_s"], cap_a["searches_per_s_ci"]),
                     str(int(cap_a["clients"])), with_ci(cap_a["p95_ms"], cap_a["p95_ms_ci"]),
                     f"`{run_b.run_id}`", with_ci(cap_b["searches_per_s"], cap_b["searches_per_s_ci"]),
                     str(int(cap_b["clients"])), with_ci(cap_b["p95_ms"], cap_b["p95_ms_ci"]),
                     f"{cap_a['searches_per_s'] / cap_b['searches_per_s']:.0f}×"])
    return table(header, rows)


def levels_table(pairs: list[tuple[Run, Run]]) -> list[str]:
    header = ["Config", "Clients", "A searches/s", "A mean ms", "A p95 ms", "A max ms", "A errors %", "A meets",
              "B searches/s", "B mean ms", "B p95 ms", "B max ms", "B errors %", "B meets"]
    rows = []
    for run_a, run_b in pairs:
        for level_a, level_b in zip(run_a.levels, run_b.levels):
            rows.append([run_a.config, str(level_a.clients), *level_cells(level_a), *level_cells(level_b)])
    return table(header, rows)


def level_cells(level: Level) -> list[str]:
    return [with_ci(level.searches_per_s, level.searches_per_s_ci), number(level.mean_ms),
            with_ci(level.p95_ms, level.p95_ms_ci), number(level.max_ms), number(level.error_pct, 2),
            yes_no(level.meets_guarantee)]


def timeout_note(pairs: list[tuple[Run, Run]]) -> str:
    slowest = max(level.max_ms for pair in pairs for run in pair for level in run.levels)
    return (f"No search timed out at any level: k6 gives up on a request after {K6_TIMEOUT_S} s (its default; "
            f"`test/load/search_benchmark.js` sets no other), and the slowest search of any level took "
            f"{number(slowest)} ms. The errors are failed answers, not timeouts.")


def yes_no(flag: bool) -> str:
    return "yes" if flag else "no"


def bottleneck_table(runs: list[Run], cores: dict[str, int]) -> list[str]:
    header = ["Config", "Design", "Clients", "Busiest cluster computer", "Its CPU cores used",
              f"Load generator {LOAD_GENERATOR} CPU cores used"]
    rows = []
    for run in runs:
        clients = max(run.computers)
        usage = run.computers[clients]
        cluster = {name: used for name, used in usage.items() if name != LOAD_GENERATOR}
        busiest = max(cluster, key=cluster.get)
        rows.append([run.config, run.design, str(clients), busiest,
                     f"{number(cluster[busiest], 2)} of {cores[busiest]}",
                     f"{number(usage[LOAD_GENERATOR], 2)} of {cores[LOAD_GENERATOR]}"])
    return table(header, rows)


def cost_table(runs: list[Run]) -> list[str]:
    header = ["Config", "Design", "CPU cores per 1,000 searches/s", "Memory MB per 1,000 searches/s",
              "Network MB/s per 1,000 searches/s", "Cluster CPU cores", "Cluster memory MB", "Cluster network MB/s",
              "Computers"]
    rows = []
    for run in runs:
        network = run.cluster_network[int(run.capacity["clients"])]
        rows.append([run.config, run.design, number(run.cost["cores_per_1000"], 2), number(run.cost["mb_per_1000"], 0),
                     number(network * 1000 / run.capacity["searches_per_s"], 2), number(run.cost["cluster_cores"], 2),
                     number(run.cost["cluster_mb"], 0), number(network, 2), str(int(run.cost["computers"]))])
    return table(header, rows)


def network_table(runs: list[Run]) -> list[str]:
    computers = sorted({name for run in runs for name in run.network[int(run.capacity["clients"])]})
    header = ["Config", "Design", "Clients", *[f"{name} MB/s" if name != LOAD_GENERATOR else f"{name} (load generator) MB/s"
                                               for name in computers]]
    rows = []
    for run in runs:
        clients = int(run.capacity["clients"])
        usage = run.network[clients]
        rows.append([run.config, run.design, str(clients),
                     *[number(usage[name], 2) if name in usage else "—" for name in computers]])
    return table(header, rows)


def shard_table(pairs: list[tuple[Run, Run]]) -> list[str]:
    header = ["Config", "Words in", "A searches", "A mean ms", "A p95 ms", "B searches", "B mean ms", "B p95 ms"]
    rows = []
    for run_a, run_b in pairs:
        shards_a, shards_b = run_a.shards[SHARD_CLIENTS], run_b.shards[SHARD_CLIENTS]
        for shard in SHARDS:
            a, b = shards_a[shard], shards_b[shard]
            rows.append([run_a.config, SHARD_NAMES[shard], number(a["searches"], 0),
                         with_ci(a["mean_ms"], a["mean_ms_ci"]), with_ci(a["p95_ms"], a["p95_ms_ci"]),
                         number(b["searches"], 0), with_ci(b["mean_ms"], b["mean_ms_ci"]),
                         with_ci(b["p95_ms"], b["p95_ms_ci"])])
    return table(header, rows)


def freshness_table(runs: list[Run]) -> list[str]:
    header = ["Config", "Design", "Run", "Books", "Freshness median s", "p95 s", "max s",
              "Ingested books/s", "Indexed postings/s"]
    rows = []
    for run in runs:
        batch = run.batch
        rows.append([run.config, run.design, f"`{run.run_id}`", batch["books"],
                     number(seconds(batch["freshness_median"]), 3), number(seconds(batch["freshness_p95"]), 3),
                     number(seconds(batch["freshness_max"]), 3),
                     number(float(batch["ingest_books_per_second"]), 2),
                     number(float(batch["index_postings_per_second"]), 0)])
    return table(header, rows)


def report(pairs: list[tuple[Run, Run]], cores: dict[str, int]) -> str:
    runs = [run for pair in pairs for run in pair]
    by_design = sorted(runs, key=lambda run: (run.design, run.workers))
    parts = [
        "# Design A and Design B side by side: scaling",
        "",
        "Generated by `scripts/compare_designs.py` from the `summary.md` of each run; do not edit by hand.",
        "Paired runs of the S3 lab session (2026-12-10), same corpus, query mix, seed and client levels",
        "(`DECISIONS.md` #28). Workers are physical computers, one instance of each role on each.",
        "Each value is the mean of 3 repetitions ± the half-width of its 95 % confidence interval.",
        "",
        f"## Capacity with guarantee ({GUARANTEE})",
        "",
        "The highest searches/s among the client levels (1, 25, 100, 200) that meet the guarantee.",
        "",
        *capacity_table(pairs),
        "",
        "## Searches per second, latency and errors at each client level",
        "",
        "Searches/s counts every answered search, failed ones included; errors % says how many failed.",
        "Mean and p95 are the means over the repetitions; max is the slowest search of any repetition.",
        "",
        *levels_table(pairs),
        "",
        timeout_note(pairs),
        "",
        "## Where each design stops scaling",
        "",
        "Mean CPU cores used at the highest client level (200), over its 3 repetitions.",
        "",
        *bottleneck_table(by_design, cores),
        "",
        "## Cost of the capacity",
        "",
        "At the capacity level, the whole cluster without the load generator. Memory is each",
        "computer's used memory, including the operating system and the data layer.",
        "",
        *cost_table(by_design),
        "",
        "Network is what each computer received plus what it sent. At the capacity level:",
        "",
        *network_table(by_design),
        "",
        "## Remote access in Design B: searches by shard",
        "",
        f"At {SHARD_CLIENTS} clients, where Design B has its capacity. Searches are grouped by where their words sit",
        f"against Design B's split term `{SPLIT_TERM}`: all in the lower shard (`boogle`), all in the upper",
        "shard (`boogle-rs1`), on both sides, which needs both shards, or none (a lone stop word, answered",
        "without reading the index). Design A has no shards: its columns are the control.",
        "",
        *shard_table(pairs),
        "",
        "## Freshness of the update batch",
        "",
        "From each book's acknowledged indexing to its first correct answer on every eligible",
        "search instance, while 25 clients search.",
        "",
        *freshness_table(by_design),
        "",
        "## Notes",
        "",
        *(("- " if line.startswith("`") else "  ") + line for line in NOTES),
        "",
    ]
    return "\n".join(parts)


def csv_rows(pairs: list[tuple[Run, Run]]) -> list[dict[str, object]]:
    rows = []
    for run in (run for pair in pairs for run in pair):
        for level in run.levels:
            rows.append({"design": run.design, "config": run.config, "workers": run.workers,
                         "run_id": run.run_id, **level.__dict__})
    return rows


def write_csv(path: Path, rows: list[dict[str, object]]) -> None:
    with path.open("w", newline="", encoding="utf-8") as handle:
        writer = csv.DictWriter(handle, fieldnames=list(rows[0]), lineterminator="\n")
        writer.writeheader()
        writer.writerows(rows)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--results", type=Path, default=Path("results"))
    parser.add_argument("--inventory", type=Path, default=Path("docs/cluster/inventory.md"))
    parser.add_argument("--out", type=Path, default=Path("docs/analysis"))
    args = parser.parse_args()
    pairs = [tuple(load_run(args.results, design, config, suffix, workers) for design in DESIGNS)
             for config, suffix, workers in CONFIGS]
    args.out.mkdir(parents=True, exist_ok=True)
    (args.out / "scaling.md").write_text(report(pairs, load_cores(args.inventory)), encoding="utf-8", newline="\n")
    write_csv(args.out / "scaling.csv", csv_rows(pairs))
    print(f"wrote {args.out / 'scaling.md'} and {args.out / 'scaling.csv'}")


if __name__ == "__main__":
    main()
