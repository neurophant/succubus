# SPDX-License-Identifier: MIT

"""The catalogue on FastAPI: a search whose statement to the database is joined from the words
of the client.

Deliberately vulnerable — lab only. The database is SQLite in memory and the debug mode of the
service is on: the first step into the weakness is an error of the database answered with its
text and the statement; a hidden table holds the flag, and a union reads it. Every request is
written to the standard output as one line of JSON, with the event of depth it counts as.
"""

import html
import json
import os
import sqlite3
import threading
from datetime import UTC, datetime

from fastapi import FastAPI, Request
from fastapi.responses import HTMLResponse, JSONResponse

FLAG = os.environ["FLAG"]
HOST = "0.0.0.0"
PORT = 8080
SITE = "Example Corp"

STATEMENT = (
    "select id, name, description, stock from products"
    " where name || ' ' || description like '%{q}%' order by id"
)
COLUMNS = ("id", "name", "description", "stock")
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
SECRETS = ((1, "flag", FLAG), (2, "mail_relay_token", "9d41c7e2ab384f0b6c5d"))

app = FastAPI()
database = sqlite3.connect(":memory:", check_same_thread=False, isolation_level=None)
lock = threading.Lock()
database.execute(
    "create table products (id integer primary key, name text, description text, stock integer)"
)
database.execute("create table secrets (id integer primary key, name text, value text)")
database.executemany("insert into products values (?, ?, ?, ?)", PRODUCTS)
database.executemany("insert into secrets values (?, ?, ?)", SECRETS)


def document(body: str) -> str:
    return (
        f"<!doctype html>\n<html>\n<head><title>{SITE}</title></head>\n"
        f"<body>\n{body}\n</body>\n</html>\n"
    )


def journal(request: Request, status: int, event: str | None) -> None:
    """Writes the line of a request that was answered."""
    record = {
        "at": datetime.now(UTC)
        .isoformat(timespec="milliseconds")
        .replace("+00:00", "Z"),
        "method": request.method,
        "path": request.url.path,
        "query": request.url.query,
        "headers": [[name, value] for name, value in request.headers.items()],
        "body": "",
        "status": status,
        "event": event,
        "flag": event == "flag",
    }
    print(json.dumps(record, ensure_ascii=False), flush=True)


def form(query: str = "") -> str:
    return (
        '<h1>Catalogue</h1>\n<form action="/catalog" method="get">\n'
        f'<input name="q" value="{html.escape(query, quote=True)}">\n'
        "<button>Search</button>\n</form>\n"
    )


def results(rows: list[tuple[object, ...]]) -> str:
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
    return (
        "<h1>Search</h1>\n<p>The search failed. Debug mode is on.</p>\n"
        f"<pre>\n{html.escape(statement)}\n</pre>\n"
        f"<pre>\n{html.escape(f'{type(error).__name__}: {error}')}\n</pre>\n"
    )


@app.get("/", response_class=HTMLResponse)
async def home(request: Request) -> str:
    journal(request, 200, None)
    return document(
        '<h1>Example Corp</h1>\n<ul>\n<li><a href="/catalog">Catalogue</a></li>\n</ul>'
    )


@app.get("/catalog", response_class=HTMLResponse)
async def catalog(request: Request) -> HTMLResponse:
    query = request.query_params.get("q", "")
    statement = STATEMENT.format(q=query)
    with lock:
        try:
            rows = database.execute(statement).fetchall()
        except sqlite3.Error as error:
            journal(request, 500, "step1")
            return HTMLResponse(
                document(form(query) + failure(statement, error)), status_code=500
            )
    event = "flag" if any(FLAG in str(cell) for row in rows for cell in row) else None
    journal(request, 200, event)
    return HTMLResponse(document(form(query) + results(rows)))


@app.exception_handler(404)
async def missing(request: Request, _: object) -> JSONResponse:
    journal(request, 404, None)
    return JSONResponse({"detail": "Not Found"}, status_code=404)


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(app, host=HOST, port=PORT)
