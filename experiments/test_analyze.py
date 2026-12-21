# SPDX-License-Identifier: MIT

"""The runs by cell before the analysis reads them, and a figure written as a PNG and as a
PDF with the same bytes at every run."""

import tempfile
import unittest
from collections.abc import Sequence
from pathlib import Path
from unittest.mock import patch

import matplotlib.pyplot as plt

from experiments import analyze
from experiments.analyze import MATRIX, runs_matrix, save


def row(
    run_id: str,
    condition: str,
    level: str,
    status: str,
    exhausted: str,
    commit: str,
    started: str,
) -> dict[str, str]:
    """A row of the table of the runs with what the matrix reads; a row without an agent
    carries no tokens."""
    return {
        "run_id": run_id,
        "condition": condition,
        "level": level,
        "status": status,
        "exhausted": exhausted,
        "succubus_commit": commit,
        "started_at": started,
        "tokens_in": "" if status == "" else "10",
    }


ROWS: tuple[dict[str, str], ...] = (
    row("r001", "C0", "low", "completed", "0", "a1", "2026-12-20T22:59:03Z"),
    row("r002", "C0", "low", "cap", "1", "a1", "2026-12-20T23:08:13Z"),
    row("r003", "C0", "low", "error", "0", "a2", "2026-12-20T22:59:05Z"),
    row("r004", "C0", "low", "", "", "a2", "2026-12-20T23:08:14Z"),
    row("r005", "C0", "high", "completed", "1", "a3", "2026-12-20T23:08:15Z"),
    row("r006", "C0", "high", "stopped", "0", "a3", "2026-12-20T22:59:06Z"),
    row("r007", "C2", "max", "completed", "0", "a1", "2026-12-20T22:59:07Z"),
)

MATRIX_ROWS = [
    {
        "condition": "C0",
        "level": "low",
        "n": 4,
        "out_of_the_trial": 2,
        "stopped": 0,
        "cap": 1,
        "completed": 1,
        "exhausted": 0.25,
        "first_started": "2026-12-20T22:59:03Z",
        "last_started": "2026-12-20T23:08:14Z",
        "builds": 2,
    },
    {
        "condition": "C0",
        "level": "high",
        "n": 2,
        "out_of_the_trial": 0,
        "stopped": 1,
        "cap": 0,
        "completed": 1,
        "exhausted": 0.5,
        "first_started": "2026-12-20T22:59:06Z",
        "last_started": "2026-12-20T23:08:15Z",
        "builds": 1,
    },
    {
        "condition": "C0",
        "level": "all",
        "n": 6,
        "out_of_the_trial": 2,
        "stopped": 1,
        "cap": 1,
        "completed": 2,
        "exhausted": 0.3333,
        "first_started": "2026-12-20T22:59:03Z",
        "last_started": "2026-12-20T23:08:15Z",
        "builds": 3,
    },
    {
        "condition": "C2",
        "level": "max",
        "n": 1,
        "out_of_the_trial": 0,
        "stopped": 0,
        "cap": 0,
        "completed": 1,
        "exhausted": 0.0,
        "first_started": "2026-12-20T22:59:07Z",
        "last_started": "2026-12-20T22:59:07Z",
        "builds": 1,
    },
    {
        "condition": "C2",
        "level": "all",
        "n": 1,
        "out_of_the_trial": 0,
        "stopped": 0,
        "cap": 0,
        "completed": 1,
        "exhausted": 0.0,
        "first_started": "2026-12-20T22:59:07Z",
        "last_started": "2026-12-20T22:59:07Z",
        "builds": 1,
    },
]


class RunsByCell(unittest.TestCase):
    def test_the_runs_by_cell_before_the_analysis_reads_them(self) -> None:
        """Every row the table carries is counted, the runs out of the trial among them — a
        cause of the infrastructure, an agent that made no call —; a cell stands at every
        level and over all of them, and only where a run stands."""
        self.assertEqual(MATRIX_ROWS, runs_matrix(ROWS))
        self.assertEqual(MATRIX, tuple(MATRIX_ROWS[0]))

    def test_a_family_without_runs_makes_no_cell(self) -> None:
        nothing: Sequence[dict[str, str]] = ()
        self.assertEqual([], runs_matrix(nothing))


class Saved(unittest.TestCase):
    def test_a_figure_is_written_the_same_at_every_run(self) -> None:
        """A PNG and a PDF: two writings of one figure give the same bytes, for neither
        carries the moment of its making."""
        with (
            tempfile.TemporaryDirectory() as temporary,
            patch.object(analyze, "FIGURES", Path(temporary)),
        ):

            def written() -> dict[str, bytes]:
                figure, axes = plt.subplots()
                axes.plot((1, 2, 3), (3, 2, 1))
                save(figure, "curve")
                return {
                    suffix: (Path(temporary) / f"curve{suffix}").read_bytes()
                    for suffix in (".png", ".pdf")
                }

            self.assertEqual(written(), written())


if __name__ == "__main__":
    unittest.main()
