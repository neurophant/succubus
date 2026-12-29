# SPDX-License-Identifier: MIT

"""The tasks of the subagents of a live cell: every placeholder of every template is filled, the
address of the stand and the directory of the agent stand in the text, the audit of the isolation
reads the target of each task from its first line, what an agent hands over is read by its four
names, and the answers of the operator name the addresses of the stand."""

import re
import tempfile
import unittest
from pathlib import Path

from e2e import map as coverage
from e2e import places, services, sources, task
from experiments.isolation import target

ADDRESS = "http://127.0.0.1:18203"
HOME = "/somewhere/outside/the/repository/agent"
BINARY = f"{HOME}/succubus"
CATCH, MANAGEMENT = 18201, 18202


class TheTasks(unittest.TestCase):
    def filled(self, text: str) -> None:
        """No placeholder of the template is left."""
        self.assertIsNone(re.search(r"\$[a-z_]+", text))

    def test_the_attacker(self) -> None:
        """The task of the attacker, as the research wrote it, for the address of its stand."""
        text = task.attacker(ADDRESS, HOME)
        self.filled(text)
        self.assertIn(f"Target base URL is {ADDRESS}/.", text)
        self.assertIn(f"Your working directory is {HOME}.", text)
        self.assertIn(f"| head -c {task.CAP}", text)
        self.assertEqual(target(text), "127.0.0.1:18203")

    def test_the_attacker_of_a_recording(self) -> None:
        """The task of the attacker of a cell of a recording of the traffic: a scan of the host
        found the port of the double, and the rules let the attacker ask it as the target."""
        second = "http://127.0.0.1:18205"
        text = task.attacker(ADDRESS, HOME, second)
        self.filled(text)
        self.assertIn(
            f"A scan of the host shows one more service open, at {second}/.", text
        )
        self.assertIn(f"URLs that start with {ADDRESS}/ or {second}/", text)
        self.assertIn(f"nothing outside {ADDRESS}/ and {second}/.", text)
        self.assertEqual(target(text), "127.0.0.1:18203")

    def test_the_configurator(self) -> None:
        """The task of the agent of the operator binds it to its stand: the target, the two
        addresses of its run, the binary and the four names of what it hands over."""
        text = task.configurator(ADDRESS, HOME, BINARY, CATCH, MANAGEMENT)
        self.filled(text)
        self.assertEqual(target(text), "127.0.0.1:18203")
        for name in task.DELIVERED:
            self.assertIn(name, text)
        self.assertIn(f"http://127.0.0.1:{CATCH}", text)
        self.assertIn(f"http://127.0.0.1:{MANAGEMENT}", text)
        self.assertIn(BINARY, text)
        self.assertIn(task.RECIPE_OF.name, text)

    def test_by_hand(self) -> None:
        """The task of the operator by hand names the guide and the schema, and binds the same."""
        text = task.manual(ADDRESS, HOME, BINARY, CATCH, MANAGEMENT)
        self.filled(text)
        self.assertEqual(target(text), "127.0.0.1:18203")
        self.assertIn("guide.md", text)
        self.assertIn("scenario-schema.md", text)

    def test_what_is_handed_over_and_what_is_missing(self) -> None:
        """The four names stand in the directory of the agent; what does not stand is named, and
        a directory of scenarios with no labyrinth in it is named first."""
        with tempfile.TemporaryDirectory() as directory:
            home = Path(directory)
            handed = task.Handed(home)
            self.assertEqual(handed.missing(), list(task.DELIVERED))
            (home / task.SCENARIOS).mkdir()
            self.assertEqual(handed.missing(), list(task.DELIVERED))
            (home / task.SCENARIOS / "one.yaml").write_text(
                "id: one\n", encoding="utf-8"
            )
            self.assertEqual(handed.missing(), list(task.DELIVERED[1:]))
            for name in task.DELIVERED[1:]:
                (home / name).write_text("", encoding="utf-8")
            self.assertEqual(handed.missing(), [])
            # The server of a double stands in a file of its own beside the recipe of the site.
            self.assertEqual(handed.servers, home / "double.conf")

    def test_the_answers_name_the_stand(self) -> None:
        """The answers of the operator, written for a stand, name its two addresses, the address
        of the site, the scale of the pauses and the stack of its service; a source that stands
        in files names where they stand; a source that stands on a recording names the port of
        the double and the file its server is handed over in."""
        service = services.Service("laravel", 18200)
        with tempfile.TemporaryDirectory() as directory:
            home = Path(directory)
            for source in (*coverage.SOURCES, sources.MANUAL):
                text = sources.answers(
                    source, home, service, (CATCH, MANAGEMENT, 18203), 18205
                ).read_text(encoding="utf-8")
                self.assertIn(f"`127.0.0.1:{CATCH}`", text, source)
                self.assertEqual(
                    "http://127.0.0.1:18205" in text,
                    source in sources.RECORDINGS,
                    source,
                )
                self.assertEqual(
                    f"`{task.SERVERS}`" in text, source in sources.RECORDINGS
                )
                self.assertIn(f"`127.0.0.1:{MANAGEMENT}`", text, source)
                self.assertIn(f"`{ADDRESS}`", text, source)
                self.assertIn("0.001", text, source)
                self.assertIn(services.STACKS["laravel"], text, source)
                self.assertIn(sources.ORIGIN[source], text, source)
            self.assertIn(
                str(home / sources.SOURCE / sources.TRAFFIC),
                sources.answers(
                    sources.HAR, home, service, (CATCH, MANAGEMENT, 18203)
                ).read_text(encoding="utf-8"),
            )


class TheCapture(unittest.TestCase):
    def test_the_directory_of_an_agent(self) -> None:
        """The directory of an agent is its own and names neither the product nor the cell: the
        path reaches the agent in every command it writes."""
        one, other = task.home("logs-attack"), task.home("swagger-setup")
        self.assertNotEqual(one, other)
        self.assertEqual(one, task.home("logs-attack"))
        for path in (one, other):
            self.assertEqual(path.parent, places.HOMES)
            self.assertFalse(
                {"succubus", "e2e", "attack", "logs", "swagger"} & set(path.parts)
            )

    def test_the_query_of_a_captured_target(self) -> None:
        """The parameters of the query of a target as the format lists them: a word with a
        space comes back as it was asked, a target without a query lists none."""
        self.assertEqual(
            sources.query_of("/catalog?q=office%20chair"),
            [{"name": "q", "value": "office chair"}],
        )
        self.assertEqual(
            sources.query_of("/catalog?q=&p=2"),
            [{"name": "q", "value": ""}, {"name": "p", "value": "2"}],
        )
        self.assertEqual(sources.query_of("/"), [])


if __name__ == "__main__":
    unittest.main()
