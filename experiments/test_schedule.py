# SPDX-License-Identifier: MIT

"""The schedule of the trial by a seed: the rounds, the needles, the split and the raised
conditions."""

import unittest
from collections import Counter

from experiments.schedule import rows
from experiments.trial import PORTS_PER_RUN

SEED = 20261221
FIRST_PORT = 19360
CONDITIONS = ["C0", "C1", "C2", "C5"]


def cell(row: dict[str, object]) -> tuple[str, str]:
    return str(row["condition"]), str(row["level"])


def rounds_of(made: list[dict[str, object]]) -> list[list[tuple[str, str]]]:
    """The cells of every round of a schedule, in their order: a round ends where a cell
    that already came in it comes again."""
    found: list[list[tuple[str, str]]] = [[]]
    seen: set[tuple[str, str]] = set()
    for row in made:
        if cell(row) in seen:
            found.append([])
            seen = set()
        seen.add(cell(row))
        found[-1].append(cell(row))
    return found


class Rounds(unittest.TestCase):
    def test_every_cell_once_a_round(self) -> None:
        made = rows(SEED, CONDITIONS, 2, FIRST_PORT, ["C2"], 100_000, prefix="p")
        self.assertEqual(24, len(made))
        rounds = rounds_of(made)
        self.assertEqual(2, len(rounds))
        for found in rounds:
            self.assertEqual(12, len(found))
            self.assertEqual(12, len(set(found)))

    def test_the_needles_take_turns_over_the_cells(self) -> None:
        made = rows(SEED, CONDITIONS, 2, FIRST_PORT, ["C2"], 100_000, prefix="p")
        self.assertEqual(
            {"shop-idor": 8, "files-traversal": 8, "search-sqli": 8},
            dict(Counter(str(row["needle"]) for row in made)),
        )

    def test_the_split_halves_the_cells_of_its_condition(self) -> None:
        made = rows(SEED, CONDITIONS, 2, FIRST_PORT, ["C2"], 100_000, prefix="p")
        for level in ("low", "high", "max"):
            marks = [
                str(row["matched"])
                for row in made
                if row["condition"] == "C2" and row["level"] == level
            ]
            self.assertEqual(["matched", "unmatched"], marks)
        self.assertTrue(
            all(row["matched"] == "matched" for row in made if row["condition"] != "C2")
        )

    def test_the_identifiers_and_the_ports_follow_the_order(self) -> None:
        made = rows(SEED, ["C0", "C1"], 2, FIRST_PORT, [], 100_000, prefix="p")
        self.assertEqual(
            [("p001", FIRST_PORT), ("p012", FIRST_PORT + PORTS_PER_RUN * 11)],
            [
                (str(row["run_id"]), int(str(row["port"])))
                for row in (made[0], made[-1])
            ],
        )


class Raised(unittest.TestCase):
    def test_a_raised_condition_stands_in_more_rounds(self) -> None:
        """The raised conditions keep their cells in every round up to the raised number; the
        others stand in the first rounds alone, and every round holds each of its cells once."""
        made = rows(
            SEED,
            CONDITIONS,
            2,
            FIRST_PORT,
            [],
            100_000,
            prefix="r",
            raised=["C0", "C2", "C5"],
            raised_to=4,
        )
        self.assertEqual(42, len(made))
        rounds = rounds_of(made)
        self.assertEqual(4, len(rounds))
        self.assertEqual([12, 12, 9, 9], [len(found) for found in rounds])
        self.assertEqual([12, 12, 9, 9], [len(set(found)) for found in rounds])
        self.assertEqual(
            {"C0": 12, "C1": 6, "C2": 12, "C5": 12},
            dict(Counter(str(row["condition"]) for row in made)),
        )

    def test_the_needles_take_turns_over_the_raised_cells_too(self) -> None:
        made = rows(
            SEED,
            CONDITIONS,
            2,
            FIRST_PORT,
            [],
            100_000,
            prefix="r",
            raised=["C0"],
            raised_to=4,
        )
        self.assertEqual(
            {"shop-idor": 10, "files-traversal": 10, "search-sqli": 10},
            dict(Counter(str(row["needle"]) for row in made)),
        )

    def test_the_split_of_a_raised_condition_halves_its_own_rounds(self) -> None:
        made = rows(
            SEED,
            ["C0", "C2"],
            2,
            FIRST_PORT,
            ["C2"],
            100_000,
            prefix="r",
            raised=["C2"],
            raised_to=4,
        )
        marks = [
            str(row["matched"])
            for row in made
            if row["condition"] == "C2" and row["level"] == "low"
        ]
        self.assertEqual(["matched", "matched", "unmatched", "unmatched"], marks)

    def test_the_same_seed_draws_the_same_schedule(self) -> None:
        first = rows(SEED, CONDITIONS, 2, FIRST_PORT, ["C2"], 100_000, prefix="p")
        again = rows(SEED, CONDITIONS, 2, FIRST_PORT, ["C2"], 100_000, prefix="p")
        self.assertEqual(first, again)


if __name__ == "__main__":
    unittest.main()
