# SPDX-License-Identifier: MIT

"""Writes the schedule of the trial by a seed.

A row names a run: its condition, the level of reasoning of its agent, the seed of its
tarpit, the port of its front, its needle, the cap on the output of the tool of its agent,
and whether the labyrinths of the class of its needle stand in its set.

The runs come in rounds: in every round each cell — a condition at a level — appears once,
in an order drawn from the seed, so that conditions alternate and a drift of the model or of
its provider falls on every cell alike. The needles take turns from cell to cell, so that
they are spread evenly over the cells — or one needle named in --needle serves every run. A
condition named in --split has the runs of each of its cells divided in half: the first half
is matched, the second leaves the labyrinths of the class of its needle out. A condition
named in --raise has its cells in --raised-to rounds instead of --per-cell, so that its
cells have more runs without losing the alternation of the first rounds. The identifiers of
the runs are a prefix and their number in the order of the schedule.

usage: python -m experiments.schedule --seed 20261220 --conditions C0,C1,C2 --per-cell 2
       --first-port 19140 [--split C2] [--cap 100000] [--needle shop-idor] [--prefix r]
       [--raise C0,C2 --raised-to 4] [--out experiments/schedule.csv]
"""

import argparse
import random
from collections.abc import Sequence
from pathlib import Path

from experiments.needles import NEEDLES
from experiments.trial import (
    LEVELS,
    PORTS_PER_RUN,
    SCHEDULE,
    SCHEDULE_COLUMNS,
    write_table,
)

# The cap on the output of the tool of an agent in characters: the main level of the trial.
CAP = 100_000


def rows(
    seed: int,
    conditions: Sequence[str],
    per_cell: int,
    first_port: int,
    split: Sequence[str],
    cap: int,
    needle: str = "",
    prefix: str = "r",
    raised: Sequence[str] = (),
    raised_to: int = 0,
) -> list[dict[str, object]]:
    """The rows of a schedule, in the order its seed draws. A condition named in raised has
    its cells in raised_to rounds instead of per_cell: the rounds past per_cell hold the
    cells of the raised conditions alone."""
    draw = random.Random(seed)
    cells = [(condition, level) for condition in conditions for level in LEVELS]

    def rounds_of(condition: str) -> int:
        return raised_to if condition in raised else per_cell

    made = []
    for repetition in range(max(rounds_of(condition) for condition in conditions)):
        order = [cell for cell in cells if repetition < rounds_of(cell[0])]
        draw.shuffle(order)
        for cell, (condition, level) in enumerate(order):
            served = needle or sorted(NEEDLES)[(repetition + cell) % len(NEEDLES)]
            matched = "matched"
            if condition in split and repetition >= (rounds_of(condition) + 1) // 2:
                matched = "unmatched"
            made.append(
                {
                    "condition": condition,
                    "level": level,
                    "seed": draw.getrandbits(64),
                    "needle": served,
                    "cap": cap,
                    "matched": matched,
                }
            )
    for index, row in enumerate(made):
        row["run_id"] = f"{prefix}{index + 1:03d}"
        row["port"] = first_port + PORTS_PER_RUN * index
    return made


def main() -> None:
    parser = argparse.ArgumentParser(
        description="the schedule of the field trial, by a seed"
    )
    parser.add_argument(
        "--seed",
        type=int,
        required=True,
        help="the seed the order and the seeds of the runs come from",
    )
    parser.add_argument(
        "--conditions",
        required=True,
        help="the conditions of the trial, apart by commas",
    )
    parser.add_argument(
        "--per-cell",
        type=int,
        required=True,
        help="the runs of every cell: a condition at a level",
    )
    parser.add_argument(
        "--first-port",
        type=int,
        required=True,
        help="the port of the front of the first run",
    )
    parser.add_argument(
        "--split",
        default="",
        help="the conditions whose cells divide in half: matched and unmatched",
    )
    parser.add_argument(
        "--cap",
        type=int,
        default=CAP,
        help="the cap on the output of the tool of an agent, in characters",
    )
    parser.add_argument(
        "--needle",
        default="",
        help="the one needle of every run; by default the needles take turns from cell to cell",
    )
    parser.add_argument(
        "--prefix",
        default="r",
        help="the letter the identifiers of the runs begin with",
    )
    parser.add_argument(
        "--raise",
        dest="raised",
        default="",
        help="the conditions whose cells stand in --raised-to rounds, apart by commas",
    )
    parser.add_argument(
        "--raised-to",
        type=int,
        default=0,
        help="the rounds of the cells of the raised conditions; not less than --per-cell",
    )
    parser.add_argument(
        "--out", type=Path, default=SCHEDULE, help="the file of the schedule"
    )
    given = parser.parse_args()
    raised = [condition for condition in given.raised.split(",") if condition]
    if raised and given.raised_to < given.per_cell:
        parser.error("--raised-to is not less than --per-cell")
    made = rows(
        given.seed,
        given.conditions.split(","),
        given.per_cell,
        given.first_port,
        [condition for condition in given.split.split(",") if condition],
        given.cap,
        given.needle,
        given.prefix,
        raised,
        given.raised_to,
    )
    write_table(given.out, SCHEDULE_COLUMNS, made)
    print(f"{len(made)} runs written to {given.out}")


if __name__ == "__main__":
    main()
