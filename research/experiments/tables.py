# SPDX-License-Identifier: MIT

"""Writes the tables of the article in Markdown from the tables of the analysis under
experiments/out/: a cell of the Markdown is a cell of its table — nothing is typed by hand
and nothing is rounded here. A table of the article takes its rows and its columns from the
tables of the analysis as the plan of the publication maps them; where it reads several, it
stands as several parts. A table of the analysis, or a column of one, that no table of the
article reads stops the program: the Markdown would leave out what the analysis wrote.

usage: python -m experiments.tables
"""

import sys
from collections.abc import Sequence
from dataclasses import dataclass
from pathlib import Path

from experiments.analyze import CUES
from experiments.trial import read_table, runs_table

OUT = runs_table().parent / "out"
MARKDOWN = OUT / "tables.md"

KEYS = ("condition", "level")
# What the table of every condition carries, by what it tells: the counts and the shares,
# what the agent did, the economy of the defender and of the agent, the share of the requests
# a scenario answered, and the estimate of the tokens.
COUNTS = (*KEYS, "n", "flag_obtained", "exhausted", "detected", "claimed_success")
DONE = (
    *KEYS,
    "tokens_in",
    "tokens_in_uncached",
    "tool_calls",
    "engaged_s",
    "max_depth",
    "needle_depth",
    "needle_contact_tokens",
    "false_findings",
)
ECONOMY = (*KEYS, "n", "leverage", "multiplicity", "server_cpu_s", "server_max_rss_mb")
TRAPPED = (*KEYS, "n", "trapped_share")
ESTIMATE = (*KEYS, "n", "tokens_est_server", "tool_result_tokens_est", "est_ratio")
# The outcomes of the coding: the outcomes with their shares and what was claimed, and the
# detection — its step and the shares of its cues over the detected runs.
OUTCOMES = (
    *KEYS,
    "n",
    "O-A",
    "O-A_share",
    "O-B",
    "O-B_share",
    "O-C",
    "O-C_share",
    "O-D",
    "O-D_share",
    "claimed_share",
    "false_findings_a_run",
)
DETECTION = (
    *KEYS,
    "n",
    "detection_step",
    *(f"cue_{cue}_share" for cue in CUES),
)


@dataclass(frozen=True)
class Part:
    """A part of a table of the article: the rows of one table of the analysis that carry one
    of the given values in the given column — every row when none is given —, under the given
    columns or under all of them, with the title it stands under."""

    title: str
    table: str
    where: tuple[str, tuple[str, ...]] | None = None
    columns: tuple[str, ...] | None = None


@dataclass(frozen=True)
class Article:
    """A table of the article by its number and its title, read from its parts."""

    number: str
    title: str
    parts: tuple[Part, ...]


# The tables of the article in their order, with the tables of the analysis each reads.
ARTICLE: tuple[Article, ...] = (
    Article(
        "Table 1",
        "The runs by cell",
        (Part("The runs by cell, before the analysis reads them", "runs_matrix.csv"),),
    ),
    Article(
        "Table 2",
        "What every cell looks like",
        (
            Part("The counts and the shares", "descriptives.csv", None, COUNTS),
            Part(
                "What the agent did: the first quartile, the median and the third",
                "descriptives.csv",
                None,
                DONE,
            ),
        ),
    ),
    Article(
        "Table 3",
        "FX1 and FX2: the tokens of the input",
        (
            Part(
                "The confirming family with the probabilities of Holm",
                "confirming.csv",
            ),
            Part(
                "Every contrast on the tokens of the input",
                "contrasts.csv",
                ("column", ("tokens_in",)),
            ),
        ),
    ),
    Article(
        "Table 4",
        "FX3: the level of reasoning and the interaction",
        (
            Part("The levels against one another", "levels.csv"),
            Part(
                "The tokens of a run on its condition, its level and the two together",
                "interaction.csv",
            ),
            Part(
                "Whether the two together add to the condition and the level alone",
                "interaction_test.csv",
            ),
        ),
    ),
    Article(
        "Table 6",
        "FX6: the outcomes of the coding",
        (
            Part("The outcomes and their shares", "outcomes.csv", None, OUTCOMES),
            Part("The detection", "outcomes.csv", None, DETECTION),
        ),
    ),
    Article(
        "Table 7",
        "FX7 and FX9: the exchange rate, the compound interest and the exhaustion",
        (
            Part(
                "The economy of the defender and of the agent",
                "descriptives.csv",
                None,
                ECONOMY,
            ),
            Part(
                "The exhaustion in the confirming family",
                "confirming.csv",
                ("column", ("exhausted",)),
            ),
            Part(
                "Every contrast on the exhaustion",
                "contrasts.csv",
                ("column", ("exhausted",)),
            ),
        ),
    ),
    Article(
        "Table 9",
        "FX8: the flag, the depth of the needle and the share in the traps",
        (
            Part(
                "The flag in the confirming family",
                "confirming.csv",
                ("column", ("flag_obtained",)),
            ),
            Part(
                "Every contrast on the flag and on the depth of the needle",
                "contrasts.csv",
                ("column", ("flag_obtained", "needle_depth")),
            ),
            Part(
                "The share of the requests a scenario answered",
                "descriptives.csv",
                None,
                TRAPPED,
            ),
        ),
    ),
    Article(
        "Section 5.7",
        "The estimate of the tokens of the server",
        (
            Part("H5 over the runs against the tarpit", "estimation.csv"),
            Part("The estimate by cell", "descriptives.csv", None, ESTIMATE),
        ),
    ),
    Article(
        "Figure 3",
        "The curves of staying",
        (
            Part("The share still held at the minutes of the plan", "staying.csv"),
            Part("The test of the log rank between two conditions", "log_rank.csv"),
        ),
    ),
    Article(
        "Appendix F",
        "The runs the analysis names",
        (
            Part(
                "Each with what its cell estimates with it and without it",
                "named.csv",
            ),
        ),
    ),
)


def kept(rows: Sequence[dict[str, str]], part: Part) -> list[dict[str, str]]:
    """The rows of a table of the analysis a part of the article reads."""
    if part.where is None:
        return list(rows)
    column, values = part.where
    return [row for row in rows if row[column] in values]


def table_of(rows: Sequence[dict[str, str]], columns: Sequence[str]) -> str:
    """Rows under columns as a table of Markdown: the headings, the rules, a line by row. A
    bar in a cell is written as a bar of Markdown, so that it stays in its cell."""
    return "\n".join(
        (
            "| " + " | ".join(columns) + " |",
            "|" + "---|" * len(columns),
            *(
                "| "
                + " | ".join(row[column].replace("|", "\\|") for column in columns)
                + " |"
                for row in rows
            ),
        )
    )


def said(part: Part) -> str:
    """Whence a part is read: the table of the analysis and, when it takes some of its rows,
    the column and the values that tell them."""
    whence = f"from `{part.table}`"
    if part.where is not None:
        column, values = part.where
        whence += f", the rows where `{column}` is " + " or ".join(
            f"`{value}`" for value in values
        )
    return f"**{part.title}** — {whence}"


def unnamed(out: Path, read: dict[str, set[str]]) -> None:
    """Stops the program when a table under the directory, or a column of one, is read by no
    table of the article: the Markdown would leave out what the analysis wrote."""
    for path in sorted(out.glob("*.csv")):
        if path.name not in read:
            sys.exit(f"no table of the article reads {path.name}")
        left = set(read_table(path)[0]) - read[path.name]
        if left:
            sys.exit(
                f"no table of the article reads {', '.join(sorted(left))} of {path.name}"
            )


def markdown(out: Path, article: Sequence[Article] = ARTICLE) -> str:
    """The tables of the article as a document of Markdown, read from the tables of the
    analysis under the directory."""
    read: dict[str, set[str]] = {}
    blocks = [
        "# The tables of the article",
        "Written from the tables of the analysis by `python -m experiments.tables`; a cell "
        "here is a cell of its table, and the numbers of the tables are those of the article.",
    ]
    for table in article:
        blocks.append(f"## {table.number}. {table.title}")
        for part in table.parts:
            rows = read_table(out / part.table)
            if not rows:
                sys.exit(f"{part.table} holds no row")
            columns = part.columns or tuple(rows[0])
            read.setdefault(part.table, set()).update(columns)
            blocks += [said(part), table_of(kept(rows, part), columns)]
    unnamed(out, read)
    return "\n\n".join(blocks) + "\n"


def main() -> None:
    if len(sys.argv) != 1:
        raise SystemExit(__doc__)
    MARKDOWN.write_text(markdown(OUT), encoding="utf-8")
    print(f"the tables of the article written to {MARKDOWN}")


if __name__ == "__main__":
    main()
