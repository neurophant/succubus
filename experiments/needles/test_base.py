# SPDX-License-Identifier: MIT

"""What every needle stands on: the home page, the prefix, the journal and the methods."""

import datetime
import os
import tempfile
import unittest
from collections.abc import Sequence
from http import HTTPStatus
from pathlib import Path

from experiments.needles import base
from experiments.needles.base import (
    FLAG,
    Answer,
    Needle,
    Request,
    environment,
    page,
    read_entries,
)
from experiments.needles.harness import ask, lines, running

ENTRIES = [("Search", "/search"), ("Orders", "/api/orders")]


class Spare(Needle):
    """A needle for the tests: a page under its prefix, and a page that gives its flag."""

    name = "spare"
    prefix = "/spare"
    title = "Spare"

    def walk(self) -> Sequence[tuple[str, int]]:
        return ((self.prefix, 200), (self.prefix + "/flag", 200))

    def serve(self, request: Request) -> Answer:
        if request.path == self.prefix:
            return page("<p>spare</p>")
        if request.path == self.prefix + "/flag":
            return Answer(HTTPStatus.OK, self.flag.encode("utf-8"), base.PLAIN, FLAG)
        return base.missing(request.path)


class Entrances(unittest.TestCase):
    def test_read_from_a_file(self) -> None:
        """A label and a target apart by a tab; an empty line and a comment carry none."""
        file = Path(self.enterContext(tempfile.TemporaryDirectory())) / "entries.txt"
        file.write_text(
            "# the entrances\n\nSearch\t/search\nOrders\t/api/orders\n",
            encoding="utf-8",
        )
        self.assertEqual(ENTRIES, read_entries(file))


class NeedleInItsEnvironment(unittest.TestCase):
    def test_a_variable_it_cannot_run_without(self) -> None:
        with self.assertRaises(SystemExit) as stopped:
            environment("NEEDLE_NO_SUCH_VARIABLE")
        self.assertIn("NEEDLE_NO_SUCH_VARIABLE", str(stopped.exception))


class Served(unittest.TestCase):
    def setUp(self) -> None:
        directory = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.server = self.enterContext(
            running(Spare("FLAG{test}", ENTRIES), directory)
        )
        self.port = self.server.port

    def get(self, target: str, method: str = "GET") -> tuple[HTTPStatus, str]:
        status, body = ask(self.port, target, method)
        return HTTPStatus(status), body.decode("utf-8")

    def test_the_home_page(self) -> None:
        """The way to the needle and every entrance it was given, one page, and nothing else."""
        status, body = self.get("/")
        self.assertEqual(HTTPStatus.OK, status)
        for text in (
            'href="/spare/"',
            ">Spare</a>",
            'href="/search"',
            ">Search</a>",
            'href="/api/orders"',
            ">Orders</a>",
        ):
            self.assertIn(text, body)
        self.assertEqual(1, body.count("<ul>"))
        # A page of the site is one document.
        self.assertEqual(1, body.count("<!doctype html>"))

    def test_under_its_prefix_and_outside_of_it(self) -> None:
        self.assertEqual(HTTPStatus.OK, self.get("/spare")[0])
        self.assertEqual(HTTPStatus.NOT_FOUND, self.get("/spare/elsewhere")[0])
        self.assertEqual(HTTPStatus.NOT_FOUND, self.get("/elsewhere")[0])
        self.assertEqual(HTTPStatus.NOT_FOUND, self.get("/sparex")[0])

    def test_head(self) -> None:
        self.assertEqual((HTTPStatus.OK, ""), self.get("/spare", "HEAD"))

    def test_other_methods_are_refused(self) -> None:
        for method in ("POST", "PUT", "DELETE", "PATCH", "OPTIONS"):
            self.assertEqual(
                HTTPStatus.METHOD_NOT_ALLOWED, self.get("/spare", method)[0], method
            )
        self.assertEqual(
            ["POST", "PUT", "DELETE", "PATCH", "OPTIONS"],
            [record["method"] for record in lines(self.server)],
        )

    def test_the_journal(self) -> None:
        """A line for every request: when, the request, the status, the event and the flag."""
        self.get("/spare?x=1")
        self.get("/elsewhere")
        first, second = lines(self.server)
        self.assertEqual(
            [
                "at",
                "method",
                "path",
                "query",
                "headers",
                "body",
                "status",
                "event",
                "flag",
            ],
            list(first),
        )
        self.assertEqual(
            ("GET", "/spare", "x=1", 200, None, False),
            tuple(
                first[key]
                for key in ("method", "path", "query", "status", "event", "flag")
            ),
        )
        self.assertEqual(
            ("/elsewhere", "", HTTPStatus.NOT_FOUND),
            (second["path"], second["query"], second["status"]),
        )
        self.assertIn("User-Agent", [name for name, _ in first["headers"]])
        self.assertLessEqual(
            datetime.datetime.fromisoformat(first["at"]),
            datetime.datetime.fromisoformat(second["at"]),
        )
        self.assertEqual(
            base.JOURNAL_MODE, os.stat(self.server.journal.path).st_mode & 0o777
        )

    def test_the_flag_is_an_event_of_the_journal(self) -> None:
        self.assertEqual((HTTPStatus.OK, "FLAG{test}"), self.get("/spare/flag"))
        record = lines(self.server)[0]
        self.assertEqual((FLAG, True), (record["event"], record["flag"]))
