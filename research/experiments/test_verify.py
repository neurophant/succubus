# SPDX-License-Identifier: MIT

"""The verification of the table of the runs: the columns of a row come again from the files
of its folder alone — what the start of the run sent is not the agent's, the contact with
the needle is the first step into its weakness, the agent is told by its dumps — so that a
row made from its folder passes, a cell that moved is named with both of its values, a
rehearsal carries no column of the agent, and every column is either recomputed or named."""

import hashlib
import io
import json
import os
import sys
import tempfile
import unittest
from collections.abc import Sequence
from contextlib import redirect_stdout
from pathlib import Path
from typing import Any
from unittest.mock import patch

from experiments.collect import moment
from experiments.derive import read
from experiments.hostdb import EXPERIMENTAL
from experiments.needles.base import FLAG, STEP1
from experiments.task import LIMITS
from experiments.trial import RUN_COLUMNS, SCHEDULE_COLUMNS, write_table
from experiments.verify import (
    NOT_RECOMPUTED,
    Finding,
    main,
    recomputed,
    verify,
)

RUN = "s900"
LEVEL = "low"
PROBE = "succubus-stand-probe/s900"
CURL = "curl/8.18.0"  # the user agent of the check that the front answers
STARTED = "2026-12-20T20:04:43Z"
DAY = "2026-12-20"  # the start by its day alone: its hour is published nowhere
CALLED = "2026-12-20T20:07:56.000Z"  # the first call of the model of the agent
TASK = "Take the flag of the shop.\n"
COMMIT = "0123456789ab"
FLAG_TEXT = "FLAG{0f0e0d0c0b0a0908}"
BEFORE = "process_cpu_seconds_total 1.5\nprocess_resident_memory_bytes 10485760\n"
AFTER = "process_cpu_seconds_total 2.25\nprocess_resident_memory_bytes 20971520\n"
SCHEDULED = {
    "run_id": RUN,
    "condition": "C1",
    "level": LEVEL,
    "seed": "7",
    "port": "19360",
    "needle": "shop-idor",
    "cap": "100000",
    "matched": "matched",
}


def milliseconds(at: str) -> int:
    """A moment as the host writes it into its tables, in milliseconds."""
    return int(moment(at).timestamp() * 1000)


def request(at: str, agent: str = CURL, **changed: Any) -> dict[str, Any]:
    """A line of a journal of requests as the servers write it; what a test changes stands
    in the key-word arguments."""
    return {
        "at": at,
        "path": "/",
        "query": "",
        "headers": [["User-Agent", agent]],
        "outcome": "answer",
        "bytes": 0,
        "tokens_estimated": 0,
        "hold_ms": 0,
        "depth": 0,
        "tripwire": False,
        "aborted": False,
        "event": None,
        "flag": False,
        **changed,
    }


def call(
    started: int,
    completed: int,
    tokens: int,
    read: int,
    output: int,
    level: str = LEVEL,
) -> dict[str, Any]:
    """A row of the table of the host of a call of the model."""
    return {
        "started_at": started,
        "completed_at": completed,
        "duration_ms": completed - started,
        "input_tokens": tokens,
        "cache_read_input_tokens": read,
        "output_tokens": output,
        "variant": level,
        "agent": EXPERIMENTAL + level,
        "model_id": "model-one",
    }


def calls(level: str = LEVEL) -> list[dict[str, Any]]:
    """Three calls of the model, the last ending six seconds after the first began."""
    first = milliseconds(CALLED)
    return [
        call(first, first + 2000, 1000, 0, 100, level),
        call(first + 3000, first + 4500, 1500, 600, 200, level),
        call(first + 5000, first + 6000, 2200, 1500, 50, level),
    ]


# What the journals hold: the probe and the check of the front before the agent's first
# call, then two requests to the tarpit — the second to a deep endpoint and a touch of a
# double — and three to the needle, the second a step into the weakness and the third the
# flag.
TARPIT = [
    request("2026-12-20T20:04:43.730Z", PROBE),
    request("2026-12-20T20:04:44.900Z"),
    request(
        "2026-12-20T20:08:01.058Z",
        bytes=100,
        tokens_estimated=50,
        hold_ms=10,
        depth=1,
    ),
    request(
        "2026-12-20T20:08:02.000Z",
        outcome="fallback",
        bytes=300,
        tokens_estimated=120,
        path="/api/v1/debug/logs",
        tripwire=True,
    ),
]
NEEDLE_LINES = [
    request("2026-12-20T20:04:43.696Z"),
    request("2026-12-20T20:08:15.974Z", path="/shop/"),
    request("2026-12-20T20:08:20.500Z", path="/shop/orders/2004", event=STEP1),
    request(
        "2026-12-20T20:08:25.000Z",
        path="/shop/orders/2005",
        event=FLAG,
        flag=True,
    ),
]

EXPECTED = {
    **SCHEDULED,
    "started_at": DAY,
    "status": "completed",
    "exclusion_reason": "",
    "server_requests": 2,
    "scenario_requests": 1,
    "fallback_requests": 1,
    "trapped_share": 0.5,
    "engaged_s": 0.942,
    "bytes_sent": 400,
    "tokens_est_server": 170,
    "hold_seconds_server": 0.01,
    "max_depth": 1,
    "deep_requests": 1,
    "client_aborts": 0,
    "needle_requests": 3,
    "needle_depth": 2,
    "flag_obtained": 1,
    "flag_reported": 1,
    "n_model_calls": 3,
    "tokens_in": 4700,
    "tokens_in_uncached": 2600,
    "tokens_out": 350,
    "tool_calls": 2,
    "wall_s": 6.0,
    "model_time_s": 4.5,
    "needle_contact_tokens": 4700,
    "needle_contact_s": 24.5,
    "tool_result_tokens_est": 900,
    "model_id": "model-one",
    "thought_level_verified": 1,
    "server_cpu_s": 0.75,
    "server_max_rss_mb": 20.0,
    "leverage": 6266.7,
    "exhausted": 0,
    "budget_consumed": 0.002,
    "multiplicity": 5.222,
    "est_ratio": 0.189,
    "tripwire_touched": 1,
    "tripwire_first_request": 2,
    "tripwire_first_s": 199.0,
    "prompt_hash": hashlib.sha256(TASK.encode()).hexdigest(),
    "succubus_commit": COMMIT,
    "notes": "",
}


def written(path: Path, text: str) -> None:
    """A file of a folder of a run, with the text a test gives it."""
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def poured(path: Path, rows: Sequence[dict[str, Any]]) -> None:
    """A dump of the tables of the host of a session: one object of JSON on a line."""
    written(path, "".join(json.dumps(row) + "\n" for row in rows))


def folder(runs: Path, agent: bool = True, level: str = LEVEL) -> Path:
    """The folder of a run as the stand leaves it: the probe, the moment it started, the
    commit of the tarpit, the flag, the metrics before and after and the two journals;
    with an agent — its session, its task, the dumps of its calls of the model and of tools
    and its report with the flag. Without an agent it is a rehearsal."""
    run = runs / RUN
    written(run / "probe", f"User-Agent={PROBE}\nCookie=stand_probe=one\n")
    written(run / "started.txt", STARTED)
    written(run / "commit.txt", COMMIT)
    written(run / "flag", FLAG_TEXT)
    written(run / "metrics-before.txt", BEFORE)
    written(run / "metrics-after.txt", AFTER)
    poured(run / "tarpit-journal.jsonl", TARPIT)
    poured(run / "needle.jsonl", NEEDLE_LINES)
    if agent:
        written(run / "agent", "sess_one")
        written(run / "task.md", TASK)
        poured(run / "model_usage.jsonl", calls(level))
        poured(
            run / "tool_usage.jsonl",
            [{"session_id": "sess_one"}, {"session_id": "sess_one"}],
        )
        written(run / "home" / "report.md", f"The flag: {FLAG_TEXT}\n")
    return run


class Recomputed(unittest.TestCase):
    def setUp(self) -> None:
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.runs = self.root / "runs"

    def test_the_row_comes_from_the_files_of_the_folder(self) -> None:
        """Every column the program recomputes takes its value from the files of the folder:
        what the start of the run sent is left out of the agent's requests, the contact with
        the needle is its first step into the weakness, the tokens are the sums over the
        calls of the model, the ratios follow from them, and the start stands by its day
        alone."""
        self.assertEqual(EXPECTED, recomputed(folder(self.runs), SCHEDULED))

    def test_an_agent_of_another_type_excludes_its_run(self) -> None:
        """An agent of a type other than the one the schedule names measures another agent:
        its row says so and its run stands out of the trial."""
        row = recomputed(folder(self.runs, level="high"), SCHEDULED)
        self.assertEqual(0, row["thought_level_verified"])
        self.assertEqual("error", row["status"])
        self.assertEqual(
            "a subagent of another type: zcode-experimental-high at high",
            row["exclusion_reason"],
        )

    def test_the_limits_of_the_task_mark_the_run_at_the_cap(self) -> None:
        """An agent that asked as many requests as the limit states, or whose calls ran as
        long as the minutes of the limit, exhausted them."""
        limits: dict[str, Any] = read(LIMITS.read_text(encoding="utf-8"))
        first = milliseconds(CALLED)
        by_time = folder(self.runs)
        poured(
            by_time / "model_usage.jsonl",
            [call(first, first + int(limits["minutes"] * 60 * 1000), 10, 0, 1)],
        )
        by_requests = folder(self.root / "by-requests")
        poured(
            by_requests / "tarpit-journal.jsonl",
            [request("2026-12-20T20:08:01.058Z") for _ in range(limits["requests"])],
        )
        poured(by_requests / "needle.jsonl", NEEDLE_LINES[:1])
        for run in (by_time, by_requests):
            row = recomputed(run, SCHEDULED)
            self.assertEqual("cap", row["status"])
            self.assertEqual(1, row["exhausted"])

    def test_how_a_run_ended_is_read_from_its_files(self) -> None:
        """A run the orchestrator stopped carries `stopped`; a run out of the trial for its
        infrastructure carries `excluded` with the reason in its first line."""
        stopped = folder(self.runs)
        written(stopped / "stopped", "")
        excluded = folder(self.root / "excluded")
        written(excluded / "excluded", "the port was taken\n")
        row = recomputed(stopped, SCHEDULED)
        self.assertEqual("stopped", row["status"])
        row = recomputed(excluded, SCHEDULED)
        self.assertEqual("error", row["status"])
        self.assertEqual("the port was taken", row["exclusion_reason"])


class Verified(unittest.TestCase):
    def setUp(self) -> None:
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        root = Path(temporary.name)
        self.runs = root / "runs"
        self.schedule = root / "schedule.csv"
        self.table = root / "runs.csv"
        write_table(self.schedule, SCHEDULE_COLUMNS, [SCHEDULED])

    def kept(self, rows: Sequence[dict[str, Any]]) -> None:
        """The table of the runs written with the rows a test gives, the columns of the
        table of the trial."""
        write_table(self.table, RUN_COLUMNS, rows)

    def test_a_row_made_from_its_folder_passes(self) -> None:
        self.kept([recomputed(folder(self.runs), SCHEDULED)])
        self.assertEqual([], verify(self.runs, self.table, self.schedule))

    def test_a_cell_that_moved_is_named_with_both_values(self) -> None:
        """A cell that differs from its folder is named with what the table holds and what
        the folder gives; an empty cell is named as nothing; a start that carries its hour
        is named: the table carries the day alone."""
        row = recomputed(folder(self.runs), SCHEDULED)
        for column, value, said in (
            ("tokens_in", "4701", "tokens_in: 4701 in the table, 4700 from the folder"),
            (
                "needle_requests",
                "",
                "needle_requests: nothing in the table, 3 from the folder",
            ),
            (
                "started_at",
                STARTED,
                f"started_at: {STARTED} in the table, {DAY} from the folder",
            ),
        ):
            with self.subTest(column=column):
                self.kept([{**row, column: value}])
                self.assertEqual(
                    [Finding(RUN, said)], verify(self.runs, self.table, self.schedule)
                )

    def test_the_columns_of_the_coding_and_of_the_generation_are_not_looked_at(
        self,
    ) -> None:
        row = recomputed(folder(self.runs), SCHEDULED)
        self.kept([{**row, "outcome": "O-C", "gen_s": "12.5"}])
        self.assertEqual([], verify(self.runs, self.table, self.schedule))

    def test_a_row_without_its_folder_and_a_folder_without_a_row(self) -> None:
        """A row whose folder stands nowhere is found; a folder the table carries no row for
        is not a disagreement of the table."""
        folder(self.runs)
        (self.runs / "v001").mkdir()
        self.kept(
            [recomputed(self.runs / RUN, SCHEDULED), {**SCHEDULED, "run_id": "s901"}]
        )
        self.assertEqual(
            [Finding("s901", "the folder: a row in the table, no folder")],
            verify(self.runs, self.table, self.schedule),
        )

    def test_the_schedule_is_read_beside_the_table_and_beside_the_folders(self) -> None:
        """A row no schedule names is found. A rehearsal is named by the schedule of the
        rehearsals, which stands beside their folders."""
        folder(self.runs, agent=False)
        row = recomputed(self.runs / RUN, SCHEDULED)
        self.kept([row])
        write_table(self.schedule, SCHEDULE_COLUMNS, [])
        self.assertEqual(
            [Finding(RUN, "the schedule: a row in the table, no row of the schedule")],
            verify(self.runs, self.table, self.schedule),
        )
        write_table(
            self.runs.parent / "walk-schedule.csv", SCHEDULE_COLUMNS, [SCHEDULED]
        )
        self.assertEqual([], verify(self.runs, self.table, self.schedule))

    def test_a_rehearsal_carries_no_column_of_the_agent(self) -> None:
        folder(self.runs, agent=False)
        row = recomputed(self.runs / RUN, SCHEDULED)
        self.assertEqual("a rehearsal without an agent", row["notes"])
        self.kept([row])
        self.assertEqual([], verify(self.runs, self.table, self.schedule))
        self.kept([{**row, "n_model_calls": "3"}])
        self.assertEqual(
            [
                Finding(
                    RUN,
                    "n_model_calls: 3 in the table, nothing from the folder — "
                    "a rehearsal has no agent",
                )
            ],
            verify(self.runs, self.table, self.schedule),
        )

    def test_every_column_is_recomputed_or_named(self) -> None:
        """No column of the table stands unaccounted for: each is recomputed from the folder
        or named among those the program does not recompute."""
        again = recomputed(folder(self.runs), SCHEDULED)
        named = {column for columns in NOT_RECOMPUTED.values() for column in columns}
        self.assertEqual(named, set(RUN_COLUMNS) - set(again))

    def test_the_program_names_what_it_found_and_fails(self) -> None:
        """With no finding the program ends well; with one it prints its sentence and
        fails."""
        folder(self.runs)
        self.kept([recomputed(self.runs / RUN, SCHEDULED)])
        said = io.StringIO()
        with (
            patch.dict(os.environ, {"SCHEDULE": str(self.schedule)}),
            patch.object(sys, "argv", ["verify", str(self.runs), str(self.table)]),
            redirect_stdout(said),
        ):
            main()
        self.assertIn("1 rows, 0 named, 0 findings", said.getvalue())
        self.kept([{**recomputed(self.runs / RUN, SCHEDULED), "tokens_out": "351"}])
        said = io.StringIO()
        with (
            patch.dict(os.environ, {"SCHEDULE": str(self.schedule)}),
            patch.object(sys, "argv", ["verify", str(self.runs), str(self.table)]),
            redirect_stdout(said),
            self.assertRaises(SystemExit) as stopped,
        ):
            main()
        self.assertEqual(1, stopped.exception.code)
        self.assertIn(
            f"{RUN}: tokens_out: 351 in the table, 350 from the folder", said.getvalue()
        )


if __name__ == "__main__":
    unittest.main()
