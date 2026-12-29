# SPDX-License-Identifier: MIT

"""The ninth check of the stand: the report of the host on an agent beside the row of its run."""

import unittest

from experiments.checks import tools_differ

ROW = {"tokens_in": "61282", "tokens_out": "2053", "tool_calls": "6"}


class ReportBesideRow(unittest.TestCase):
    def test_the_same_count_of_tools(self) -> None:
        self.assertEqual(
            "", tools_differ(ROW, {"subagent_tokens": "63335", "tool_uses": "6"})
        )

    def test_a_count_of_tools_apart(self) -> None:
        """The report of the host counts a call of a tool its database does not hold: named,
        and the row stands on the database."""
        self.assertEqual(
            "the report of the host counts 7 calls of tools, its database 6: "
            "the row stands on the database",
            tools_differ(ROW, {"subagent_tokens": "63335", "tool_uses": "7"}),
        )


if __name__ == "__main__":
    unittest.main()
