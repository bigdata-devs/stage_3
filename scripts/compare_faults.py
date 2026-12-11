#!/usr/bin/env python3
"""Side-by-side fault tables of Design A and Design B (DECISIONS.md #28, #29).

Reads the summary.md that `go run ./cmd/runreport` wrote for each fault run and
the query checks in its pc-1426/control-*.txt, and writes:

    docs/analysis/faults.md    availability, integrity and the per-design
                               summary that §5.3 of the statement asks for
    docs/analysis/faults.csv   one row per run and window of its availability

The declared failure limits are the ones of DECISIONS.md #26 (Design A) and #3
(Design B); a run beyond its design's limit is labelled a limit test.

Usage, from the repository root:

    python scripts/compare_faults.py
    python scripts/compare_faults.py --results results --out docs/analysis

Requires Python 3.10 or later and nothing outside its standard library.
"""

from __future__ import annotations

import argparse
import csv
import importlib.util
import re
import sys
from dataclasses import dataclass, field
from pathlib import Path


def load_comparison():
    path = Path(__file__).with_name("compare_designs.py")
    spec = importlib.util.spec_from_file_location("compare_designs", path)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    return module


compare = load_comparison()

SCENARIOS = (
    ("F1", "lab-2026-12-10-a-f1", "lab-2026-12-10-b-f1"),
    ("F2", "lab-2026-12-10-a-f2", "lab-2026-12-11-b-f2"),
    ("F3", "lab-2026-12-10-a-f3", "lab-2026-12-11-b-f3"),
    ("F4", None, "lab-2026-12-11-b-f4"),
)
WINDOWS = ("before the fault", "down", "recovering", "after")
FAULT_WINDOWS = ("down", "recovering")
INFRA = "pc-1427"
PAIRS = {"A": (("pc-1424", "pc-1423"),), "B": (("pc-1424", "pc-1423"), ("pc-1415", "pc-1416"))}
MOST_DOWN = {"A": 3, "B": 2}
LIMITS = {
    "A": "up to 3 of the 5 computers, never pc-1427 and at most one of pc-1424 and pc-1423 (#26)",
    "B": "up to 2 of the 5 computers, at most one of each pair pc-1424/pc-1423 and pc-1415/pc-1416 (#3)",
}
QUERY_CHECK = re.compile(r'msg="\[CONTROL\] query check finished" checked=(\d+) mismatched=(\d+)')
CHECK_TIME = re.compile(r"^time=\S+T(\d\d:\d\d:\d\d)")
NO_SERVICE = re.compile(r"^- Seconds with no answered search.*: (none|(\d+) s in)")
RETRIED = re.compile(r"^Searches the gateway retried on another instance in the windows above: (\d+)\.")


@dataclass
class FaultRun:
    scenario: str
    design: str
    run_id: str
    machines: list[str] = field(default_factory=list)
    down_for_s: float = 0.0
    windows: dict[str, dict[str, str]] = field(default_factory=dict)
    no_service_s: int = 0
    gateway_retried: int = 0
    readiness: dict[str, str] = field(default_factory=dict)
    integrity: dict[str, dict[str, str]] = field(default_factory=dict)
    batch: dict[str, str] = field(default_factory=dict)
    checks: list[tuple[str, int, int]] = field(default_factory=list)


def within_limit(design: str, machines: list[str]) -> bool:
    both_of_a_pair = any(all(member in machines for member in pair) for pair in PAIRS[design])
    return INFRA not in machines and len(machines) <= MOST_DOWN[design] and not both_of_a_pair


def parse_fault(text: str) -> tuple[list[str], float]:
    rows = compare.tables_in(compare.section_lines(text, "## Fault"))[0]
    return sorted(row["Machine"] for row in rows), max(float(row["Down for (s)"]) for row in rows)


def parse_windows(text: str) -> dict[str, dict[str, str]]:
    rows = compare.tables_in(compare.section_lines(text, "## Availability"))[0]
    return {row["Window"]: row for row in rows if row["Window"] in WINDOWS}


def parse_line(text: str, pattern: re.Pattern, group: int) -> int:
    for line in text.splitlines():
        match = pattern.match(line)
        if match:
            return int(match.group(group) or 0)
    raise ValueError(f"no line matches {pattern.pattern}")


def parse_keyed(text: str, heading: str) -> dict[str, dict[str, str]]:
    rows = compare.tables_in(compare.section_lines(text, heading))[0]
    first = next(iter(rows[0]))
    return {row[first]: row for row in rows}


def parse_batch(text: str) -> dict[str, str]:
    batch = compare.parse_batch(text)
    return batch if "books" in batch else {}


def parse_checks(driver: Path) -> list[tuple[str, int, int]]:
    checks = []
    for path in sorted(driver.glob("control-2*.txt")):
        for line in path.read_text(encoding="utf-8").splitlines():
            match = QUERY_CHECK.search(line)
            if match:
                checks.append((CHECK_TIME.match(line).group(1), int(match.group(1)), int(match.group(2))))
    return checks


def load_fault_run(results: Path, scenario: str, run_id: str) -> FaultRun:
    text = (results / run_id / "summary.md").read_text(encoding="utf-8")
    machines, down_for = parse_fault(text)
    return FaultRun(scenario=scenario, design=run_id.split("-")[-2].upper(), run_id=run_id, machines=machines,
                    down_for_s=down_for, windows=parse_windows(text), no_service_s=parse_line(text, NO_SERVICE, 2),
                    gateway_retried=parse_line(text, RETRIED, 1),
                    readiness=parse_keyed(text, "## Readiness and routing"),
                    integrity=parse_keyed(text, "## Integrity"), batch=parse_batch(text),
                    checks=parse_checks(results / run_id / "pc-1426"))


def fault_total(run: FaultRun, column: str) -> int:
    return sum(int(run.windows[window][column]) for window in FAULT_WINDOWS)


def all_windows_total(run: FaultRun, column: str) -> int:
    return sum(int(run.windows[window][column]) for window in WINDOWS)


def after(run: FaultRun, key: str) -> int:
    return int(run.integrity[key]["reconcile-after"])


def during(run: FaultRun, key: str) -> int:
    return int(run.integrity[key]["reconcile-during"])


def interrupted(run: FaultRun) -> bool:
    return any(all_windows_total(run, column) for column in ("Failed", "Timed out")) or run.no_service_s > 0


def lost_data(run: FaultRun) -> bool:
    return any(after(run, key) for key in ("lost", "corrupt", "duplicated"))


def not_intact_after(run: FaultRun) -> int:
    return after(run, "books") - after(run, "intact")


def limit_label(run: FaultRun) -> str:
    return "within" if within_limit(run.design, run.machines) else "**limit test**"


def readiness_cell(run: FaultRun, row: str) -> str:
    value = run.readiness[row]["Ready instances (probe)"]
    return value if value in ("—", "") else compare.number(float(value), 1)


def overview_table(runs: list[FaultRun]) -> list[str]:
    header = ["Scenario", "Design", "Run", "Computers down", "Declared limit", "Down for (s)"]
    rows = [[run.scenario, run.design, f"`{run.run_id}`", ", ".join(run.machines), limit_label(run),
             compare.number(run.down_for_s, 1)] for run in runs]
    return compare.table(header, rows)


def availability_table(runs: list[FaultRun]) -> list[str]:
    header = ["Scenario", "Design", "Searches while down and recovering", "Failed", "Error %",
              "Seconds with no service", "p95 ms before → down", "Retried by the gateway (whole run)", "Stale answers (whole run)",
              "Probe: all failed instances out (s after the kill)", "Probe: all back (s after healthy)"]
    rows = []
    for run in runs:
        searches, failed = fault_total(run, "Searches"), fault_total(run, "Failed") + fault_total(run, "Timed out")
        rows.append([run.scenario, run.design, f"{searches:,}", f"{failed:,}",
                     error_share(failed, searches), str(run.no_service_s),
                     f"{run.windows['before the fault']['p95 ms']} → {run.windows['down']['p95 ms']}",
                     str(run.gateway_retried), f"{all_windows_total(run, 'Stale answers'):,}",
                     readiness_cell(run, "All failed ones left (s after the kill)"),
                     readiness_cell(run, "All back (s after healthy)")])
    return compare.table(header, rows)


def error_share(failed: int, searches: int) -> str:
    share = 100 * failed / searches
    return "< 0.01" if 0 < share < 0.01 else compare.number(share, 2)


def integrity_table(runs: list[FaultRun]) -> list[str]:
    header = ["Scenario", "Design", "Books", "During: intact / in progress / stale",
              "After: intact / lost / corrupt / duplicated / failed", "retried_tasks (whole database)",
              "Fault batch: indexed / failed of books", "Query checks after the run"]
    rows = []
    for run in runs:
        rows.append([run.scenario, run.design, str(after(run, "books")),
                     " / ".join(str(during(run, key)) for key in ("intact", "in_progress", "stale")),
                     " / ".join(str(after(run, key)) for key in ("intact", "lost", "corrupt", "duplicated", "failed")),
                     str(after(run, "retried_tasks")), batch_cell(run.batch), checks_cell(run.checks)])
    return compare.table(header, rows)


def batch_cell(batch: dict[str, str]) -> str:
    if batch.get("books", "0") == "0":
        return "none submitted"
    return f"{batch['indexed']} / {batch['failed']} of {batch['books']}"


def checks_cell(checks: list[tuple[str, int, int]]) -> str:
    if not checks:
        return "—"
    return "; then ".join(f"{checked - mismatched} of {checked} match ({time} UTC)" for time, checked, mismatched in checks)


def section_5_3_table(runs: list[FaultRun]) -> list[str]:
    header = ["Design", "Declared limit", "Computers down together in the tests", "Runs with no observed interruption",
              "Runs with no observed data loss", "Runs with books not intact after the window"]
    rows = []
    for design in compare.DESIGNS:
        own = [run for run in runs if run.design == design]
        rows.append([design, LIMITS[design], ", ".join(f"{len(run.machines)} ({run.scenario})" for run in own),
                     run_list(run for run in own if not interrupted(run)),
                     run_list(run for run in own if not lost_data(run)),
                     run_list(run for run in own if not_intact_after(run)) or "none"])
    return compare.table(header, rows)


def run_list(runs) -> str:
    return ", ".join(f"`{run.run_id}`" for run in runs)


NOTES = (
    "Design B's F2, F3 and F4 ran on 2026-12-11, on Design B loaded again from empty with the same",
    "batches as on 2026-12-10 (`lab-2026-12-11-b-load`); Design A's three ran on 2026-12-10.",
    "`lab-2026-12-11-b-f3`: its 6 failed index tasks ran out of attempts while `boogle-rs1` had no",
    "primary; `control -retry-failed` indexed them at 10:19:17, between the two query checks (its README).",
    "`lab-2026-12-11-b-f4` submitted no batch: `fault-3` was already indexed by `b-f3`, as `RUNBOOK.md` expected.",
    "`retried_tasks` counts every task with more than one attempt in the whole database, so it carries the",
    "retries of earlier blocks; each run's README says which ones are its own.",
)


def report(runs: list[FaultRun]) -> str:
    parts = [
        "# Design A and Design B side by side: faults",
        "",
        "Generated by `scripts/compare_faults.py` from the `summary.md` and query checks of each run; do not",
        "edit by hand. Every fault is a process stop of every container of the failed computers at second 60,",
        "restored at second 180, while 25 clients search and a batch of 20 books is indexed (`DECISIONS.md` #28).",
        "",
        "## The faults",
        "",
        *overview_table(runs),
        "",
        "## Availability (§5.2)",
        "",
        "While down and recovering: from the kill until every failed computer passed its health checks again.",
        "A failed search is one k6 counted as failed or timed out; a second with no service is one with clients",
        "and no answered search. The probe columns come from the readiness probe of every search instance;",
        "it runs only while a batch is indexed, so F4, with no batch, has none. The gateway's own pool is in",
        "each run's `timeline.csv` (`routing_backends`) and in the faults figure.",
        "",
        *availability_table(runs),
        "",
        "## Integrity (§5.3)",
        "",
        "The reconciliations while the computers are down (second 150) and after the window (about second 480).",
        "",
        *integrity_table(runs),
        "",
        "## What each design withstood (§5.3)",
        "",
        "No observed interruption: no failed or timed-out search and no second with no service, before, during",
        "and after the fault. No observed data loss: no book lost, corrupt or duplicated after the window.",
        "",
        *section_5_3_table(runs),
        "",
        "## Notes",
        "",
        *(("- " if line.startswith(("`", "Design")) else "  ") + line for line in NOTES),
        "",
    ]
    return "\n".join(parts)


def csv_rows(runs: list[FaultRun]) -> list[dict[str, object]]:
    rows = []
    for run in runs:
        for window in WINDOWS:
            values = run.windows[window]
            rows.append({"scenario": run.scenario, "design": run.design, "run_id": run.run_id,
                         "computers_down": " ".join(run.machines), "within_limit": within_limit(run.design, run.machines),
                         "window": window, "length_s": values["Length (s)"], "searches": values["Searches"],
                         "failed": values["Failed"], "timed_out": values["Timed out"], "p50_ms": values["p50 ms"],
                         "p95_ms": values["p95 ms"], "max_ms": values["max ms"],
                         "gateway_retried": values["Retried by the gateway"], "stale_answers": values["Stale answers"]})
    return rows


def write_csv(path: Path, rows: list[dict[str, object]]) -> None:
    with path.open("w", newline="", encoding="utf-8") as handle:
        writer = csv.DictWriter(handle, fieldnames=list(rows[0]), lineterminator="\n")
        writer.writeheader()
        writer.writerows(rows)


def load_runs(results: Path) -> list[FaultRun]:
    return [load_fault_run(results, scenario, run_id)
            for scenario, *run_ids in SCENARIOS for run_id in run_ids if run_id]


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--results", type=Path, default=Path("results"))
    parser.add_argument("--out", type=Path, default=Path("docs/analysis"))
    args = parser.parse_args()
    runs = load_runs(args.results)
    args.out.mkdir(parents=True, exist_ok=True)
    (args.out / "faults.md").write_text(report(runs), encoding="utf-8", newline="\n")
    write_csv(args.out / "faults.csv", csv_rows(runs))
    print(f"wrote {args.out / 'faults.md'} and {args.out / 'faults.csv'}")


if __name__ == "__main__":
    main()
