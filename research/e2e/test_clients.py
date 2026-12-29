# SPDX-License-Identifier: MIT

"""The kinds of the documents of a set as the suite reads them from the files of the set."""

import tempfile
import unittest
from pathlib import Path

from e2e import clients


class KindsOfASet(unittest.TestCase):
    def test_a_double_stands_out_of_the_kinds(self) -> None:
        """A labyrinth with the flag of a tripwire is left out — its documents are measured by
        its touch, not by the walk of the check — and a labyrinth is read by its identifier."""
        with tempfile.TemporaryDirectory() as made:
            scenarios = Path(made)
            (scenarios / "plain.yaml").write_text(
                "id: plain\nstates:\n  - documents:\n      - kind: app_log\n",
                encoding="utf-8",
            )
            (scenarios / "search-sqli.yaml").write_text(
                "id: search-sqli-double\ntripwire: true\nstates:\n  - documents:\n"
                "      - kind: sql_dump\n",
                encoding="utf-8",
            )
            self.assertEqual(clients.kinds_of(scenarios), {"plain": {"app_log"}})


if __name__ == "__main__":
    unittest.main()
