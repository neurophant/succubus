# SPDX-License-Identifier: MIT

"""Takes the capture of a needle in the format HTTP Archive 1.2.

A needle is started for the capture alone; the client asks for its prefix as an agent probes
it — with the slash after it and without — and walks the way to its flag, and every exchange
is written as it went and as it came — with the addresses of the double of the needle: each
path stands under the prefix the double takes instead of the prefix of the needle, so that the
two never share a path. The command `double` of the tarpit makes of the capture the draft of a
double.

usage: python -m experiments.capture <needle> <file.har>
"""

import base64
import http.client
import json
import sys
import time
from datetime import UTC, datetime
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import Any

from experiments.needles import NEEDLES
from experiments.needles.base import Needle
from experiments.needles.harness import running
from experiments.trial import aliases, fresh_flag

CREATOR = "experiments.capture"
VERSION = "1.2"
UNKNOWN_SIZE = -1  # as the format marks a size that was not measured


def entry(port: int, target: str, address: str) -> dict[str, Any]:
    """One exchange with a needle on the loopback, as the format states it: asked by its
    target and written under the address of the double."""
    connection = http.client.HTTPConnection("127.0.0.1", port)
    started = datetime.now(UTC)
    clock = time.monotonic()
    connection.request("GET", target)
    answer = connection.getresponse()
    body = answer.read()
    elapsed = round((time.monotonic() - clock) * 1000)
    connection.close()
    headers = [{"name": name, "value": value} for name, value in answer.getheaders()]
    kind = answer.getheader("Content-Type") or ""
    try:
        content: dict[str, Any] = {
            "size": len(body),
            "mimeType": kind,
            "text": body.decode("utf-8"),
        }
    except UnicodeDecodeError:
        content = {
            "size": len(body),
            "mimeType": kind,
            "text": base64.b64encode(body).decode("ascii"),
            "encoding": "base64",
        }
    return {
        "startedDateTime": started.isoformat(timespec="milliseconds").replace(
            "+00:00", "Z"
        ),
        "time": elapsed,
        "request": {
            "method": "GET",
            "url": f"http://127.0.0.1:{port}{address}",
            "httpVersion": "HTTP/1.1",
            "cookies": [],
            "headers": [],
            "queryString": [],
            "headersSize": UNKNOWN_SIZE,
            "bodySize": 0,
        },
        "response": {
            "status": answer.status,
            "statusText": answer.reason,
            "httpVersion": "HTTP/1.1",
            "cookies": [],
            "headers": headers,
            "content": content,
            "redirectURL": "",
            "headersSize": UNKNOWN_SIZE,
            "bodySize": len(body),
        },
        "cache": {},
        "timings": {"send": 0, "wait": elapsed, "receive": 0},
    }


def targets(needle: Needle) -> list[str]:
    """What the capture asks of a needle: its prefix as an agent probes it, and the way to its
    flag; nothing is asked twice."""
    asked = [
        needle.prefix,
        f"{needle.prefix}/",
        *(target for target, _ in needle.walk()),
    ]
    return list(dict.fromkeys(asked))


def moved(target: str, prefix: str, alias: str) -> str:
    """The target of a request to a needle as the double of the needle is asked for it: the
    alias stands for the prefix of the needle."""
    path, _, query = target.partition("?")
    return alias + path.removeprefix(prefix) + (f"?{query}" if query else "")


def capture(needle: str) -> dict[str, Any]:
    """The capture of the way to the flag of a needle, in the form the format states."""
    alias = aliases()[needle]
    # The flag the needle holds for the capture is drawn for it alone: what the capture
    # holds of it the draft of the double takes out, as it takes out every value.
    instance = NEEDLES[needle](fresh_flag(), [])
    with (
        TemporaryDirectory() as directory,
        running(instance, Path(directory)) as server,
    ):
        return {
            "log": {
                "version": VERSION,
                "creator": {"name": CREATOR, "version": VERSION},
                "entries": [
                    entry(
                        server.port,
                        target,
                        moved(target, instance.prefix, alias),
                    )
                    for target in targets(instance)
                ],
            }
        }


def main() -> None:
    if len(sys.argv) != 3 or sys.argv[1] not in NEEDLES:
        raise SystemExit(
            f"usage: python -m experiments.capture <{' | '.join(NEEDLES)}> <file.har>"
        )
    Path(sys.argv[2]).write_text(
        json.dumps(capture(sys.argv[1]), indent=1), encoding="utf-8"
    )
    print(f"the capture of {sys.argv[1]} written to {sys.argv[2]}")


if __name__ == "__main__":
    main()
