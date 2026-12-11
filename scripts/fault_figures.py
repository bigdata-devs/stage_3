#!/usr/bin/env python3
"""Timeline figure of the fault runs of Design A and Design B (DECISIONS.md #29).

Draws docs/figures/faults_timeline.pdf and .png from the timeline.csv that
`go run ./cmd/runreport` wrote for each fault run listed in
scripts/compare_faults.py, whose tables (docs/analysis/faults.md) are its table
view. One row per scenario, one column per design; each panel shows the
searches answered each second as a share of the median of the minute before the
fault, the seconds with failed searches, and the window with the computers down.

Usage, from the repository root:

    python scripts/fault_figures.py
    python scripts/fault_figures.py --results results --out docs/figures

Requires Python 3.10 or later and matplotlib 3.7 or later.
"""

from __future__ import annotations

import argparse
import csv
import importlib.util
import statistics
import sys
from pathlib import Path

import matplotlib.pyplot as plt


def load_script(name: str):
    path = Path(__file__).with_name(f"{name}.py")
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    return module


faults = load_script("compare_faults")
figures = load_script("scaling_figures")

KILL_S, RESTORE_S = 60, 180
SHOWN_S = (-10, 300)
DOWN_SHADE = "#efefef"
FAILED_MARK = "#191919"


def read_timeline(results: Path, run_id: str) -> list[dict[str, str]]:
    with (results / run_id / "timeline.csv").open(encoding="utf-8") as handle:
        return list(csv.DictReader(handle))


def answered_share(rows: list[dict[str, str]]) -> tuple[list[int], list[float]]:
    before = statistics.median(int(row["succeeded"]) for row in rows if 0 <= int(row["second"]) < KILL_S)
    shown = [row for row in rows if SHOWN_S[0] <= int(row["second"]) <= SHOWN_S[1]]
    return [int(row["second"]) for row in shown], [100 * int(row["succeeded"]) / before for row in shown]


def failed_seconds(rows: list[dict[str, str]]) -> list[tuple[int, int]]:
    return [(int(row["second"]), int(row["failed"]) + int(row["timed_out"])) for row in rows
            if int(row["failed"]) + int(row["timed_out"]) > 0 and SHOWN_S[0] <= int(row["second"]) <= SHOWN_S[1]]


def draw_panel(axis, results: Path, run) -> None:
    rows = read_timeline(results, run.run_id)
    seconds, shares = answered_share(rows)
    axis.axvspan(KILL_S, RESTORE_S, color=DOWN_SHADE, linewidth=0)
    axis.plot(seconds, shares, color=figures.DESIGN_COLORS[run.design], linewidth=1.2)
    failures = failed_seconds(rows)
    if failures:
        axis.plot([second for second, _ in failures], [-8] * len(failures), linestyle="none", marker="|",
                  markersize=7, color=FAILED_MARK, markeredgewidth=1.2)
        worst = max(failures, key=lambda failure: failure[1])
        axis.annotate(f"{sum(count for _, count in failures):,} failed", (worst[0], -8), xytext=(5, 6),
                      textcoords="offset points", fontsize=6.5, color=figures.TEXT)
    limit = "limit test" if not faults.within_limit(run.design, run.machines) else "within the limit"
    axis.set_title(f"{run.scenario}, {len(run.machines)} down ({limit}): {run.run_id}", loc="left", fontsize=7.5)
    axis.set_ylim(-16, 130)
    axis.set_yticks([0, 50, 100])
    axis.set_xlim(*SHOWN_S)
    axis.set_xticks([0, KILL_S, 120, RESTORE_S, 240, 300])


def empty_panel(axis, scenario: str) -> None:
    axis.axis("off")
    axis.text(0.5, 0.5, f"No {scenario} in Design A:\nit is a limit test of Design B only", ha="center",
              va="center", fontsize=7, color=figures.TEXT_SECONDARY, transform=axis.transAxes)


def timeline_figure(results: Path, runs) -> plt.Figure:
    by_cell = {(run.scenario, run.design): run for run in runs}
    scenarios = [scenario for scenario, *_ in faults.SCENARIOS]
    figure, axes = plt.subplots(len(scenarios), 2, figsize=(figures.WIDTH_IN, 1.55 * len(scenarios)), sharex=True)
    for row, scenario in enumerate(scenarios):
        for column, design in enumerate(faults.compare.DESIGNS):
            run = by_cell.get((scenario, design))
            if run:
                draw_panel(axes[row][column], results, run)
            else:
                empty_panel(axes[row][column], scenario)
    for column, design in enumerate(faults.compare.DESIGNS):
        axes[0][column].annotate(figures.DESIGN_NAMES[design], (0, 1.32), xycoords="axes fraction", fontsize=9,
                                 color=figures.TEXT)
    for column in range(len(faults.compare.DESIGNS)):
        lowest = max(row for row, scenario in enumerate(scenarios)
                     if (scenario, faults.compare.DESIGNS[column]) in by_cell)
        axes[lowest][column].tick_params(labelbottom=True)
        axes[lowest][column].set_xlabel("Seconds from second 0 (kill at 60, restore at 180)")
    figure.supylabel("Answered searches/s, % of the minute before the fault", fontsize=8)
    figure.suptitle("Grey band: computers down. Marks under the line: seconds with failed searches. "
                    "First 300 s of each 480 s window.", y=-0.01, fontsize=7.5, color=figures.TEXT_SECONDARY)
    figure.tight_layout(h_pad=1.4)
    return figure


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--results", type=Path, default=Path("results"))
    parser.add_argument("--out", type=Path, default=Path("docs/figures"))
    args = parser.parse_args()
    runs = faults.load_runs(args.results)
    plt.switch_backend("Agg")
    figures.style()
    args.out.mkdir(parents=True, exist_ok=True)
    figures.save(timeline_figure(args.results, runs), args.out, "faults_timeline")
    print(f"wrote {args.out / 'faults_timeline.pdf'} and .png")


if __name__ == "__main__":
    main()
