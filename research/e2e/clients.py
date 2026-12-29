# SPDX-License-Identifier: MIT

"""The scripted clients of a stand: the command of the check of the product through the front — a
line for the whole by its exit code and a line for every check of it — and the clients of the
mechanics the map names that the check does not read: the kinds of the documents by the
labyrinths that carry them, the walk of a service to its flag and the page of forty-four,
robots.txt, the journal, the raw reflection, and the tail of a recipe of the repository against
the output of routes. Each gives lines of a result: the mechanic, whether it held, and what was
measured."""

import json
import re
from collections.abc import Sequence
from dataclasses import dataclass
from pathlib import Path
from typing import Any

from ruamel.yaml import YAML

from e2e import map as coverage
from e2e import places, proxies, run, services, stand, ways
from e2e import set as standing

PASS = "pass"
FAIL = "fail"
WARN = "warn"
SKIP = "skip"
# The checks of the product whose lines tell of the documents of a labyrinth: its answers as
# promised and its bodies whole.
ANSWERS = "C2"
BODIES = "C3"
REFLECTING = "/search"
PAYLOAD = "q=reflected-%s-payload"
ROBOTS = "/robots.txt"
NOWHERE = "/nowhere"


@dataclass(frozen=True)
class Line:
    """One line of a result: the mechanic, whether it held, and what was measured."""

    mechanic: str
    ok: bool
    detail: str

    def __str__(self) -> str:
        return f"{'pass' if self.ok else 'FAIL'} {self.mechanic}: {self.detail}"


def counted(results: Sequence[str]) -> str:
    """The results of a check as a count: how many failed, warned and were skipped."""
    return f"{results.count(FAIL)} fail, {results.count(WARN)} warn, {results.count(SKIP)} skip"


def checked(
    tool: stand.Tool,
    *,
    target: str,
    management: str,
    scenarios: Path | None,
    config: Path,
    proxy_ip: str = "",
    touch: Sequence[str] = (),
) -> list[Line]:
    """The command of the check of the product through the front of a stand, deep and as one
    document of JSON: a line for the whole by its exit code, and a line for every check of it.
    The files of the stand go in as the tool of the channel reads them. Without a set — the
    second run of the check, on the address of a double — no set is named."""
    command: list[str | Path | int] = [
        *tool.words,
        "check",
        "--config",
        tool.read(config),
    ]
    if scenarios is not None:
        command += ["--scenarios", tool.read(scenarios)]
    command += ["--target", target, "--management", management, "--deep", "--json"]
    if proxy_ip:
        command += ["--proxy-ip", proxy_ip]
    for path in touch:
        command += ["--touch", path]
    done = run.run(command, check=False)
    document: list[dict[str, Any]] = json.loads(done.stdout)
    results = [str(item["result"]) for item in document]
    lines = [
        Line(
            "check", done.returncode == 0, f"exit {done.returncode}: {counted(results)}"
        )
    ]
    for item in document:
        fix = f" — {item['fix']}" if item["fix"] else ""
        result = str(item["result"])
        # A warning and a skip fail nothing, as the exit code of the command says; the mechanic
        # carries the result, and the fact says what stood behind it.
        named = f" ({result})" if result in (WARN, SKIP) else ""
        lines.append(
            Line(
                f"check {item['id']}{named}",
                result != FAIL,
                f"{result}: {item['fact']}{fix}",
            )
        )
    return lines


def kinds_in(node: Any, kinds: set[str]) -> None:
    """The kinds of the documents a labyrinth answers, read wherever its file names one."""
    if isinstance(node, dict):
        if "kind" in node and isinstance(node["kind"], str):
            kinds.add(str(node["kind"]))
        for value in node.values():
            kinds_in(value, kinds)
    elif isinstance(node, list):
        for value in node:
            kinds_in(value, kinds)


def kinds_of(scenarios: Path) -> dict[str, set[str]]:
    """The kinds of the documents a labyrinth answers, by its identifier: read from its file. A
    double stands out of the walk of the check — its documents are measured by its touch, not
    by the walk — and is left out."""
    found: dict[str, set[str]] = {}
    for file in sorted(scenarios.glob("*.yaml")):
        data = YAML(typ="safe", pure=True).load(file.read_text(encoding="utf-8"))
        if isinstance(data, dict) and data.get("tripwire") is True:
            continue
        kinds: set[str] = set()
        kinds_in(data, kinds)
        identifier = str(data["id"]) if isinstance(data, dict) else file.stem
        found[identifier] = kinds
    return found


def documents(check: Sequence[Line], scenarios: Path) -> list[Line]:
    """A line for every kind of the document of the map: it holds when the labyrinths that carry
    the kind answered as promised and their bodies came whole, as the check of the product
    measured through the front."""
    kinds = kinds_of(scenarios)
    lines = []
    for kind in coverage.DOCUMENTS:
        carriers = sorted(
            name
            for name, held in kinds.items()
            if kind.removeprefix("documents: ") in held
        )
        if not carriers:
            lines.append(Line(kind, False, "no labyrinth of the set carries the kind"))
            continue
        said = [
            line
            for line in check
            if line.mechanic in (f"check {ANSWERS}", f"check {BODIES}")
            and any(
                line.detail.split(": ", 1)[-1].startswith(f"{name}: ")
                for name in carriers
            )
        ]
        ok = len(said) >= 2 * len(carriers) and all(line.ok for line in said)
        lines.append(
            Line(
                kind,
                ok,
                f"carried by {', '.join(carriers)}: {len(said)} lines of the check",
            )
        )
    return lines


def walk(front: str, flag: str, service: services.Service, page: str) -> list[Line]:
    """The walk of the service through the front as lines: the service by its name, the page of
    forty-four of the tarpit, and the step into the weakness and the flag."""
    steps = services.walked(front, flag, service)
    lines = []
    for step in steps:
        if step.name == "nowhere":
            code, body = services.ask(front, NOWHERE)
            lines.append(
                Line(
                    "the page of 404",
                    code == 404 and page in body,
                    f"{code}, {len(body)} bytes, the page of the stand {'held' if page in body else 'lacking'}",
                )
            )
        else:
            lines.append(
                Line(f"service {service.name}: {step.name}", step.ok, step.detail)
            )
    return lines


def robots(front: str, text: str) -> Line:
    """robots.txt of the stand: the text of its configuration, or no answer at all when the
    configuration turns it off."""
    code, body = services.ask(front, ROBOTS)
    if text:
        return Line(
            "robots.txt",
            code == 200 and body.strip() == text.strip(),
            f"{code}, {len(body)} bytes",
        )
    return Line("robots.txt", code == 404, f"{code} with serve_robots off")


def journal_of(way: ways.Way) -> Line:
    """The journal of the requests: a line a request, when the configuration names the file."""
    lines = way.journal()
    return Line(
        "the journal", len(lines) >= 1, f"{len(lines)} lines in {way.journal_place()}"
    )


def reflected(front: str, token: str) -> Line:
    """The raw reflection: the payload comes back as the client sent it."""
    code, body = services.ask(front, f"{REFLECTING}?{PAYLOAD % token}")
    return Line(
        "raw reflection behind raw_reflection",
        code == 200 and token in body,
        f"{code}, the payload {'held' if token in body else 'lacking'}",
    )


# A moment of a document in the format of RFC 3339, as the language of the generator dates a
# record. The clock of the run is an input of a response beside its seed — the moments of a
# document are its past — so two runs under one seed date their records by two clocks.
MOMENT = re.compile(
    r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})"
)


def moments_out(document: str) -> str:
    """A document with its moments read as moments: each by a mark of its own."""
    return MOMENT.sub("<moment>", document)


def recipe_tail(proxy: str, binary: Path) -> Line:
    """The paths printed by routes: after the mark, the recipe of the repository stands as the
    command prints the set of the release under the shipped configuration."""
    example = (places.REPO / "deploy" / proxies.EXAMPLES[proxy]).read_text(
        encoding="utf-8"
    )
    head, mark, rest = example.partition(proxies.MARK)
    # The rest of the line of the mark names the command as the recipe ran it; the output
    # begins on the line after it.
    tail = rest.partition("\n")[2]
    printed = run.succubus(
        binary,
        "routes",
        "--scenarios",
        standing.SAMPLES,
        "--format",
        proxies.format_of(proxy),
    ).stdout
    held = tail.lstrip("\n") == printed
    return Line(
        "the paths printed by routes",
        bool(mark) and held,
        f"{proxy}: the tail of the recipe {'is' if held else 'is not'} the output of the command",
    )
