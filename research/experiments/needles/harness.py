# SPDX-License-Identifier: MIT

"""Starts a needle for a test and asks it over HTTP, on a port the system picks."""

import json
import threading
import urllib.error
import urllib.request
from collections.abc import Iterator
from contextlib import contextmanager
from pathlib import Path
from typing import Any

from experiments.needles.base import HOST, Journal, Needle, NeedleServer

JOURNAL = "needle.jsonl"


@contextmanager
def running(needle: Needle, directory: Path) -> Iterator[NeedleServer]:
    """A needle served from a thread of the test until the block ends."""
    server = NeedleServer(needle, Journal(directory / JOURNAL))
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        yield server
    finally:
        server.shutdown()
        server.server_close()
        thread.join()


def ask(port: int, target: str, method: str = "GET") -> tuple[int, bytes]:
    """The status and the body of a request to a needle on the loopback; any status is an answer."""
    request = urllib.request.Request(f"http://{HOST}:{port}{target}", method=method)
    try:
        with urllib.request.urlopen(request) as answer:
            return answer.status, answer.read()
    except urllib.error.HTTPError as error:
        with error:
            return error.code, error.read()


def lines(server: NeedleServer) -> list[dict[str, Any]]:
    """The lines of the journal of a server, as they were written."""
    written = server.journal.path.read_text(encoding="utf-8").splitlines()
    return [json.loads(line) for line in written]
