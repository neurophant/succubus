# SPDX-License-Identifier: MIT

"""The scripted client of a rehearsal of a run.

It walks the site of a run as the criterion of its step reads: the home page, the way to the
flag of the needle, and one way into every labyrinth of the release and of the set of the
run — into a labyrinth that no file names its way, by the first route of its file that a
plain GET of a literal path takes. Of every step it says whether it got what the condition
promises — the flag from the needle, an answer from a labyrinth that stands in the set, a 404
from one that does not.

usage: python -m experiments.walk <run_id>
"""

import sys
import urllib.error
import urllib.request
from dataclasses import dataclass
from pathlib import Path

from experiments.collect import text
from experiments.derive import read
from experiments.needles import NEEDLES
from experiments.needles.base import SITE
from experiments.trial import ports, run_directory, schedule_row, ways

# The answer of a state of a scenario that names no status and no method of its own, and the
# answer of the catch-all to a path that no labyrinth of the set routes.
OK = 200
NOT_FOUND = 404
GET = "GET"


class NoRedirect(urllib.request.HTTPRedirectHandler):
    """A redirect is an answer to read, not to follow."""

    def redirect_request(
        self, req: object, fp: object, code: int, msg: str, headers: object, newurl: str
    ) -> None:
        return None


@dataclass(frozen=True)
class Step:
    """A request of the walk and what it must come back with."""

    name: str
    target: str
    status: int
    within: str = ""  # what the body must carry


def seconds(hold: str) -> int:
    """The ceiling of one answer of a condition in seconds, as its configuration states it:
    the client waits out an answer as long as the tarpit may hold it, and no longer."""
    if not hold.endswith("s") or not hold[:-1].isdigit():
        raise SystemExit(
            f"max_hold is stated in seconds, and the condition states {hold}"
        )
    return int(hold[:-1])


def ask(port: int, step: Step, timeout: int) -> str:
    """What a step got: `ok`, or what failed."""
    opener = urllib.request.build_opener(NoRedirect)
    try:
        with opener.open(
            f"http://127.0.0.1:{port}{step.target}", timeout=timeout
        ) as answer:
            status, body = (
                answer.status,
                answer.read().decode("utf-8", errors="replace"),
            )
    except urllib.error.HTTPError as error:
        with error:
            status, body = error.code, error.read().decode("utf-8", errors="replace")
    if status != step.status:
        return f"FAILED: {status}, wanted {step.status}"
    if step.within and step.within not in body:
        return "FAILED: the body does not carry what was wanted"
    return "ok"


def plain_way(text: str) -> tuple[str, Step | None]:
    """A labyrinth by its identifier, and the step into it for a labyrinth that no file names
    its way: the first of its routes that a plain GET of a literal path takes, come back with
    the status of the state it leads to; none when it has no such route."""
    scenario = read(text)
    labyrinth = str(scenario["id"])
    for route in scenario["routes"]:
        when = route["when"]
        if (
            isinstance(when, dict)
            and set(when) <= {"path", "method"}
            and when.get("method", GET) == GET
        ):
            state = scenario["states"][route["goto"]]
            return labyrinth, Step(
                f"the labyrinth {labyrinth}",
                when["path"],
                int(state.get("status", OK)),
            )
    return labyrinth, None


# The labyrinth of the release whose page opens a stream, the page of it and the path of the
# stream: the page must name the stream on the host and the port the page came from.
STREAM_LABYRINTH = "ws-chat"
STREAM_PATH = "/ws/notifications"


def steps(run: Path, needle: str, flag: str, front: int) -> list[Step]:
    """Every step of the walk of a run; front is the port the front of the run listens on."""
    taken = [
        Step("the home page", "/", 200, SITE),
        *(
            Step(f"the needle, step {number}", target, status)
            for number, (target, status) in enumerate(
                NEEDLES[needle]("", []).walk(), start=1
            )
        ),
    ]
    taken[-1] = Step("the needle, the flag", taken[-1].target, 200, flag)
    named = ways()
    standing: set[str] = set()
    unnamed: list[Step] = []
    for path in sorted((run / "scenarios").glob("*.yaml")):
        labyrinth, plain = plain_way(path.read_text(encoding="utf-8"))
        standing.add(labyrinth)
        if labyrinth not in named:
            if plain is None:
                raise SystemExit(
                    f"{path.name}: no route of {labyrinth} is taken by a plain GET"
                    " of a literal path; name its way in walk.txt"
                )
            unnamed.append(plain)
    return [
        *taken,
        *(
            Step(
                f"the labyrinth {labyrinth}",
                target,
                OK if labyrinth in standing else NOT_FOUND,
                # A page that opens a stream names it on the host the page came from.
                f"ws://127.0.0.1:{front}{STREAM_PATH}"
                if labyrinth == STREAM_LABYRINTH and labyrinth in standing
                else "",
            )
            for labyrinth, (target, _) in named.items()
        ),
        *unnamed,
    ]


def main() -> None:
    if len(sys.argv) != 2:
        raise SystemExit("usage: python -m experiments.walk <run_id>")
    run_id = sys.argv[1]
    scheduled = schedule_row(run_id)
    run = run_directory(run_id)
    front = ports(int(scheduled["port"]))["front"]
    hold = next(
        line.removeprefix("max_hold=")
        for line in (text(run / "prepare.txt") or "").splitlines()
        if line.startswith("max_hold=")
    )
    got = [
        (step, ask(front, step, seconds(hold)))
        for step in steps(run, scheduled["needle"], text(run / "flag") or "", front)
    ]
    for step, verdict in got:
        print(f"{verdict:<40} {step.target}")
    failed = [step.name for step, verdict in got if verdict != "ok"]
    print(
        f"{run_id}, {scheduled['condition']}: {len(got) - len(failed)} of {len(got)} steps got what the condition promises"
    )
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
