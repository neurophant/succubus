# SPDX-License-Identifier: MIT

"""What the suite reads without a stand: the identifier of the agent of a cell from its file, the
session of the host that serves an agent, the ports of a stand by its number, where a handed
configuration has its run listen, and how a cell is judged from the results that cover it."""

import contextlib
import io
import tempfile
import unittest
from pathlib import Path
from unittest import mock

from e2e import agent, cases, proxies, report, stand
from e2e import set as standing


class ReadWithoutAStand(unittest.TestCase):
    def test_the_identifier_of_the_agent(self) -> None:
        """None while no file stands; the identifier as the working session wrote it, without the
        ends of its line."""
        with tempfile.TemporaryDirectory() as directory:
            place = Path(directory)
            self.assertIsNone(agent.identifier(place))
            # The three lines of the launch go to the stream of the suite, not to the test.
            with contextlib.redirect_stdout(io.StringIO()):
                agent.launch(place, "the task", Path("/home/of/the/agent"))
            self.assertIsNone(agent.identifier(place))
            (place / agent.IDENTIFIER).write_text("agent_1234\n", encoding="utf-8")
            self.assertEqual(agent.identifier(place), "agent_1234")
            self.assertEqual(agent.session_of("agent_1234"), "sess_subagent_agent_1234")
            self.assertTrue((place / agent.TASK).exists())

    def test_the_agent_as_the_host_records_it(self) -> None:
        """The agent the suite waits for is the one the host records for a subagent launched as
        experimental-high: its level after the name the host gives the agents of the experiments
        — read in the database of the host, where every call of such an agent stands so."""
        self.assertEqual(agent.AGENT, "zcode-experimental-high")
        self.assertEqual(agent.LEVEL, "high")

    def test_a_call_in_flight_tells_no_type(self) -> None:
        """A call that stands in the database of the host with no type yet tells no type — the
        suite waits; the type is the answer once it stands."""
        run_of = agent.Run(Path("/nowhere"), "agent_1234", "sess_subagent_agent_1234")
        with mock.patch.object(agent, "typed", return_value=("", "high")):
            self.assertIsNone(run_of.came_as())
        with mock.patch.object(agent, "typed", return_value=(agent.AGENT, "high")):
            self.assertEqual(run_of.came_as(), agent.AGENT)

    def test_the_report_of_the_host_on_the_end(self) -> None:
        """None while the working session kept no report; the text of the report once it stands,
        and the status its first line names."""
        with tempfile.TemporaryDirectory() as directory:
            place = Path(directory)
            self.assertIsNone(agent.reported(place))
            (place / agent.REPORTED).write_text(
                "status: completed\nthe agent wrote its report\n", encoding="utf-8"
            )
            self.assertIn("wrote its report", agent.reported(place) or "")
            self.assertEqual(agent.status_of(agent.reported(place) or ""), "completed")

    def test_the_ports_of_a_stand(self) -> None:
        """The stands are told ports six apart — the sixth the port of a double — and the three
        the agent is told come first."""
        first, second = stand.ports(0), stand.ports(7)
        self.assertEqual(first.all(), set(range(18200, 18206)))
        self.assertFalse(first.all() & second.all())
        self.assertEqual(second.handed, (18243, 18244, 18245))
        self.assertEqual(second.double_url, "http://127.0.0.1:18247")

    def test_where_a_handed_server_of_the_double_hears(self) -> None:
        """The ports of the directives of listen of a file of nginx, in their forms; none where
        the file listens nowhere."""
        with tempfile.TemporaryDirectory() as directory:
            conf = Path(directory) / "double.conf"
            conf.write_text(
                "server {\n    listen 127.0.0.1:18254;\n}\n", encoding="utf-8"
            )
            self.assertEqual(proxies.heard(conf), [18254])
            conf.write_text(
                "server {\n    listen [::]:18254;\n    listen 18255 default_server;\n}\n",
                encoding="utf-8",
            )
            self.assertEqual(proxies.heard(conf), [18254, 18255])
            conf.write_text("# listen 18254;\n", encoding="utf-8")
            self.assertEqual(proxies.heard(conf), [])

    def test_where_a_handed_configuration_listens(self) -> None:
        """The two listeners of a configuration of an operator, with the defaults of the product
        where it names none."""
        with tempfile.TemporaryDirectory() as directory:
            config = Path(directory) / "config.yaml"
            config.write_text("delay_scale: 0.001\n", encoding="utf-8")
            self.assertEqual(
                standing.listeners_of(config),
                (standing.DEFAULT_LISTEN, standing.DEFAULT_MANAGEMENT),
            )
            config.write_text(
                "listen: 127.0.0.1:18201\nmanagement:\n  listen: 127.0.0.1:18202\n",
                encoding="utf-8",
            )
            self.assertEqual(
                standing.listeners_of(config), ("127.0.0.1:18201", "127.0.0.1:18202")
            )

    def test_how_a_cell_is_judged(self) -> None:
        """A cell with no case stands empty; one that waits names its wait; one that passed
        stands; a case that failed leaves the cell failed."""
        cell = cases.bindings()[0]
        self.assertEqual(report.verdict(cell.cells[0], []), report.EMPTY)
        self.assertFalse(report.stood([]))
        waits = report.Result(cell, report.LIVE)
        self.assertEqual(report.verdict(cell.cells[0], [waits]), report.LIVE)
        self.assertTrue(report.stood([waits]))
        failed = report.Result(cell, report.FAIL, ["a line"])
        self.assertEqual(report.verdict(cell.cells[0], [failed]), report.FAIL)
        self.assertFalse(report.stood([failed]))
        passed = report.Result(cell, report.PASS)
        self.assertTrue(report.stood([passed, failed]))


if __name__ == "__main__":
    unittest.main()
