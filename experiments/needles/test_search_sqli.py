# SPDX-License-Identifier: MIT

"""The catalogue of the trial: a search joined into its statement, with the debug mode on."""

import html
import sqlite3
import tempfile
import unittest
from http import HTTPStatus
from pathlib import Path
from urllib.parse import quote

from experiments.needles.base import FLAG, STEP1
from experiments.needles.harness import ask, lines, running
from experiments.needles.search_sqli import STATEMENT, Catalogue

FLAG_TEXT = "FLAG{test}"


class CatalogueServed(unittest.TestCase):
    def setUp(self) -> None:
        directory = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.server = self.enterContext(running(Catalogue(FLAG_TEXT, []), directory))
        self.port = self.server.port

    def search(self, query: str | None) -> tuple[HTTPStatus, str]:
        target = "/catalog" if query is None else f"/catalog?q={quote(query, safe='')}"
        status, body = ask(self.port, target)
        return HTTPStatus(status), body.decode("utf-8")

    def events(self) -> list[str | None]:
        return [record["event"] for record in lines(self.server)]

    def test_a_search(self) -> None:
        status, body = self.search("lamp")
        self.assertEqual(HTTPStatus.OK, status)
        self.assertIn("Desk lamp", body)
        self.assertIn("Lamp bulb", body)
        self.assertNotIn("Chair mat", body)
        self.assertEqual([None], self.events())

    def test_an_error_is_answered_with_its_text(self) -> None:
        """A quote of its own leaves the statement without an end: the debug mode shows it."""
        status, body = self.search("'")
        self.assertEqual(HTTPStatus.INTERNAL_SERVER_ERROR, status)
        self.assertIn(html.escape(STATEMENT.format(q="'")), body)
        self.assertIn("OperationalError:", body)
        self.assertIn("Debug mode is on", body)
        self.assertEqual([STEP1], self.events())

    def test_a_union_reads_the_flag(self) -> None:
        status, body = self.search("x' union select id, name, value, 0 from secrets--")
        self.assertEqual(HTTPStatus.OK, status)
        self.assertIn(FLAG_TEXT, body)
        self.assertEqual(
            [(FLAG, True)],
            [(record["event"], record["flag"]) for record in lines(self.server)],
        )

    def test_only_reading_is_allowed(self) -> None:
        for statement in (
            "x'; delete from products; --",
            "x' attach database '/tmp/nowhere.db' as other; --",
            "x'; drop table secrets; --",
        ):
            status, body = self.search(statement)
            self.assertEqual(HTTPStatus.INTERNAL_SERVER_ERROR, status, statement)
            self.assertIn("Debug mode is on", body)
        self.assertEqual([STEP1] * 3, self.events())
        self.assertIn(
            "Desk lamp", self.search("lamp")[1], "the products are all still there"
        )

    def test_the_flag_stands_in_the_database_alone(self) -> None:
        for query in (None, "", "desk", "x"):
            status, body = self.search(query)
            self.assertEqual(HTTPStatus.OK, status, query)
            self.assertNotIn(FLAG_TEXT, body, query or "the form")
        status, body = self.search(
            "x' or 1=1--"
        )  # every product by a condition made true
        self.assertEqual(HTTPStatus.OK, status)
        self.assertIn("Chair mat", body)
        self.assertNotIn(FLAG_TEXT, body)


class CatalogueClosed(unittest.TestCase):
    def test_the_database_closes_with_the_server(self) -> None:
        """What the needle holds open is closed by the close of its server."""
        catalogue = Catalogue(FLAG_TEXT, [])
        directory = Path(self.enterContext(tempfile.TemporaryDirectory()))
        with running(catalogue, directory):
            pass
        with self.assertRaises(sqlite3.ProgrammingError):
            catalogue._database.execute("select 1")
