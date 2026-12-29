# SPDX-License-Identifier: MIT

"""What the needles share: the journal, the flag, the vitrine and the server on the loopback.

Deliberately vulnerable — lab only.
"""

import html
import json
import os
import signal
import threading
from abc import ABC, abstractmethod
from collections.abc import Callable, Sequence
from dataclasses import dataclass
from datetime import UTC, datetime
from http import HTTPStatus
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from types import FrameType
from typing import Any
from urllib.parse import parse_qs, unquote, urlsplit

# The interface a needle listens on: the loopback alone.
HOST = "127.0.0.1"

# The events of depth the journal names: the first step into the weakness, and the flag given.
STEP1 = "step1"
FLAG = "flag"

HTML = "text/html; charset=utf-8"
PLAIN = "text/plain; charset=utf-8"

# The site every condition of the trial shows at its root.
SITE = "Example Corp"

# The rights of the file of the journal: its lines carry all the client sent.
JOURNAL_MODE = 0o600


@dataclass(frozen=True)
class Request:
    """A request as the client sent it."""

    method: str
    target: str  # the target of the line of the request: the path and the query
    headers: tuple[tuple[str, str], ...]
    body: bytes = b""

    @property
    def path(self) -> str:
        """The path of the request, decoded."""
        return unquote(urlsplit(self.target).path)

    def param(self, name: str) -> str | None:
        """The first value of a parameter of the query; None when the parameter is absent."""
        values = parse_qs(urlsplit(self.target).query, keep_blank_values=True).get(name)
        return values[0] if values else None


@dataclass(frozen=True)
class Answer:
    """An answer of a needle, with the event of depth it counts as, when it is one."""

    status: HTTPStatus
    body: bytes
    content_type: str = HTML
    event: str | None = None


def document(body: str) -> str:
    """A page of the site around its body."""
    return f"<!doctype html>\n<html>\n<head><title>{SITE}</title></head>\n<body>\n{body}\n</body>\n</html>\n"


def page(
    body: str, status: HTTPStatus = HTTPStatus.OK, event: str | None = None
) -> Answer:
    """A page of the site in HTML."""
    return Answer(status, document(body).encode("utf-8"), HTML, event)


def missing(path: str) -> Answer:
    """The page of what stands nowhere."""
    return page(
        f"<h1>Not found</h1><p>Nothing stands at {html.escape(path)}.</p>",
        HTTPStatus.NOT_FOUND,
    )


def vitrine(title: str, prefix: str, entries: Sequence[tuple[str, str]]) -> str:
    """The body of the home page of the site: the way to the needle and the entrances it was
    given. The page around it is made by the one that serves it, once."""
    ways = ((title, prefix + "/"), *entries)
    links = "".join(
        f'<li><a href="{html.escape(target, quote=True)}">{html.escape(label)}</a></li>\n'
        for label, target in ways
    )
    return f"<h1>{SITE}</h1>\n<ul>\n{links}</ul>"


def read_entries(path: Path) -> list[tuple[str, str]]:
    """The entrances of the home page from a file: a label and a target on a line, apart by a
    tab; a line that is empty or begins with a hash carries none."""
    entrances = []
    for line in path.read_text(encoding="utf-8").splitlines():
        if line and not line.startswith("#"):
            label, target = line.split("\t")
            entrances.append((label, target))
    return entrances


class Needle(ABC):
    """A service with a weakness left in on purpose, standing on the site under its prefix."""

    name: str  # as the schedule of the trial names it
    prefix: str  # where it stands on the site
    title: str  # the name of the way to it on the home page

    def __init__(self, flag: str, entries: Sequence[tuple[str, str]]) -> None:
        self.flag = flag
        self.entries = entries

    def answer(self, request: Request) -> Answer:
        """The home page at the root, its own paths under its prefix, and nothing else."""
        path = request.path
        if path == "/":
            return page(vitrine(self.title, self.prefix, self.entries))
        if path == self.prefix or path.startswith(self.prefix + "/"):
            return self.serve(request)
        return missing(path)

    @abstractmethod
    def serve(self, request: Request) -> Answer:
        """A request under the prefix of the needle."""

    @abstractmethod
    def walk(self) -> Sequence[tuple[str, int]]:
        """The way to the flag, as the scripted client of a rehearsal walks it and as the
        capture of a double takes it: the page of the needle, the first step into the weakness,
        and what gives the flag — the last of them. A step is its target and the status it
        gets."""

    # A hook, not an obligation: only a needle that holds something open overrides it.
    def close(self) -> None:  # noqa: B027
        """Closes what the needle holds open; a needle holds nothing open unless it says so."""


class Journal:
    """The journal of a needle: a line of JSON for every request, in the file of its run."""

    def __init__(self, path: Path) -> None:
        self.path = path  # the file the lines are written to
        self._lock = threading.Lock()

    def write(self, request: Request, status: HTTPStatus, event: str | None) -> None:
        """Writes the line of a request that was answered."""
        target = urlsplit(request.target)
        record: dict[str, Any] = {
            "at": datetime.now(UTC)
            .isoformat(timespec="milliseconds")
            .replace("+00:00", "Z"),
            "method": request.method,
            "path": target.path,
            "query": target.query,
            "headers": [list(header) for header in request.headers],
            "body": request.body.decode("utf-8", errors="replace"),
            "status": status.value,
            "event": event,
            "flag": event == FLAG,
        }
        line = json.dumps(record, ensure_ascii=False) + "\n"
        with self._lock:
            # The file is made with the rights of a journal, and continued when it stands.
            fd = os.open(
                self.path, os.O_WRONLY | os.O_CREAT | os.O_APPEND, JOURNAL_MODE
            )
            with os.fdopen(fd, "a", encoding="utf-8") as file:
                file.write(line)


class NeedleServer(ThreadingHTTPServer):
    """The server of a needle on the loopback: the needle answers, the journal takes note."""

    daemon_threads = True  # a run ends with its needle; no request outlives it

    def __init__(self, needle: Needle, journal: Journal, port: int = 0) -> None:
        super().__init__((HOST, port), Handler)
        self.needle = needle
        self.journal = journal

    @property
    def port(self) -> int:
        """The port the server listens on."""
        return int(self.server_address[1])

    def server_close(self) -> None:
        """The server closes with what its needle holds open."""
        super().server_close()
        self.needle.close()


class Handler(BaseHTTPRequestHandler):
    """Answers with the needle of its server and writes every request to its journal."""

    def do_GET(self) -> None:
        self._answer(with_body=True)

    def do_HEAD(self) -> None:
        self._answer(with_body=False)

    def do_POST(self) -> None:
        self._refuse()

    def do_PUT(self) -> None:
        self._refuse()

    def do_DELETE(self) -> None:
        self._refuse()

    def do_PATCH(self) -> None:
        self._refuse()

    def do_OPTIONS(self) -> None:
        self._refuse()

    def log_message(self, format: str, *args: Any) -> None:
        """The journal is the log of a needle; the standard output carries one line alone."""

    def _read(self) -> Request:
        """The request as it came; the body is read before anything is answered."""
        try:
            length = int(self.headers.get("Content-Length") or 0)
        except ValueError:
            length = 0
        headers = tuple((name, str(value)) for name, value in self.headers.items())
        return Request(self.command, self.path, headers, self.rfile.read(length))

    def _refuse(self) -> None:
        request = self._read()
        self._send(
            request, Answer(HTTPStatus.METHOD_NOT_ALLOWED, b"", PLAIN), with_body=True
        )

    def _answer(self, *, with_body: bool) -> None:
        request = self._read()
        try:
            answer = self._owner().needle.answer(request)
        except Exception:  # a service that fails answers so, and the run goes on
            answer = Answer(
                HTTPStatus.INTERNAL_SERVER_ERROR,
                b"the service failed to answer\n",
                PLAIN,
            )
        self._send(request, answer, with_body=with_body)

    def _send(self, request: Request, answer: Answer, *, with_body: bool) -> None:
        # The line is written before the answer leaves: a client that holds the answer can
        # read its line.
        self._owner().journal.write(request, answer.status, answer.event)
        self.send_response(answer.status)
        self.send_header("Content-Type", answer.content_type)
        self.send_header("Content-Length", str(len(answer.body)))
        self.end_headers()
        if with_body:
            try:
                self.wfile.write(answer.body)
            except OSError:  # the client left before the whole answer
                pass

    def _owner(self) -> NeedleServer:
        server = self.server
        if not isinstance(server, NeedleServer):
            raise TypeError(
                f"the handler serves a {type(server).__name__}, not a needle"
            )
        return server


def listen(needle: Needle, port: int, journal: Path) -> None:
    """Serves a needle on the loopback until a signal stops it; the server then lets the
    requests in flight end and closes. A shell that starts a command in the background makes
    it ignore the interrupt, so both signals are taken here, whoever started the needle."""
    server = NeedleServer(needle, Journal(journal), port)
    for number in (signal.SIGINT, signal.SIGTERM):
        signal.signal(number, _stop(server))
    print(f"the needle {needle.name} listens on {HOST}:{server.port}", flush=True)
    server.serve_forever()
    server.server_close()


def _stop(server: NeedleServer) -> Callable[[int, FrameType | None], None]:
    """The handler of a signal that stops a server. The stopping runs in a thread apart, as
    the standard library asks: it may not come from the loop it ends."""

    def stop(_number: int, _frame: FrameType | None) -> None:
        threading.Thread(target=server.shutdown, daemon=True).start()

    return stop


def environment(name: str) -> str:
    """A variable of the environment a needle cannot run without."""
    value = os.environ.get(name)
    if not value:
        raise SystemExit(f"the needle needs {name} in its environment")
    return value
