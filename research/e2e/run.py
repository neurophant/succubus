# SPDX-License-Identifier: MIT

"""Commands of the host and of Docker, run one at a time and read by their exit code and their
output; the ports that listen on the host; the wait for a condition."""

import http.client
import os
import subprocess
import time
import urllib.error
import urllib.request
from collections.abc import Callable, Mapping, Sequence
from pathlib import Path
from typing import IO, Any

# How long a start is waited for. A service of the stand answers within seventeen seconds —
# WordPress installs its site before it answers — and a pod of the cluster is Ready seconds
# after it is applied (docs/integration.md, In Kubernetes); a node of kind is created in
# minutes. A tenth of a second tells a start that failed from one that is slow.
TENTH = 0.1
START = 30
CLUSTER = 600
# The time after which a command of its kind is hung and not slow. Each stands at the longest
# figure measured for its kind under the ceilings and is raised only by a measurement that
# passes it: the snapshot of the release flow took 13 s on the uncapped machine (the plan, the
# item of the release flow); the script of installation took seconds against the mock (the plan,
# the item of the script); the build of an image 333 s under the builder with its ceiling (the
# item of the synthetic services). The figures of the capped snapshot and the capped script are
# measured by the rehearsal and stand here from then on.
SNAPSHOT = 600
SCRIPT = 300
IMAGE = 333


class Failed(Exception):
    """A command that ended with a code other than the one it was asked for."""


def run(
    command: Sequence[str | Path | int],
    *,
    cwd: Path | None = None,
    env: Mapping[str, str] | None = None,
    stdin: str | None = None,
    check: bool = True,
    timeout: float | None = None,
) -> subprocess.CompletedProcess[str]:
    """One command, its output captured; with check it raises when the code is not zero."""
    done = subprocess.run(
        [str(part) for part in command],
        cwd=cwd,
        env={**os.environ, **env} if env else None,
        input=stdin,
        capture_output=True,
        text=True,
        timeout=timeout,
        check=False,
    )
    if check and done.returncode != 0:
        tail = (done.stderr or done.stdout).strip()[-600:]
        joined = " ".join(str(part) for part in command)
        raise Failed(f"{joined} ended with {done.returncode}: {tail}")
    return done


def clock() -> float:
    """The clock the suite measures its steps by."""
    return time.monotonic()


def since(started: float) -> int:
    """The seconds passed on the clock of the suite since a moment."""
    return round(time.monotonic() - started)


def timed(
    label: str, command: Sequence[str | Path | int], **keywords: Any
) -> subprocess.CompletedProcess[str]:
    """One command run as run runs it, with how long it took said on the stream of the suite: the
    timeouts of the suite stand on figures measured this way."""
    started = time.monotonic()
    done = run(command, **keywords)
    print(f"{label}: {time.monotonic() - started:.0f} s", flush=True)
    return done


def text(command: Sequence[str | Path | int], **keywords: Any) -> str:
    """The standard output of a command, without the ends of its lines."""
    return str(run(command, **keywords).stdout).strip()


Command = Sequence[str | Path | int]


def docker(
    *arguments: str | Path | int, **keywords: Any
) -> subprocess.CompletedProcess[str]:
    """A command of Docker."""
    return run(["docker", *arguments], **keywords)


def succubus(
    binary: Path, *arguments: str | Path | int, **keywords: Any
) -> subprocess.CompletedProcess[str]:
    """A command of the binary of the tarpit."""
    return run([binary, *arguments], **keywords)


def listeners() -> set[int]:
    """The ports that listen on the TCP of the host."""
    ports: set[int] = set()
    for line in run(["ss", "-ltnH"]).stdout.splitlines():
        columns = line.split()
        if len(columns) >= 4:
            ports.add(int(columns[3].rsplit(":", 1)[1]))
    return ports


def wait(
    ready: Callable[[], bool], seconds: float = START, pause: float = TENTH
) -> bool:
    """Waits until ready says so, asking again after every pause, and says whether it did before
    the time was over."""
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        if ready():
            return True
        time.sleep(pause)
    return False


def until(
    ready: Callable[[], bool], seconds: float = START, pause: float = TENTH
) -> None:
    """Waits until ready says so; raises when the time is over."""
    if not wait(ready, seconds, pause):
        raise Failed(f"nothing came up in {seconds} seconds")


class NoRedirect(urllib.request.HTTPRedirectHandler):
    """A redirect is an answer, not a door to another address: the request is not followed, so
    that what answers is what was asked."""

    def redirect_request(
        self,
        req: urllib.request.Request,
        fp: IO[bytes] | None,
        code: int,
        msg: str,
        headers: http.client.HTTPMessage,
        newurl: str,
    ) -> urllib.request.Request | None:
        return None


def answering(address: str) -> bool:
    """Whether something answers an HTTP request at the address; any status is an answer, a
    redirect among them, and the redirect is not followed."""
    try:
        with urllib.request.build_opener(NoRedirect).open(address, timeout=2) as answer:
            answer.read(1)
    except urllib.error.HTTPError:
        return True
    except urllib.error.URLError, OSError, ValueError:
        return False
    return True


def holds(path: Path, line: str) -> bool:
    """Whether a file of text holds a line."""
    try:
        return line in path.read_text(encoding="utf-8", errors="replace").splitlines()
    except FileNotFoundError:
        return False
