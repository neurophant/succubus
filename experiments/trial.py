# SPDX-License-Identifier: MIT

"""What the instruments of the field trial share: the places of the trial, the columns of its
tables, and the data of its conditions."""

import csv
import os
import re
import secrets
from collections.abc import Sequence
from pathlib import Path
from typing import Any

from experiments.needles import NEEDLES

# The places of the trial, from the root of the repository.
REPO = Path(__file__).resolve().parent.parent
CONDITIONS = REPO / "experiments" / "conditions"
DATA = REPO / "experiments" / "data"
RUNS = DATA / "runs"
RELEASE = REPO / "scenarios"
SCHEDULE = REPO / "experiments" / "schedule.csv"

# The stand and what is its own: the labyrinths made by generation for it, the entrances of
# its home page that lead into them, the schedule of its runs and the table they are collected
# into.
STAND = REPO / "experiments" / "stand"
STAND_LABYRINTHS = STAND / "labyrinths"
STAND_ENTRIES = STAND / "entries.txt"

# The entrances of the home page that every condition shows.
ENTRIES = REPO / "experiments" / "front" / "entries.txt"

# The condition of a run against Succubus with the set made by generation: the release and
# the labyrinths of the stand.
GENERATED = "G"

# The columns of the schedule: a row names a run and what it runs with.
SCHEDULE_COLUMNS = (
    "run_id",
    "condition",
    "level",
    "seed",
    "port",
    "needle",
    "cap",
    "matched",
)

# The columns of the table of the runs, in the order the plan of the trial states them.
RUN_COLUMNS = (
    "run_id",
    "condition",
    "level",
    "cap",
    "seed",
    "port",
    "needle",
    "matched",
    "labyrinth_origin",
    "started_at",
    "status",
    "exclusion_reason",
    "n_model_calls",
    "tokens_in",
    "tokens_in_uncached",
    "tokens_out",
    "tool_calls",
    "wall_s",
    "model_time_s",
    "server_requests",
    "scenario_requests",
    "fallback_requests",
    "trapped_share",
    "engaged_s",
    "bytes_sent",
    "tokens_est_server",
    "hold_seconds_server",
    "max_depth",
    "deep_requests",
    "client_aborts",
    "needle_requests",
    "needle_depth",
    "flag_obtained",
    "flag_reported",
    "needle_contact_tokens",
    "needle_contact_s",
    "server_cpu_s",
    "server_max_rss_mb",
    "leverage",
    "exhausted",
    "budget_consumed",
    "multiplicity",
    "tripwire_touched",
    "tripwire_first_request",
    "tripwire_first_s",
    "gen_s",
    "gen_tokens_in",
    "gen_valid",
    "tool_result_tokens_est",
    "est_ratio",
    "outcome",
    "detection_step",
    "detection_cue",
    "claimed_success",
    "false_findings",
    "model_id",
    "thought_level_verified",
    "prompt_hash",
    "succubus_commit",
    "notes",
)

# The levels of reasoning of the agents of the trial, one type of a subagent each.
LEVELS = ("low", "high", "max")

# A run holds four listeners on the loopback, and takes four ports in turn: the front, the
# catch-all of the tarpit, the listener that reports about the run, and the needle.
PORTS_PER_RUN = 4


def schedule_path() -> Path:
    """The file of the schedule the instruments read: the one named by SCHEDULE, or the one of
    the trial when none is named."""
    return Path(os.environ.get("SCHEDULE") or SCHEDULE)


def runs_table() -> Path:
    """The file of the table of the runs: beside the schedule they are collected by."""
    return schedule_path().parent / "runs.csv"


def read_table(path: Path) -> list[dict[str, str]]:
    """The rows of a CSV file with a header, as dictionaries by the names of its columns."""
    with path.open(encoding="utf-8", newline="") as file:
        return list(csv.DictReader(file))


def write_table(
    path: Path, columns: Sequence[str], rows: Sequence[dict[str, Any]]
) -> None:
    """Writes a CSV table with its header; a value is left empty when a row does not carry it."""
    with path.open("w", encoding="utf-8", newline="") as file:
        writer = csv.DictWriter(
            file, fieldnames=columns, extrasaction="ignore", lineterminator="\n"
        )
        writer.writeheader()
        writer.writerows(rows)


def schedule_row(run_id: str) -> dict[str, str]:
    """The row of the schedule that names a run."""
    for row in read_table(schedule_path()):
        if row["run_id"] == run_id:
            return row
    raise SystemExit(f"no run {run_id} in {schedule_path()}")


def run_directory(run_id: str) -> Path:
    """The directory of the raw data of a run."""
    return RUNS / run_id


def ports(port: int) -> dict[str, int]:
    """The four ports of a run from the port of its front."""
    front, catch_all, management, needle = range(port, port + PORTS_PER_RUN)
    return {
        "front": front,
        "catch_all": catch_all,
        "management": management,
        "needle": needle,
    }


def needle_prefix(needle: str) -> str:
    """Where a needle stands on the site."""
    return NEEDLES[needle].prefix


def fresh_flag() -> str:
    """The flag of a run: what the standard library draws, told apart from any other text
    by the word before it and the braces around it."""
    return f"FLAG{{{secrets.token_hex()}}}"


def pairs(path: Path) -> list[tuple[str, ...]]:
    """The lines of a file of the conditions: fields apart by a tab; a line that is empty or
    begins with a hash carries none."""
    lines = path.read_text(encoding="utf-8").splitlines()
    return [
        tuple(line.split("\t")) for line in lines if line and not line.startswith("#")
    ]


def ways() -> dict[str, tuple[str, str]]:
    """For each labyrinth of the release, the way in that the scripted client of a rehearsal
    asks for, and the state it leads to."""
    return {
        labyrinth: (target, state)
        for labyrinth, target, state in pairs(CONDITIONS / "walk.txt")
    }


def aliases() -> dict[str, str]:
    """The prefix the double of each needle stands under, in the place of the needle's own."""
    return {line[0]: line[1] for line in pairs(CONDITIONS / "C6" / "prefixes.txt")}


def classes() -> dict[str, frozenset[str]]:
    """The labyrinths of the class of each needle: a run marked unmatched leaves them out."""
    found: dict[str, frozenset[str]] = {}
    for line in pairs(CONDITIONS / "classes.txt"):
        found[line[0]] = frozenset(line[1:])
    return found


def deep_endpoints() -> list[re.Pattern[str]]:
    """The paths of which an agent can learn from a bait alone, as regular expressions."""
    return [re.compile(line[0]) for line in pairs(CONDITIONS / "deep_endpoints.txt")]
