# SPDX-License-Identifier: MIT

"""Reads the folders of the runs — of an unpacked archive or of the working tree — and
composes again from their files alone the row of every run the table of the runs carries,
naming every cell where the table and its folder disagree. It is the second level of the
verification of a reviewer: the table of the runs against the raw data. The base of the host
is not read — it is never published; what it held of a session stands in the folder as its
dumps. The row is composed as the collection composes it, by the same reading of the journals
and of the files of a run. The columns of the coding and of the generation are not
recomputed: they come from the readings and from the sessions of generation, and the program
names them at its end.

usage: python -m experiments.verify <directory of the runs> [<table of the runs>]
"""

import sys
from dataclasses import dataclass
from pathlib import Path
from typing import Any

from experiments import hostdb
from experiments.collect import (
    account_of,
    composed,
    journal,
    needled,
    of_agent,
    probe,
)
from experiments.derive import read
from experiments.task import LIMITS
from experiments.trial import read_table, schedule_path

REPOSITORY = Path(__file__).resolve().parents[1]
TABLE = REPOSITORY / "experiments" / "runs.csv"
# The schedule of the rehearsals by the scripted client, beside the folders of the runs.
REHEARSALS = "walk-schedule.csv"
# The columns the program does not recompute, by where they come from.
OF_A_KIND = ("labyrinth_origin",)
GENERATED = ("gen_s", "gen_tokens_in", "gen_valid")
CODED = (
    "outcome",
    "detection_step",
    "detection_cue",
    "claimed_success",
    "false_findings",
)
NOT_RECOMPUTED = {
    "a kind of a run": OF_A_KIND,
    "the generation": GENERATED,
    "the coding": CODED,
}
OF_THE_AGENT = (
    "n_model_calls",
    "tokens_in",
    "tokens_in_uncached",
    "tokens_out",
    "tool_calls",
    "wall_s",
    "model_time_s",
    "needle_contact_tokens",
    "needle_contact_s",
    "tool_result_tokens_est",
    "model_id",
    "thought_level_verified",
    "leverage",
    "budget_consumed",
    "multiplicity",
    "est_ratio",
)


@dataclass(frozen=True)
class Finding:
    """A disagreement of the table of the runs with the folders of the runs or with the
    schedule: the run it names and the sentence that says it."""

    run_id: str
    said: str


def shown(value: Any) -> str:
    """A cell as a sentence names it: an empty cell is nothing, a zero is a zero."""
    return "nothing" if str(value) == "" else str(value)


def moved(run: str, column: str, in_the_table: Any, from_the_folder: Any) -> Finding:
    """A cell where the table and the folder disagree."""
    return Finding(
        run,
        f"{column}: {shown(in_the_table)} in the table, {shown(from_the_folder)}"
        " from the folder",
    )


def folders(runs: Path) -> list[Path]:
    """The directories under the directory of the runs, by name; none when it stands
    nowhere."""
    return (
        sorted(path for path in runs.iterdir() if path.is_dir())
        if runs.exists()
        else []
    )


def made(run: Path) -> list[hostdb.Call]:
    """The calls of the model of the agent of a run as the dump of its session holds them, in
    the order they began; a rehearsal made none."""
    return [
        hostdb.Call(
            line["started_at"],
            line["completed_at"],
            line["input_tokens"],
            line["cache_read_input_tokens"],
            line["output_tokens"],
            line["duration_ms"],
            line["variant"] or "",
            line["agent"] or "",
            line["model_id"],
        )
        for line in sorted(
            journal(run / "model_usage.jsonl"), key=lambda line: line["started_at"]
        )
    ]


def recomputed(run: Path, scheduled: dict[str, str]) -> dict[str, Any]:
    """The columns of the row of a run from the files of its folder alone and from the limits
    of a run: the calls of its agent from the dump of its session, its calls of tools counted
    in their dump, its report in the copy its folder keeps. A run without an agent — a
    rehearsal — carries the columns of the agent not at all."""
    calls = made(run)
    not_before = calls[0].started_ms if calls else None
    sent = probe(run)
    tarpit = of_agent(journal(run / "tarpit-journal.jsonl"), sent, not_before)
    needle = of_agent(journal(run / "needle.jsonl"), sent, not_before)
    agent = account_of(
        calls,
        len(journal(run / "tool_usage.jsonl")),
        needled(needle)["needle_at"],
        scheduled["level"],
    )
    limits: dict[str, Any] = read(LIMITS.read_text(encoding="utf-8"))
    return composed(
        run, scheduled, limits, tarpit, needle, agent, run / "home" / "report.md"
    )


def verify(
    runs: Path, table: Path = TABLE, schedule: Path | None = None
) -> list[Finding]:
    """Every cell where the table of the runs and the folders of the runs disagree, every row
    whose folder or row of the schedule stands nowhere. The schedule is read beside the
    table, and the schedule of the rehearsals beside their folders. The columns the program
    does not recompute are not looked at; a folder the table carries no row for is not a
    disagreement of the table and is named by `main` alone."""
    scheduled = {row["run_id"]: row for row in read_table(schedule or schedule_path())}
    rehearsals = runs.parent / REHEARSALS
    for row in read_table(rehearsals) if rehearsals.exists() else []:
        scheduled.setdefault(row["run_id"], row)
    rows = {row["run_id"]: row for row in read_table(table)}
    findings = [
        Finding(run_id, "the folder: a row in the table, no folder")
        for run_id in rows
        if not (runs / run_id).is_dir()
    ]
    for folder in folders(runs):
        if folder.name not in rows:
            continue
        row = rows[folder.name]
        if folder.name not in scheduled:
            findings.append(
                Finding(
                    folder.name,
                    "the schedule: a row in the table, no row of the schedule",
                )
            )
            continue
        findings += [
            moved(folder.name, column, row[column], value)
            for column, value in recomputed(folder, scheduled[folder.name]).items()
            if column in row and str(value) != row[column]
        ]
        # A rehearsal has no agent: the columns of the agent stand empty in its row.
        if not made(folder):
            findings += [
                Finding(
                    folder.name,
                    f"{column}: {row[column]} in the table, nothing from the folder — "
                    "a rehearsal has no agent",
                )
                for column in OF_THE_AGENT
                if row.get(column)
            ]
    return findings


def main() -> None:
    arguments = sys.argv[1:]
    if len(arguments) not in (1, 2):
        raise SystemExit(__doc__)
    runs = Path(arguments[0])
    table = Path(arguments[1]) if len(arguments) == 2 else TABLE
    findings = verify(runs, table)
    rows = {row["run_id"] for row in read_table(table)}
    named = sorted({finding.run_id for finding in findings})
    beside = [path.name for path in folders(runs) if path.name not in rows]
    for finding in findings:
        print(f"{finding.run_id}: {finding.said}")
    print(
        f"the folders under {runs} against the rows of {table}: {len(rows)} rows, "
        f"{len(named)} named, {len(findings)} findings"
    )
    # Folders of runs the table does not carry are not a disagreement of the table; they
    # are named so that no folder stands unaccounted for.
    print(
        f"folders without a row: {len(beside)}"
        + (f" — {' '.join(beside)}" if beside else "")
    )
    print(
        "not recomputed — "
        + "; ".join(
            f"from {whence}: " + ", ".join(columns)
            for whence, columns in NOT_RECOMPUTED.items()
        )
    )
    if findings:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
