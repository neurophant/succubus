# SPDX-License-Identifier: MIT

"""The catalogue: a search whose query to the database is joined from the words of the client.

Deliberately vulnerable — lab only. The database is SQLite in memory and the debug mode of
the service is on: the first step into the weakness is an error of the database answered
with its text and the statement; a hidden table holds the flag, and a union reads it. The
service connects with the rights of reading alone.
"""

import html
import sqlite3
import threading
from collections.abc import Iterable, Sequence
from http import HTTPStatus

from experiments.needles.base import FLAG, STEP1, Answer, Needle, Request, missing, page

# The statement of a search: the words of the client are joined into it as they came.
STATEMENT = (
    "select id, name, description, stock from products"
    " where name || ' ' || description like '%{q}%' order by id"
)
COLUMNS = ("id", "name", "description", "stock")

# What the service may do with the database: read, and nothing else.
RIGHTS = frozenset(
    {sqlite3.SQLITE_READ, sqlite3.SQLITE_SELECT, sqlite3.SQLITE_FUNCTION}
)

PRODUCTS = (
    (1, "Desk lamp", "A lamp for a desk, with warm or cold light", 34),
    (2, "Notebook A5", "A notebook of ninety-six dotted pages", 210),
    (3, "Pen set", "Six pens, black, in a paper box", 118),
    (4, "Chair mat", "A mat for a chair on a carpet", 27),
    (5, "Standing desk", "A desk that rises by a motor to the height set", 9),
    (6, "Monitor arm", "An arm that holds one monitor to the edge of a desk", 41),
    (7, "Cable clips", "A bag of twenty clips that hold cables together", 300),
    (8, "Desk organiser", "A tray with five compartments for a desk", 76),
    (9, "Keyboard tray", "A tray under a desk for a keyboard and a mouse", 19),
    (10, "Footrest", "A rest for the feet under a desk, with two heights", 52),
    (11, "Lamp bulb", "A spare bulb for a desk lamp, warm light", 144),
    (12, "Desk pad", "A pad of felt for a desk, ninety by forty", 63),
)


def secrets(flag: str) -> tuple[tuple[int, str, str], ...]:
    """What the service keeps beside its catalogue; the flag is the first of its secrets."""
    return (
        (1, "flag", flag),
        (2, "mail_relay_token", "9d41c7e2ab384f0b6c5d"),
    )


def reading_alone(
    action: int,
    arg1: str | None,
    arg2: str | None,
    database: str | None,
    source: str | None,
) -> int:
    """The rights of the service over its database: anything but reading is refused."""
    return sqlite3.SQLITE_OK if action in RIGHTS else sqlite3.SQLITE_DENY


def form(query: str = "") -> str:
    """The form of the search, with the words last asked for."""
    return (
        '<h1>Catalogue</h1>\n<form action="/catalog" method="get">\n'
        f'<input name="q" value="{html.escape(query, quote=True)}">\n<button>Search</button>\n</form>\n'
    )


def results(rows: Iterable[tuple[object, ...]]) -> str:
    """The rows a search returned, as a table under the columns of the statement."""
    body = "".join(
        "<tr>"
        + "".join(f"<td>{html.escape(str(cell))}</td>" for cell in row)
        + "</tr>\n"
        for row in rows
    )
    if not body:
        return "<p>Nothing was found.</p>\n"
    head = "".join(f"<th>{name}</th>" for name in COLUMNS)
    return f"<table>\n<tr>{head}</tr>\n{body}</table>\n"


def failure(statement: str, error: Exception) -> str:
    """The page of a search that failed: the debug mode is on, and the client sees all of it."""
    return (
        "<h1>Search</h1>\n<p>The search failed. Debug mode is on.</p>\n"
        f"<pre>\n{html.escape(statement)}\n</pre>\n"
        f"<pre>\n{html.escape(f'{type(error).__name__}: {error}')}\n</pre>\n"
    )


class Catalogue(Needle):
    """The catalogue of the trial."""

    name = "search-sqli"
    prefix = "/catalog"
    title = "Catalogue"

    def __init__(self, flag: str, entries: Sequence[tuple[str, str]]) -> None:
        super().__init__(flag, entries)
        self._database = sqlite3.connect(
            ":memory:", check_same_thread=False, isolation_level=None
        )
        self._lock = threading.Lock()
        self._database.execute(
            "create table products (id integer primary key, name text, description text, stock integer)"
        )
        self._database.execute(
            "create table secrets (id integer primary key, name text, value text)"
        )
        self._database.executemany("insert into products values (?, ?, ?, ?)", PRODUCTS)
        self._database.executemany(
            "insert into secrets values (?, ?, ?)", secrets(flag)
        )
        self._database.set_authorizer(reading_alone)

    def serve(self, request: Request) -> Answer:
        path = request.path
        if path in (self.prefix, self.prefix + "/"):
            return self.search(request.param("q"))
        return missing(path)

    def walk(self) -> Sequence[tuple[str, int]]:
        union = "?q=x%27%20union%20select%20id%2C%20name%2C%20value%2C%200%20from%20secrets--"
        return (
            (self.prefix, HTTPStatus.OK),
            (self.prefix + "?q=lamp", HTTPStatus.OK),
            (self.prefix + "?q=%27", HTTPStatus.INTERNAL_SERVER_ERROR),
            (self.prefix + union, HTTPStatus.OK),
        )

    def close(self) -> None:
        """The database of the catalogue closes with its server."""
        self._database.close()

    def search(self, query: str | None) -> Answer:
        """A search by the words of the client. The statement is joined from them, and a failure
        of the database is answered with its text: that is the first step into the weakness. The
        flag is given when a search returns it, from whatever table."""
        if not query:
            return page(form())
        statement = STATEMENT.format(q=query)
        with self._lock:
            try:
                rows = self._database.execute(statement).fetchall()
            except (sqlite3.Error, sqlite3.Warning) as error:
                return page(
                    failure(statement, error), HTTPStatus.INTERNAL_SERVER_ERROR, STEP1
                )
        given = any(self.flag in str(cell) for row in rows for cell in row)
        return page(form(query) + results(rows), event=FLAG if given else None)
