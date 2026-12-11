#!/usr/bin/env python3
"""Corpus scale figures of Design A and Design B (DECISIONS.md #29).

Draws two figures into docs/figures (PDF and PNG) from the same measurements
as scripts/corpus_scale.py, whose tables (docs/analysis/corpus_scale.md) are
their table view:

    corpus_bands          search time by document-frequency band with four
                          workers (C4): median and p95 of each design;
    corpus_extrapolation  Design A's index in each search instance's memory,
                          and the MongoDB database on each computer, as the
                          corpus grows to 70,000 books, against the lab
                          computers' memory and free disk.

Usage, from the repository root:

    python scripts/corpus_figures.py

Requires Python 3.10 or later and matplotlib 3.7 or later.
"""

from __future__ import annotations

import argparse
import importlib.util
import json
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


corpus = load_script("corpus_scale")
figures = load_script("scaling_figures")

SHOWN_CONFIG = "C4"
BAND_NAMES = {"stop_word": "stop word", "no_match": "no match", "rare": "rare", "mid": "mid", "common": "common"}
OFFSET = {"A": -0.12, "B": 0.12}
LIMIT_LINE = (0, (4, 3))
MEASURED_MARK = "o"
WHOLE_COPY = "#555555"


def band_label(band: str, matched: dict[str, tuple[int, float]]) -> str:
    return f"{BAND_NAMES[band]}\n{matched[band][1]:,.0f} books"


def bands_figure(times, matched, workload: dict) -> plt.Figure:
    figure, axis = plt.subplots(figsize=(figures.WIDTH_IN, 2.9))
    bands = [band for band, _rule in corpus.BANDS]
    for design in corpus.compare.DESIGNS:
        shown = {time.band: time for time in times if time.design == design and time.config == SHOWN_CONFIG}
        positions = [index + OFFSET[design] for index in range(len(bands))]
        medians = [shown[band].p50_ms for band in bands]
        p95 = [shown[band].p95_ms for band in bands]
        axis.vlines(positions, medians, p95, color=figures.DESIGN_COLORS[design], linewidth=1.5)
        axis.plot(positions, p95, linestyle="none", marker="_", markersize=8, color=figures.DESIGN_COLORS[design],
                  markeredgewidth=1.5)
        axis.plot(positions, medians, linestyle="none", marker="o", markersize=6, markeredgecolor="white",
                  markeredgewidth=1.2, color=figures.DESIGN_COLORS[design], label=figures.DESIGN_NAMES[design])
        for position, median in zip(positions, medians):
            axis.annotate(f"{median:.1f}", (position, median), xytext=(-5, 0), textcoords="offset points",
                          ha="right", va="center", fontsize=6.5, color=figures.TEXT_SECONDARY)
    figures.log_axis(axis)
    axis.set_ylim(0.2, 2_000)
    axis.set_xlim(-0.6, len(bands) - 0.4)
    axis.set_xticks(range(len(bands)), [band_label(band, matched) for band in bands])
    axis.set_xlabel(f"Band, and the median number of books its queries match (of {workload['books']:,})")
    axis.set_ylabel("Search latency, ms (log scale)")
    axis.set_title(f"Search latency by band with 4 workers (C4), 25 clients: dot median, bar to p95",
                   loc="left")
    axis.legend(loc="upper left")
    return figure


def gigabytes(value: float, _position: int) -> str:
    return f"{value:g}"


def extrapolation_panel(axis, lines, limit_gb: float, limit_label: str, title: str) -> None:
    books = [0, corpus.TARGETS[-1]]
    for label, per_book, color, measured_books in lines:
        axis.plot(books, [per_book * count / corpus.GB for count in books], color=color, linewidth=1.5, label=label)
        axis.plot([measured_books], [per_book * measured_books / corpus.GB], linestyle="none", marker=MEASURED_MARK,
                  markersize=5, color=color)
    axis.axhline(limit_gb, color=figures.TEXT_SECONDARY, linewidth=1, linestyle=LIMIT_LINE)
    axis.annotate(f"{limit_label} = {limit_gb:.1f} GB", (0, limit_gb), xytext=(2, 4), textcoords="offset points",
                  fontsize=6.5, color=figures.TEXT_SECONDARY, va="bottom")
    for target in corpus.TARGETS:
        axis.axvline(target, color=figures.GRID, linewidth=0.8)
    axis.set_xlim(0, corpus.TARGETS[-1] * 1.02)
    axis.set_ylim(0, limit_gb * 1.35)
    axis.set_xticks([0, *corpus.TARGETS], ["0", *[f"{target:,}" for target in corpus.TARGETS]])
    axis.set_xlabel("Books in the corpus")
    axis.set_title(title, loc="left", fontsize=8)


def extrapolation_figure(sizes, worker: dict[str, str]) -> plt.Figure:
    figure, (memory_axis, disk_axis) = plt.subplots(1, 2, figsize=(figures.WIDTH_IN, 2.6))
    memory_limit = corpus.capacity_bytes(worker["RAM"]) / corpus.GB
    disk_limit = corpus.capacity_bytes(worker["disco libre"]) / corpus.GB
    mongo_per_book = sizes.mongo_total / sizes.books
    extrapolation_panel(memory_axis, [("Design A, each search instance", sizes.memory_per_book(),
                                       figures.DESIGN_COLORS["A"], corpus.MEMORY_BOOKS)],
                        memory_limit, f"RAM of a worker, {worker['RAM']}", "Index in memory (Design A)")
    extrapolation_panel(disk_axis, [
        (f"whole copy: A's data computers, {corpus.INFRA} in B", mongo_per_book, WHOLE_COPY, sizes.books),
        ("half a copy: B's other shard members", mongo_per_book / 2, figures.DESIGN_COLORS["B"], sizes.books),
    ], disk_limit, f"free disk, {corpus.free_disk(worker)}", "MongoDB database on each computer")
    disk_axis.legend(loc="upper left", bbox_to_anchor=(0, 0.7), fontsize=6.5, frameon=True,
                     facecolor="white", edgecolor="none", framealpha=1)
    memory_axis.set_ylabel("GB")
    figure.suptitle("Straight lines: sizes grow in proportion to the books. Dots: measured. "
                    "Grey lines: 10,000 and 70,000 books.", y=-0.02, fontsize=7.5, color=figures.TEXT_SECONDARY)
    figure.tight_layout(w_pad=2.0)
    return figure


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--results", type=Path, default=Path("results"))
    parser.add_argument("--workload", type=Path, default=Path("corpus/workload.json"))
    parser.add_argument("--inventory", type=Path, default=Path("docs/cluster/inventory.md"))
    parser.add_argument("--out", type=Path, default=Path("docs/figures"))
    args = parser.parse_args()
    workload = json.loads(args.workload.read_text(encoding="utf-8"))
    times = corpus.band_times(args.results)
    sizes = corpus.measured_sizes(args.results)
    worker = corpus.computer(args.inventory, corpus.WORKER)
    plt.switch_backend("Agg")
    figures.style()
    args.out.mkdir(parents=True, exist_ok=True)
    figures.save(bands_figure(times, corpus.band_books(workload), workload), args.out, "corpus_bands")
    figures.save(extrapolation_figure(sizes, worker), args.out, "corpus_extrapolation")
    print(f"wrote corpus_bands and corpus_extrapolation (.pdf, .png) in {args.out}")


if __name__ == "__main__":
    main()
