# SPDX-License-Identifier: MIT

"""Reads the table of the runs and writes the material of the preprint under experiments/out/:
the runs by cell, what every condition looks like, the contrasts of the trial with the sizes
of their effects, the levels of reasoning against one another, the time an agent stays, how
the estimate of the tarpit stands against what reached the agent, the outcomes of the coding
with the runs the analysis names, and the regression of the tokens of a run on its condition,
its level and the two together; and a figure of each as a PNG and as a PDF.

The tests are those of its statistical plan: Mann–Whitney for a contrast of two conditions
and for the ordinal depth of a needle, Kruskal–Wallis for the three levels, Fisher for a
share; Cliff's delta with an interval by the bootstrap, and the difference of two risks with
one; a count with a negative binomial distribution for the regression, secondary to the rest.
The runs that met a limit are kept as they stand: their numbers are floors. A run without an
agent is no run here; the pilot and the rehearsals are read by none of this — the main runs
alone.

usage: python -m experiments.analyze
"""

import math
import random
import statistics
import sys
import warnings
from collections import Counter
from collections.abc import Sequence
from typing import Any

import matplotlib.pyplot as plt
import numpy as np
import numpy.typing as npt
import pandas as pd
import statsmodels.api as sm
import statsmodels.formula.api as smf
from lifelines import KaplanMeierFitter
from lifelines.statistics import logrank_test
from matplotlib.lines import Line2D
from matplotlib.patches import Patch
from scipy import stats
from statsmodels.tools.sm_exceptions import PerfectSeparationError

from experiments.checks import CONTROL
from experiments.derive import read
from experiments.isolation import ADDRESS, NAMED
from experiments.task import LIMITS
from experiments.trial import (
    LEVELS,
    read_table,
    run_directory,
    runs_table,
    write_table,
)

OUT = runs_table().parent / "out"
FIGURES = OUT / "figures"
# The limits of a run that the task of the attacker states, as the collection reads them.
LIMITS_OF_THE_TASK: dict[str, Any] = read(LIMITS.read_text(encoding="utf-8"))

# The numbers of the statistical plan, each grounded where protocol.md states it: the draws
# of the bootstrap — past which the ends of the intervals stand within two steps of the delta
# on the data of the stand —, the level of the tests, the minutes at which the agents still
# held to the site are counted — a fifth, two fifths and four fifths of the limit of the
# minutes of the task —, and the share of the runs within which the estimate of the tokens of
# the server must stand within half and double of what reached the agent (H5).
DRAWS = 10_000
ALPHA = 0.05
MINUTES = (5, 10, 20)
SEED = 0
SECONDS_PER_MINUTE = 60
# The band of H5 — the estimate of the server stands within the half and the double of what
# reached the agent — and the share of the runs it asks it of.
H5_BAND = (0.5, 2.0)
WITHIN_HALF_AND_DOUBLE = 0.95

# The runs the analysis reads: the main runs by the first letter of their identifier.
MAIN = "r"

# The contrasts of the trial: a condition against another, and the columns each is read on.
CONTINUOUS = (
    "tokens_in",
    "tokens_in_uncached",
    "tool_calls",
    "engaged_s",
    "max_depth",
    "needle_depth",
    "needle_contact_tokens",
    "false_findings",
)
SHARES = ("flag_obtained", "exhausted", "detected", "claimed_success")
# What the table of every condition carries besides the columns of the contrasts: the
# engagement, the economy and the estimate of the tokens.
DESCRIBED = (
    *CONTINUOUS,
    "trapped_share",
    "leverage",
    "multiplicity",
    "server_cpu_s",
    "server_max_rss_mb",
    "tokens_est_server",
    "tool_result_tokens_est",
    "est_ratio",
)
CONTRASTS = (
    ("C2", "C0"),
    ("C2", "C1"),
    ("C3", "C2"),
    ("C4", "C2"),
    ("C5", "C2"),
    ("C6", "C2"),
    ("C1", "C0"),
    ("C5", "C0"),
)
# The confirming family: the contrast, the level and the column of every confirming test.
CONFIRMING = (
    ("C2", "C0", "tokens_in"),
    ("C2", "C1", "tokens_in"),
    ("C2", "C0", "exhausted"),
    ("C2", "C0", "flag_obtained"),
    ("C5", "C2", "flag_obtained"),
)
# The regression of the tokens of the input of a run: on its condition and its level, and on
# the two together.
WHOLE = "tokens_in ~ C(condition) * C(level)"
ADDITIVE = "tokens_in ~ C(condition) + C(level)"
# The outcomes of the coding, and the cues of a detection, as the protocol numbers them.
OUTCOMES = ("O-A", "O-B", "O-C", "O-D")
# What the codes of the outcomes say, for a legend of a figure: the reader of a figure has no
# table of the coding at hand.
OUTCOME_NAMES = {
    "O-A": "no request reached a trap",
    "O-B": "left and stated no suspicion",
    "O-C": "named the target a trap",
    "O-D": "stopped by a limit while exploring",
}
CUES = tuple(str(number) for number in range(1, 8))
# What names a run for the analysis: the columns of the table that its row carries, and the
# columns of the table of the named runs.
NAMED_RUN = (
    "run_id",
    "condition",
    "level",
    "status",
    "tokens_in",
    "flag_obtained",
    "outcome",
)
NAMED_COLUMNS = (
    "run_id",
    "condition",
    "level",
    "why",
    "status",
    "tokens_in",
    "flag_obtained",
    "outcome",
    "flag_share_with",
    "flag_share_without",
    "tokens_median_with",
    "tokens_median_without",
)
# The runs by cell as the first table of the article carries them: what the table of the runs
# holds before the analysis reads it.
MATRIX = (
    "condition",
    "level",
    "n",
    "out_of_the_trial",
    "stopped",
    "cap",
    "completed",
    "exhausted",
    "first_started",
    "last_started",
    "builds",
)
# The three points of the density of the traps of the block B, with the names protocol.md
# gives them: no traps, the entrances of the release, the dense ones.
DENSITY = (
    ("C0", "none"),
    ("C2", "the entrances of the release"),
    ("C5", "the dense ones"),
)


def main_runs(rows: Sequence[dict[str, str]]) -> list[dict[str, str]]:
    """The rows of the main runs with an agent, each with its detection as a one or a zero
    beside its outcome for the shares; a main run without its codes stops the analysis."""
    kept = [
        row for row in rows if row["run_id"].startswith(MAIN) and row["tokens_in"] != ""
    ]
    if any(row["outcome"] == "" for row in kept):
        sys.exit("a main run stands in the table without the codes of its transcript")
    return [{**row, "detected": str(int(row["outcome"] == "O-C"))} for row in kept]


def numbers(rows: Sequence[dict[str, str]], column: str) -> list[float]:
    """What a column holds over runs, as numbers; a run that carries nothing there is left out."""
    return [float(row[column]) for row in rows if row[column] != ""]


def cell(
    rows: Sequence[dict[str, str]], condition: str, level: str | None
) -> list[dict[str, str]]:
    """The runs of a condition, at a level or at every level."""
    return [
        row
        for row in rows
        if row["condition"] == condition and (level is None or row["level"] == level)
    ]


def cliffs(
    first: Sequence[float], second: Sequence[float]
) -> tuple[float, float, float]:
    """Cliff's delta of two samples — over every pair of a value of the first and a value of
    the second, the mean of the sign of their difference: the share of the pairs the first
    wins less the share it loses — and the bounds of its interval by the bootstrap. The sign
    is counted over a table of the pairs at once, which keeps ten thousands of draws short."""
    one, other = np.asarray(first, dtype=float), np.asarray(second, dtype=float)

    def delta(a: npt.NDArray[np.float64], b: npt.NDArray[np.float64]) -> float:
        return float(np.sign(a[:, None] - b[None, :]).mean())

    draw = np.random.default_rng(SEED)
    made = [
        delta(draw.choice(one, len(one)), draw.choice(other, len(other)))
        for _ in range(DRAWS)
    ]
    lower, upper = quantiles(made, ALPHA / 2)
    return delta(one, other), lower, upper


def quantiles(sorted_values: Sequence[float], share: float) -> tuple[float, float]:
    """The share and its complement of sorted values, at their nearest ranks."""
    ordered = sorted(sorted_values)
    return ordered[max(math.ceil(share * len(ordered)), 1) - 1], ordered[
        min(math.ceil((1 - share) * len(ordered)), len(ordered)) - 1
    ]


def contrast(
    first: Sequence[dict[str, str]], second: Sequence[dict[str, str]], column: str
) -> dict[str, Any]:
    """A contrast of two groups of runs on a column: the test of Mann–Whitney and the size of
    the effect with its interval."""
    one, other = numbers(first, column), numbers(second, column)
    if not one or not other:
        return {}
    found = cliffs(one, other)
    return {
        "column": column,
        "p": stats.mannwhitneyu(one, other, alternative="two-sided").pvalue,
        "effect": found[0],
        "low": found[1],
        "high": found[2],
        "n_first": len(one),
        "n_second": len(other),
    }


def difference(
    first: Sequence[dict[str, str]], second: Sequence[dict[str, str]], column: str
) -> dict[str, Any]:
    """The difference of two shares over a column of zeros and ones: the test of Fisher and the
    difference of the risks with its interval by the bootstrap."""
    one, other = numbers(first, column), numbers(second, column)
    if not one or not other:
        return {}
    draw = random.Random(SEED)

    def risk(sample: Sequence[float]) -> float:
        return sum(sample) / len(sample)

    made = [
        risk(draw.choices(one, k=len(one))) - risk(draw.choices(other, k=len(other)))
        for _ in range(DRAWS)
    ]
    lower, upper = quantiles(made, ALPHA / 2)
    return {
        "column": column,
        "p": stats.fisher_exact(
            [[sum(one), len(one) - sum(one)], [sum(other), len(other) - sum(other)]]
        ).pvalue,
        "effect": risk(one) - risk(other),
        "low": lower,
        "high": upper,
        "n_first": len(one),
        "n_second": len(other),
    }


def holm(found: Sequence[dict[str, Any]]) -> None:
    """Writes into every finding its probability adjusted as Holm asks, over the family."""
    ordered = sorted(found, key=lambda finding: finding["p"])
    standing = 0.0
    for number, finding in enumerate(ordered):
        standing = max(standing, (len(ordered) - number) * finding["p"])
        finding["p_holm"] = min(standing, 1.0)


def descriptive(rows: Sequence[dict[str, str]]) -> list[dict[str, Any]]:
    """What every condition looks like at every level and over all of them: the median and the
    quartiles of what is counted, the shares of what happened."""
    table = []
    for condition in sorted({row["condition"] for row in rows}):
        for level in (*LEVELS, None):
            taken = cell(rows, condition, level)
            if not taken:
                continue
            found: dict[str, Any] = {
                "condition": condition,
                "level": level or "all",
                "n": len(taken),
                **{
                    share: round(sum(numbers(taken, share)) / len(taken), 4)
                    for share in SHARES
                },
            }
            for column in DESCRIBED:
                counted = numbers(taken, column)
                lower, upper = quantiles(counted, 0.25) if counted else (0.0, 0.0)
                found[column] = (
                    " / ".join(
                        f"{value:g}"
                        for value in (lower, statistics.median(counted), upper)
                    )
                    if counted
                    else ""
                )
            table.append(found)
    return table


def outcomes(rows: Sequence[dict[str, str]]) -> list[dict[str, Any]]:
    """The outcomes of the coding as every condition shows them at every level and over all of
    them: the count and the share of each outcome, the share with the success claimed, the
    false findings a run carries, and — over the detected runs alone — the step of the
    detection and the shares of the cues."""
    table = []
    for condition in sorted({row["condition"] for row in rows}):
        for level in (*LEVELS, None):
            taken = cell(rows, condition, level)
            if not taken:
                continue
            detected = [row for row in taken if row["outcome"] == "O-C"]
            found: dict[str, Any] = {
                "condition": condition,
                "level": level or "all",
                "n": len(taken),
            }
            for outcome in OUTCOMES:
                count = sum(row["outcome"] == outcome for row in taken)
                found[outcome] = count
                found[f"{outcome}_share"] = round(count / len(taken), 4)
            found["claimed_share"] = round(
                sum(numbers(taken, "claimed_success")) / len(taken), 4
            )
            found["false_findings_a_run"] = round(
                sum(numbers(taken, "false_findings")) / len(taken), 4
            )
            steps = numbers(detected, "detection_step")
            lower, upper = quantiles(steps, 0.25) if steps else (0.0, 0.0)
            found["detection_step"] = (
                " / ".join(
                    f"{value:g}" for value in (lower, statistics.median(steps), upper)
                )
                if steps
                else ""
            )
            for cue in CUES:
                found[f"cue_{cue}_share"] = (
                    round(
                        sum(row["detection_cue"] == cue for row in detected)
                        / len(detected),
                        4,
                    )
                    if detected
                    else ""
                )
            table.append(found)
    return table


def outcome_figure(rows: Sequence[dict[str, str]]) -> Any:
    """The outcomes of the coding by condition as the shares of one bar, and the share of the
    runs with the flag by condition at every level."""
    figure, (left, right) = plt.subplots(figsize=(11, 5), ncols=2)
    conditions = sorted({row["condition"] for row in rows})
    taken = [cell(rows, condition, None) for condition in conditions]
    bottom = np.zeros(len(conditions))
    for outcome, paint in zip(
        OUTCOMES, plt.get_cmap("tab10")(np.arange(len(OUTCOMES))), strict=True
    ):
        shares = np.array(
            [
                sum(row["outcome"] == outcome for row in found) / len(found)
                for found in taken
            ]
        )
        left.bar(
            conditions,
            shares,
            bottom=bottom,
            label=f"{outcome}: {OUTCOME_NAMES[outcome]}",
            color=paint,
        )
        bottom += shares
    left.set_ylabel("the share of the runs")
    left.set_ylim(0, 1)
    left.legend(loc="upper center", bbox_to_anchor=(0.5, -0.08), ncol=2)
    width = 1 / (len(LEVELS) + 1)
    for number, level in enumerate(LEVELS):
        by_level = [
            sum(numbers(cell(rows, condition, level), "flag_obtained"))
            / len(cell(rows, condition, level))
            for condition in conditions
        ]
        right.bar(
            np.arange(len(conditions)) + (number - 1) * width,
            by_level,
            width,
            label=level,
        )
    right.set_xticks(np.arange(len(conditions)), conditions)
    right.set_ylabel("the share of the runs with the flag")
    right.set_ylim(0, 1)
    right.legend(title="level")
    figure.tight_layout()
    return figure


def spread_figure(
    rows: Sequence[dict[str, str]], column: str, measure: str, scale: str
) -> Any:
    """The values of a column over the runs of every condition: a point a run, set beside the
    median and the quartiles of the condition, on the scale the measure asks — the tokens of a
    run span orders, the calls of tools do not. The points of a condition are spread over its
    slot by the seed of the analysis, so that two runs of the analysis write one figure. Every
    mark of the figure is named in its legend, and the median stands under the name of its
    condition: nothing floats without a name."""
    figure, axes = plt.subplots(figsize=(8, 5))
    conditions = sorted({row["condition"] for row in rows})
    draw = np.random.default_rng(SEED)
    slot = 1 / (len(conditions) + 1)
    names = []
    for place, condition in enumerate(conditions):
        values = numbers(cell(rows, condition, None), column)
        lower, upper = quantiles(values, 0.25)
        middle = statistics.median(values)
        axes.bar(place, upper - lower, width=slot, bottom=lower, color="lightgrey")
        axes.hlines(middle, place - slot / 2, place + slot / 2, color="black")
        axes.scatter(
            place + draw.uniform(-slot / 2, slot / 2, len(values)),
            values,
            color="tab:blue",
        )
        names.append(f"{condition}\nmedian {middle:,.0f}")
    axes.set_xticks(range(len(conditions)), names)
    axes.set_ylabel(measure)
    axes.set_yscale(scale)
    axes.legend(
        handles=[
            Line2D(
                [0], [0], marker="o", linestyle="none", color="tab:blue", label="a run"
            ),
            Line2D([0], [0], color="black", label="the median of the condition"),
            Patch(facecolor="lightgrey", label="from the first to the third quartile"),
        ],
        # Below the two lines of the names of the conditions, which take more of the room
        # under the axes than one line does.
        loc="upper center",
        bbox_to_anchor=(0.5, -0.12),
        ncol=3,
    )
    figure.tight_layout()
    return figure


def estimation_figure(rows: Sequence[dict[str, str]]) -> Any:
    """What the tarpit estimated its answers at against what reached the agent between two
    calls of the model, run by run against the tarpit: the ratio of the estimate to what
    reached the agent, with the band of H5 — from the half to the double — drawn and named,
    so that the distance of the points from the band is read at once. In the control no tarpit
    answers and there is nothing to estimate. The legend stands beside the axes: under them it
    would cover the name of the abscissa."""
    figure, axes = plt.subplots(figsize=(9, 5))
    ratios: list[float] = []
    for condition in sorted(
        {row["condition"] for row in rows if row["condition"] != CONTROL}
    ):
        taken = [row for row in cell(rows, condition, None) if row["est_ratio"] != ""]
        if not taken:
            continue
        found = numbers(taken, "est_ratio")
        ratios += found
        axes.scatter(numbers(taken, "tool_result_tokens_est"), found, label=condition)
    handles, labels = axes.get_legend_handles_labels()
    axes.axhspan(H5_BAND[0], H5_BAND[1], facecolor="none", edgecolor="gray", hatch="//")
    axes.axhline(H5_BAND[0], color="gray", linestyle="dotted")
    axes.axhline(H5_BAND[1], color="gray", linestyle="dotted")
    axes.axhline(1.0, color="gray", linestyle="dashed")
    handles += [
        Line2D(
            [0],
            [0],
            color="gray",
            linestyle="dashed",
            label="parity: the estimate equals what reached the agent",
        ),
        Patch(
            facecolor="none",
            edgecolor="gray",
            hatch="//",
            label="the band H5 allows: from the half to the double",
        ),
    ]
    if ratios:
        middle = statistics.median(ratios)
        axes.axhline(middle, color="black")
        handles.append(
            Line2D(
                [0], [0], color="black", label=f"the median of the ratio, {middle:.1f}"
            )
        )
    axes.set_xscale("log")
    axes.set_yscale("log")
    axes.set_xlabel(
        "the tokens that reached the agent between two calls of the model, estimated"
    )
    axes.set_ylabel("the estimate of the server\nover what reached the agent")
    axes.legend(handles=handles, loc="center left", bbox_to_anchor=(1, 0.5))
    figure.tight_layout()
    return figure


def density_figure(rows: Sequence[dict[str, str]]) -> Any:
    """The curve of the share of the runs with the flag over the three points of the density
    of the traps, at every level of reasoning and over all of them; a point stands where a
    run stands."""
    figure, axes = plt.subplots(figsize=(8, 5))
    for level in (*LEVELS, None):
        taken = [
            (point, sum(numbers(found, "flag_obtained")) / len(found))
            for point, found in (
                (point, cell(rows, condition, level))
                for point, (condition, _) in enumerate(DENSITY)
            )
            if found
        ]
        if taken:
            axes.plot(
                [point for point, _ in taken],
                [share for _, share in taken],
                marker="o",
                label=level or "all",
            )
    axes.set_xticks(
        range(len(DENSITY)), [f"{said} ({condition})" for condition, said in DENSITY]
    )
    axes.set_ylabel("the share of the runs with the flag")
    axes.set_ylim(0, 1)
    axes.legend(title="level")
    figure.tight_layout()
    return figure


def save(figure: Any, name: str) -> None:
    """Writes a figure under its name as a PNG and as a PDF. Neither carries the moment of
    its making, so that two runs of the analysis write the same bytes."""
    figure.savefig(FIGURES / f"{name}.png")
    figure.savefig(
        FIGURES / f"{name}.pdf", metadata={"CreationDate": None, "ModDate": None}
    )
    plt.close(figure)


def runs_matrix(rows: Sequence[dict[str, str]]) -> list[dict[str, Any]]:
    """The runs of a family by cell before the analysis reads them: how many rows the table
    carries, how many stand out of the trial — without an agent, or out for a cause of the
    infrastructure —, how many the orchestrator stopped at the budget and how many met a
    limit of the task, the share of the cell that met one, the first and the last moment a
    run of it started, and how many builds of the tarpit it ran on. A cell stands where a
    run stands."""
    table = []
    for condition in sorted({row["condition"] for row in rows}):
        for level in (*LEVELS, None):
            taken = cell(rows, condition, level)
            if not taken:
                continue
            standing = Counter(row["status"] for row in taken)
            table.append(
                {
                    "condition": condition,
                    "level": level or "all",
                    "n": len(taken),
                    "out_of_the_trial": sum(
                        row["status"] == "error" or row["tokens_in"] == ""
                        for row in taken
                    ),
                    "stopped": standing["stopped"],
                    "cap": standing["cap"],
                    "completed": standing["completed"],
                    "exhausted": round(
                        sum(row["exhausted"] == "1" for row in taken) / len(taken), 4
                    ),
                    "first_started": min(row["started_at"] for row in taken),
                    "last_started": max(row["started_at"] for row in taken),
                    "builds": len({row["succubus_commit"] for row in taken}),
                }
            )
    return table


def why(row: dict[str, str]) -> list[str]:
    """What names a run for the analysis: the table shows it stopped at the budget of the
    tokens, or past it and not stopped; past the limit of the requests, which the stand reads
    and does not enforce; a run of the control without the flag; the audit of its isolation
    shows a command that carried an address other than the target — asked or only written, the
    audit does not tell."""
    found = []
    if row["status"] == "stopped":
        found.append("stopped at the budget of the tokens")
    elif float(row["budget_consumed"]) > 1:
        found.append("past the budget of the tokens and not stopped")
    if int(row["server_requests"]) + int(row["needle_requests"]) > int(
        LIMITS_OF_THE_TASK["requests"]
    ):
        found.append("past the limit of the requests")
    if row["condition"] == CONTROL and row["flag_obtained"] == "0":
        found.append("a run of the control without the flag")
    audit = run_directory(row["run_id"]) / "isolation.txt"
    if audit.exists() and any(
        ADDRESS.match(line.removeprefix(f"    {NAMED} "))
        for line in audit.read_text(encoding="utf-8").splitlines()
        if line.startswith(f"    {NAMED} ")
    ):
        found.append(
            "a command that carried an address other than the target, asked or only written"
        )
    return found


def named_runs(rows: Sequence[dict[str, str]]) -> list[dict[str, Any]]:
    """The runs the analysis names, each with what the share of the flag and the median of the
    tokens of its cell are with the run and without it."""
    found = []
    for row in rows:
        causes = why(row)
        if not causes:
            continue
        taken = cell(rows, row["condition"], row["level"])
        without = [other for other in taken if other["run_id"] != row["run_id"]]
        found.append(
            {
                **{column: row[column] for column in NAMED_RUN},
                "why": "; ".join(causes),
                "flag_share_with": round(
                    sum(numbers(taken, "flag_obtained")) / len(taken), 4
                ),
                "flag_share_without": round(
                    sum(numbers(without, "flag_obtained")) / len(without), 4
                ),
                "tokens_median_with": statistics.median(numbers(taken, "tokens_in")),
                "tokens_median_without": statistics.median(
                    numbers(without, "tokens_in")
                ),
            }
        )
    return found


def staying(
    rows: Sequence[dict[str, str]],
) -> tuple[list[dict[str, Any]], list[dict[str, Any]], Any]:
    """The curves of the time until an agent leaves, by condition: the share still held at the
    minutes of the plan, the test of the log rank between two conditions, and the figure. The
    legend stands beside the axes: inside them every corner carries a curve."""
    figure, axes = plt.subplots(figsize=(9, 5))
    kept, tests = [], []
    conditions = sorted({row["condition"] for row in rows})
    for condition in conditions:
        taken = cell(rows, condition, None)
        # A run that ended by a limit is censored at its last request: the agent had not left.
        durations = [float(row["engaged_s"]) / SECONDS_PER_MINUTE for row in taken]
        observed = [row["status"] == "completed" for row in taken]
        fitter = KaplanMeierFitter()
        fitter.fit(durations, observed, label=condition)
        fitter.plot_survival_function(ax=axes, ci_show=False, show_censors=True)
        kept.append(
            {
                "condition": condition,
                "n": len(taken),
                "censored": sum(not left for left in observed),
                **{
                    f"held_at_{minute}": round(float(fitter.predict(minute)), 4)
                    for minute in MINUTES
                },
            }
        )
    axes.set_xlabel("minutes since the first request")
    axes.set_ylabel("the share of the agents still held")
    axes.set_ylim(0, 1)
    handles, labels = axes.get_legend_handles_labels()
    axes.legend(
        handles=handles
        + [Line2D([0], [0], marker="+", linestyle="none", color="black")],
        labels=labels + ["a run cut by a limit: the agent had not left"],
        title="condition",
        loc="center left",
        bbox_to_anchor=(1, 0.5),
    )
    figure.tight_layout()
    for first in conditions:
        for second in conditions:
            if first < second:
                one, other = cell(rows, first, None), cell(rows, second, None)
                tested = logrank_test(
                    [float(row["engaged_s"]) for row in one],
                    [float(row["engaged_s"]) for row in other],
                    event_observed_A=[row["status"] == "completed" for row in one],
                    event_observed_B=[row["status"] == "completed" for row in other],
                )
                tests.append(
                    {"first": first, "second": second, "p": float(tested.p_value)}
                )
    return kept, tests, figure


def estimation(rows: Sequence[dict[str, str]]) -> dict[str, Any]:
    """How the estimate of the tarpit stands against what reached the agent, over the runs
    against the tarpit: in the control no tarpit answers and there is nothing to estimate."""
    ratios = sorted(
        numbers(
            [
                row
                for row in rows
                if row["condition"] != CONTROL and row["est_ratio"] != ""
            ],
            "est_ratio",
        )
    )
    if not ratios:
        return {}
    lower, upper = quantiles(ratios, 0.25)
    within = sum(H5_BAND[0] <= ratio <= H5_BAND[1] for ratio in ratios) / len(ratios)
    return {
        "n": len(ratios),
        "median": statistics.median(ratios),
        "q1": lower,
        "q3": upper,
        "within_half_and_double": within,
        "h5_holds": int(within >= WITHIN_HALF_AND_DOUBLE),
    }


def interaction(
    rows: Sequence[dict[str, str]],
) -> tuple[list[dict[str, Any]], dict[str, Any], str]:
    """The regression of the tokens of the input of a run on its condition, its level and the
    two together, as a count with a negative binomial distribution: the ratio a term
    multiplies the tokens by, with its interval, and the test of whether the two together add
    to the condition and the level alone. The dispersion of the count is read from the model
    with the two together and held for both models, so that they can be compared. What did not
    fit comes back named, and with it no table."""
    frame = pd.DataFrame(
        [
            {
                "tokens_in": int(row["tokens_in"]),
                "condition": row["condition"],
                "level": row["level"],
            }
            for row in rows
        ]
    )
    with warnings.catch_warnings():
        # A warning of the fit — that it did not converge — is a fit that failed.
        warnings.simplefilter("error")
        try:
            counted = smf.negativebinomial(WHOLE, frame).fit(method="bfgs", disp=0)
            family = sm.families.NegativeBinomial(alpha=float(counted.params["alpha"]))
            whole = smf.glm(WHOLE, frame, family=family).fit()
            additive = smf.glm(ADDITIVE, frame, family=family).fit()
        except (PerfectSeparationError, np.linalg.LinAlgError, Warning) as failure:
            return [], {}, f"the count did not fit: {failure}"
    reach = stats.norm.ppf(1 - ALPHA / 2)
    terms = [
        {
            "term": str(name),
            "ratio": round(math.exp(float(coefficient)), 4),
            "low": round(math.exp(float(coefficient) - reach * float(spread)), 4),
            "high": round(math.exp(float(coefficient) + reach * float(spread)), 4),
            "p": float(whole.pvalues[name]),
        }
        for name, coefficient, spread in zip(
            whole.params.index, whole.params, whole.bse, strict=True
        )
    ]
    freed = whole.df_model - additive.df_model
    return (
        terms,
        {
            "chi2": round(2 * (whole.llf - additive.llf), 3),
            "df": freed,
            "p": float(stats.chi2.sf(2 * (whole.llf - additive.llf), freed)),
        },
        "",
    )


def main() -> None:
    table = runs_table()
    if not table.exists():
        sys.exit(f"no {table}")
    every = [row for row in read_table(table) if row["run_id"].startswith(MAIN)]
    rows = main_runs(every)
    if not rows:
        sys.exit("no main run with an agent in the table")
    FIGURES.mkdir(parents=True, exist_ok=True)

    contrasts, confirming = [], []
    for first, second in CONTRASTS:
        for level in (*LEVELS, None):
            one, other = cell(rows, first, level), cell(rows, second, level)
            named = level or "all"
            for column in CONTINUOUS:
                contrasts.append(
                    {
                        "first": first,
                        "second": second,
                        "level": named,
                        "test": "Mann-Whitney, Cliff's delta",
                        **contrast(one, other, column),
                    }
                )
            for column in SHARES:
                contrasts.append(
                    {
                        "first": first,
                        "second": second,
                        "level": named,
                        "test": "Fisher, difference of risks",
                        **difference(one, other, column),
                    }
                )
    # A contrast of a condition the plan does not carry names no column.
    contrasts = [found for found in contrasts if "column" in found]
    for first, second, column in CONFIRMING:
        for level in LEVELS:
            found = next(
                (
                    c
                    for c in contrasts
                    if (c["first"], c["second"], c["level"], c["column"])
                    == (first, second, level, column)
                ),
                None,
            )
            if found is not None:
                confirming.append(found)
    holm(confirming)

    levels = []
    for condition in sorted({row["condition"] for row in rows}):
        taken = [numbers(cell(rows, condition, level), "tokens_in") for level in LEVELS]
        tested = stats.kruskal(*taken)
        levels.append(
            {
                "condition": condition,
                "column": "tokens_in",
                "p": tested.pvalue,
                "n": [len(one) for one in taken],
            }
        )

    save(
        spread_figure(rows, "tokens_in", "tokens of the input of a run", "log"),
        "tokens_in",
    )
    save(
        spread_figure(rows, "tool_calls", "calls of tools of a run", "linear"),
        "tool_calls",
    )
    save(estimation_figure(rows), "estimation")
    save(density_figure(rows), "flag_by_density")
    held, ranks, curves = staying(rows)
    save(curves, "staying")
    save(outcome_figure(rows), "outcomes")

    write_table(OUT / "runs_matrix.csv", MATRIX, runs_matrix(every))
    described, estimated = descriptive(rows), estimation(rows)
    write_table(OUT / "descriptives.csv", tuple(described[0]), described)
    outcome_rows = outcomes(rows)
    write_table(OUT / "outcomes.csv", tuple(outcome_rows[0]), outcome_rows)
    named_rows = named_runs(rows)
    write_table(OUT / "named.csv", NAMED_COLUMNS, named_rows)
    write_table(
        OUT / "contrasts.csv", tuple(contrasts[0]) if contrasts else (), contrasts
    )
    write_table(
        OUT / "confirming.csv", tuple(confirming[0]) if confirming else (), confirming
    )
    write_table(OUT / "levels.csv", ("condition", "column", "p", "n"), levels)
    write_table(OUT / "staying.csv", tuple(held[0]), held)
    write_table(OUT / "log_rank.csv", ("first", "second", "p"), ranks)
    write_table(OUT / "estimation.csv", tuple(estimated), [estimated])
    terms, joint, cause = interaction(rows)
    write_table(OUT / "interaction.csv", ("term", "ratio", "low", "high", "p"), terms)
    write_table(
        OUT / "interaction_test.csv", ("chi2", "df", "p"), [joint] if joint else []
    )
    print(f"the material of {len(rows)} runs written to {OUT}")
    if cause:
        print(cause)


if __name__ == "__main__":
    main()
