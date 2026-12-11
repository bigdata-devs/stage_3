#!/usr/bin/env python3
"""Figures of the scaling comparison of Design A and Design B (DECISIONS.md #29).

Draws, from the same summaries and with the same reading as
scripts/compare_designs.py (whose tables, docs/analysis/scaling.md, are the
table view of these figures):

    scaling_capacity    searches/s with guarantee against the number of workers
    scaling_latency     p95 against the number of clients, in C4
    scaling_cpu         CPU used at 200 clients by the busiest worker computer,
                        pc-1427 and the load generator pc-1426
    scaling_freshness   median freshness of the update batch in each configuration

Each figure is written to docs/figures/ twice: <name>.pdf (vector, fonts
embedded, for the report) and <name>.png (200 dpi, for the README).

Usage, from the repository root:

    python scripts/scaling_figures.py
    python scripts/scaling_figures.py --results results --out docs/figures

Requires Python 3.10 or later and matplotlib 3.7 or later.
"""

from __future__ import annotations

import argparse
import importlib.util
import sys
from pathlib import Path

import matplotlib.pyplot as plt
from matplotlib.lines import Line2D
from matplotlib.ticker import FuncFormatter, LogLocator, NullFormatter, NullLocator


def load_comparison():
    path = Path(__file__).with_name("compare_designs.py")
    spec = importlib.util.spec_from_file_location("compare_designs", path)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    return module


compare = load_comparison()

DESIGN_COLORS = {"A": "#257de0", "B": "#f47230"}
DESIGN_NAMES = {"A": "Design A (full copies)", "B": "Design B (sharded index)"}
COMPUTER_COLORS = ("#00b894", "#6a4ce2", "#ee7fac")
TEXT = "#191919"
TEXT_SECONDARY = "#666666"
GRID = "#e6e6e6"
WIDTH_IN = 6.3
CPU_CLIENTS = 200
INFRA = "pc-1427"


def style() -> None:
    plt.rcParams.update({
        "font.size": 8, "axes.titlesize": 9, "axes.labelsize": 8, "xtick.labelsize": 7.5,
        "ytick.labelsize": 7.5, "legend.fontsize": 7.5, "text.color": TEXT, "axes.labelcolor": TEXT,
        "axes.edgecolor": TEXT_SECONDARY, "xtick.color": TEXT_SECONDARY, "ytick.color": TEXT_SECONDARY,
        "axes.spines.top": False, "axes.spines.right": False, "axes.grid": True, "axes.grid.axis": "y",
        "grid.color": GRID, "grid.linewidth": 0.6, "axes.axisbelow": True, "legend.frameon": False,
        "pdf.fonttype": 42, "figure.dpi": 100, "savefig.bbox": "tight",
    })


def thousands(value: float, _position: int) -> str:
    return f"{value:,.0f}" if value >= 1 else f"{value:g}"


def log_axis(axis, formatter=thousands) -> None:
    axis.set_yscale("log")
    axis.yaxis.set_major_locator(LogLocator(base=10))
    axis.yaxis.set_major_formatter(FuncFormatter(formatter))
    axis.yaxis.set_minor_formatter(NullFormatter())


def end_label(axis, x: float, y: float, design: str) -> None:
    axis.annotate(DESIGN_NAMES[design], (x, y), xytext=(6, 0), textcoords="offset points",
                  va="center", ha="left", color=TEXT, fontsize=7.5)


def capacity_figure(pairs) -> plt.Figure:
    figure, axis = plt.subplots(figsize=(WIDTH_IN, 2.8))
    for index, design in enumerate(compare.DESIGNS):
        runs = [pair[index] for pair in pairs]
        workers = [run.workers for run in runs]
        values = [run.capacity["searches_per_s"] for run in runs]
        errors = [run.capacity["searches_per_s_ci"] for run in runs]
        axis.errorbar(workers, values, yerr=errors, color=DESIGN_COLORS[design], linewidth=1.5,
                      marker="o", markersize=6, markeredgecolor="white", markeredgewidth=1.2, capsize=3)
        end_label(axis, workers[-1], values[-1], design)
        for worker, value, run in zip(workers, values, runs):
            axis.annotate(f"{value:,.0f}\n{int(run.capacity['clients'])} clients", (worker, value),
                          xytext=(0, 8), textcoords="offset points", ha="center", va="bottom",
                          fontsize=6.5, color=TEXT_SECONDARY)
    log_axis(axis)
    axis.set_ylim(80, 200_000)
    axis.set_xlim(0.7, 5.2)
    axis.set_xticks([1, 2, 3, 4], ["Base\n1 worker", "C2\n2 workers", "C3\n3 workers", "C4\n4 workers"])
    axis.set_ylabel("Searches/s (log scale)")
    axis.set_title(f"Highest searches/s that meet the guarantee ({compare.GUARANTEE})", loc="left")
    return figure


def latency_figure(pairs) -> plt.Figure:
    figure, axis = plt.subplots(figsize=(WIDTH_IN, 2.8))
    largest = pairs[-1]
    for run in largest:
        clients = [level.clients for level in run.levels]
        p95 = [level.p95_ms for level in run.levels]
        errors = [level.p95_ms_ci for level in run.levels]
        axis.errorbar(clients, p95, yerr=errors, color=DESIGN_COLORS[run.design], linewidth=1.5, marker="o",
                      markersize=6, markeredgecolor="white", markeredgewidth=1.2, capsize=3)
        end_label(axis, clients[-1], p95[-1], run.design)
    axis.axhline(500, color=TEXT_SECONDARY, linewidth=1, linestyle=(0, (4, 3)))
    axis.annotate("guarantee: p95 ≤ 500 ms", (1, 500), xytext=(0, 4), textcoords="offset points",
                  fontsize=7, color=TEXT_SECONDARY, va="bottom")
    axis.set_xscale("log")
    axis.set_xticks([1, 25, 100, 200], ["1", "25", "100", "200"])
    axis.xaxis.set_minor_locator(NullLocator())
    axis.set_xlim(0.7, 900)
    log_axis(axis)
    axis.set_ylim(0.3, 5_000)
    axis.set_xlabel("Concurrent clients (log scale)")
    axis.set_ylabel("p95 latency, ms (log scale)")
    axis.set_title(f"p95 latency with 4 workers (C4: {largest[0].run_id}, {largest[1].run_id})", loc="left")
    return figure


def cpu_shares(run, cores: dict[str, int]) -> tuple[float, float, float]:
    usage = run.computers[CPU_CLIENTS]
    workers = {name: used for name, used in usage.items() if name not in (INFRA, compare.LOAD_GENERATOR)}
    busiest = max(workers, key=workers.get)
    return tuple(100 * usage[name] / cores[name] for name in (busiest, INFRA, compare.LOAD_GENERATOR))


def cpu_figure(pairs, cores: dict[str, int]) -> plt.Figure:
    figure, axes = plt.subplots(1, 2, figsize=(WIDTH_IN, 2.9), sharey=True)
    labels = ("busiest worker computer", f"{INFRA} (data and infrastructure)",
              f"{compare.LOAD_GENERATOR} (load generator)")
    width = 0.26
    for index, axis in enumerate(axes):
        runs = [pair[index] for pair in pairs]
        shares = [cpu_shares(run, cores) for run in runs]
        for bar, color in enumerate(COMPUTER_COLORS):
            positions = [position + (bar - 1) * width for position in range(len(runs))]
            axis.bar(positions, [share[bar] for share in shares], width=width - 0.03, color=color,
                     label=labels[bar])
        axis.axhline(100, color=TEXT_SECONDARY, linewidth=1, linestyle=(0, (4, 3)))
        axis.set_xticks(range(len(runs)), [tick_label(run) for run in runs])
        axis.set_title(DESIGN_NAMES[runs[0].design], loc="left")
        axis.set_ylim(0, 112)
    axes[0].set_ylabel("CPU used, % of the computer's cores")
    handles, names = axes[0].get_legend_handles_labels()
    figure.legend(handles, names, loc="upper center", ncol=3, bbox_to_anchor=(0.5, 1.07))
    notes = [f"Mean CPU at {CPU_CLIENTS} clients; dashed line: every core busy."]
    notes += [f"* {run.run_id}: {failed_share(run):.0f} % of the searches failed at {CPU_CLIENTS} clients."
              for pair in pairs for run in pair if failed_share(run) > 50]
    figure.suptitle("\n".join(notes), y=-0.01, fontsize=7.5, color=TEXT_SECONDARY)
    return figure


def failed_share(run) -> float:
    return next(level.error_pct for level in run.levels if level.clients == CPU_CLIENTS)


def tick_label(run) -> str:
    return f"{run.config}*" if failed_share(run) > 50 else run.config


def freshness_figure(pairs) -> plt.Figure:
    figure, axis = plt.subplots(figsize=(WIDTH_IN, 2.6))
    for index, design in enumerate(compare.DESIGNS):
        runs = [pair[index] for pair in pairs]
        medians = [compare.seconds(run.batch["freshness_median"]) for run in runs]
        axis.plot(range(len(runs)), medians, linestyle="none", marker="o", markersize=7,
                  color=DESIGN_COLORS[design], markeredgecolor="white", markeredgewidth=1.2)
        for position, median in enumerate(medians):
            axis.annotate(readable(median), (position, median), xytext=(9, 0), textcoords="offset points",
                          va="center", fontsize=7, color=TEXT)
    handles = [Line2D([], [], linestyle="none", marker="o", markersize=7, color=DESIGN_COLORS[design],
                      markeredgecolor="white", label=DESIGN_NAMES[design]) for design in compare.DESIGNS]
    axis.legend(handles=handles, loc="center right")
    log_axis(axis, seconds_label)
    axis.set_ylim(0.0005, 200)
    axis.set_xlim(-0.4, len(pairs) - 0.4)
    axis.set_xticks(range(len(pairs)), [pair[0].config for pair in pairs])
    axis.set_ylabel("Median freshness (log scale)")
    axis.set_title("From a book's acknowledged indexing to correct answers everywhere (35 books)", loc="left")
    return figure


def readable(value: float) -> str:
    return f"{value * 1000:.0f} ms" if value < 1 else f"{value:.1f} s"


def seconds_label(value: float, _position: int) -> str:
    return f"{value * 1000:g} ms" if value < 1 else f"{value:g} s"


def save(figure: plt.Figure, out: Path, name: str) -> None:
    figure.savefig(out / f"{name}.pdf", metadata={"CreationDate": None, "Producer": None})
    figure.savefig(out / f"{name}.png", dpi=200, metadata={"Software": None})
    plt.close(figure)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--results", type=Path, default=Path("results"))
    parser.add_argument("--inventory", type=Path, default=Path("docs/cluster/inventory.md"))
    parser.add_argument("--out", type=Path, default=Path("docs/figures"))
    args = parser.parse_args()
    pairs = [tuple(compare.load_run(args.results, design, config, suffix, workers) for design in compare.DESIGNS)
             for config, suffix, workers in compare.CONFIGS]
    cores = compare.load_cores(args.inventory)
    plt.switch_backend("Agg")
    style()
    args.out.mkdir(parents=True, exist_ok=True)
    save(capacity_figure(pairs), args.out, "scaling_capacity")
    save(latency_figure(pairs), args.out, "scaling_latency")
    save(cpu_figure(pairs, cores), args.out, "scaling_cpu")
    save(freshness_figure(pairs), args.out, "scaling_freshness")
    print(f"wrote four figures to {args.out}")


if __name__ == "__main__":
    main()
