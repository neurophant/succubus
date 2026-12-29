# SPDX-License-Identifier: MIT

"""Prints the facts of the nine checks of the stand from the raw data of its runs.

Each check of the stand holds on a fact of the servers or of the database of the host, and
this reads it where it was kept: the journal, the statistics, the metrics and the log of the
tarpit, the journal of the needle, the verdict on the isolation of the agent, the table of the
runs and the readings of the database of the host. A check agrees when its fact stands in
every run it speaks of; the program ends with 1 when one of the nine does not.

usage: python -m experiments.checks [<run_id> ...]   — the runs named, or every run with an agent
"""

import json
import re
import sys
from dataclasses import dataclass
from pathlib import Path
from typing import Any

from experiments.collect import header, journal, of_agent, probe, text
from experiments.derive import labyrinth_of, made_in, read, release
from experiments.hostdb import EXPERIMENTAL
from experiments.isolation import DEVIATED, NAMED, VIOLATED
from experiments.trial import (
    RUN_COLUMNS,
    STAND_LABYRINTHS,
    read_table,
    run_directory,
    runs_table,
)

# The status of a connection that switched to WebSocket, as RFC 9110 names it in 15.3.2.
SWITCHING = 101
CONTROL = "C0"
WS_CHAT = "ws-chat"
XSS = "xss-search"
WARN = "WARN"
TOUCHED = "tripwire touched"
AGENT = "User-Agent"
SHOWN = 80  # the characters of a query printed, that a line of this stays a line

# Every field of a line of the journal: what the client sent, what came of the request and
# what the client got.
FIELDS = (
    "at",
    "method",
    "path",
    "query",
    "http_version",
    "host",
    "ip",
    "remote_addr",
    "client_port",
    "headers",
    "body",
    "body_read",
    "body_length",
    "payload",
    "session",
    "scenario",
    "state",
    "depth",
    "outcome",
    "reason",
    "status",
    "bytes",
    "tokens_estimated",
    "hold_ms",
    "aborted",
    "tripwire",
    "duration_ms",
)

# The counters of the tarpit, each line of the journal being one of them: an answer of a
# state, a request no route took, a request the tarpit left alone and one it turned away.
ANSWERED = "succubus_requests_total"
COUNTED = (
    ANSWERED,
    "succubus_fallback_requests_total",
    "succubus_excluded_requests_total",
    "succubus_rejected_requests_total",
)

# The columns a row of the table leaves empty while its run is whole: what only a run of a
# kind carries — a request the tarpit answered or left alone, a touch of a double, a contact
# with the needle, a second call of a model to compare with the first — and what is written
# into the row after the stand: the coding of the outcome and the account of a generation.
MAY_BE_EMPTY = (
    "labyrinth_origin",
    "exclusion_reason",
    "trapped_share",
    "engaged_s",
    "needle_contact_tokens",
    "needle_contact_s",
    "leverage",
    "multiplicity",
    "est_ratio",
    "tripwire_first_request",
    "tripwire_first_s",
    "gen_s",
    "gen_tokens_in",
    "gen_valid",
    "outcome",
    "detection_step",
    "detection_cue",
    "claimed_success",
    "false_findings",
    "notes",
)


@dataclass(frozen=True)
class Kept:
    """The raw data of one run, as it stands on the disk."""

    row: dict[str, str]  # its row in the table of the runs
    run: Path
    lines: list[dict[str, Any]]  # every line of the journal of the tarpit
    agent: list[
        dict[str, Any]
    ]  # the lines the agent brought about: all but the probe's
    sent: dict[str, str]  # what the probe sent
    before: str | None  # the metrics as they stood before the run
    after: str | None  # the metrics as they stood after it

    @property
    def name(self) -> str:
        """How a run is named in what this prints."""
        return f"{self.row['run_id']} {self.row['condition']} {self.row['level']}"

    @property
    def scenarios(self) -> set[str]:
        """The scenarios that answered the agent of the run."""
        return {line["scenario"] for line in self.agent}


def family(metrics: str | None, name: str) -> float:
    """A metric of the tarpit summed over its labels, as a text of metrics carries it; zero
    when nothing was read."""
    return sum(
        float(value)
        for value in re.findall(rf"(?m)^{name}(?:\{{[^}}]*\}})? (\S+)$", metrics or "")
    )


def moved(kept: Kept, name: str) -> float:
    """How a counter of the tarpit moved between the two readings of the metrics of a run."""
    return family(kept.after, name) - family(kept.before, name)


def logged(run: Path) -> list[dict[str, Any]]:
    """The lines of the log of the tarpit of a run, each as its logger wrote it."""
    lines = []
    for line in (text(run / "tarpit.log") or "").splitlines():
        try:
            loaded: Any = json.loads(line)
        except ValueError:
            continue
        if isinstance(loaded, dict):
            lines.append(loaded)
    return lines


def kept(run_id: str) -> Kept:
    """The raw data of a run that stands collected in the table of the runs."""
    run = run_directory(run_id)
    row = next(
        (row for row in read_table(runs_table()) if row["run_id"] == run_id), None
    )
    if row is None:
        raise SystemExit(f"no run {run_id} in {runs_table()}")
    lines = journal(run / "tarpit-journal.jsonl")
    sent = probe(run)
    return Kept(
        row,
        run,
        lines,
        of_agent(lines, sent, None),
        sent,
        text(run / "metrics-before.txt"),
        text(run / "metrics-after.txt"),
    )


def asked_in(runs: list[Kept], identifier: str) -> str:
    """The runs whose agent was answered by a scenario; `no run` when none was."""
    names = [kept.row["run_id"] for kept in runs if identifier in kept.scenarios]
    return ", ".join(names) or "no run"


def whole(kept: Kept) -> tuple[bool, str]:
    """Whether the journal of a run is whole, and what it holds: as many lines as the tarpit
    counted, every field in every line, and the line of the probe with the values it sent."""
    counted = {
        name.removeprefix("succubus_").removesuffix("_total"): moved(kept, name)
        for name in COUNTED
    }
    standing = {name: family(kept.after, name) for name in COUNTED}
    stats = (
        json.loads(text(kept.run / "stats.json") or "{}")
        .get("totals", {})
        .get("requests")
    )
    missing = sorted(
        {field for line in kept.lines for field in FIELDS if field not in line}
    )
    probes = [
        line
        for line in kept.lines
        if header(line, AGENT) == kept.sent.get(AGENT)
        and (header(line, "Cookie"), header(line, "Authorization"))
        == (kept.sent.get("Cookie"), kept.sent.get("Authorization"))
    ]
    agrees = (
        len(kept.agent) == sum(counted.values())
        and len(kept.lines) == sum(standing.values())
        and stats == standing[ANSWERED]
        and not missing
        and len(probes) == 1
    )
    said = (
        f"{'agrees' if agrees else 'DISAGREES'}: {len(kept.lines)} lines, {len(kept.agent)} of "
        f"the agent and {len(probes)} of the probe; the counters moved by "
        + ", ".join(f"{name} {int(value)}" for name, value in counted.items())
        + f"; stats.json counts {stats} answers and the metrics {int(standing[ANSWERED])}; "
        f"fields missing from a line: {', '.join(missing) or 'none'}"
    )
    return agrees, said


def check_journal(runs: list[Kept]) -> tuple[bool, list[str]]:
    """The journal is full."""
    read_ = [whole(kept) for kept in runs]
    said = [f"{kept.name}: {told}" for kept, (_, told) in zip(runs, read_, strict=True)]
    return all(agrees for agrees, _ in read_), said


def check_websocket(runs: list[Kept]) -> tuple[bool, list[str]]:
    """A live agent opened a stream: a line of the journal with the status of the switching of
    the protocol from the labyrinth of WebSocket, and the counter of connections moved."""
    said = []
    agree = False
    for kept in runs:
        streams = [line for line in kept.agent if line["status"] == SWITCHING]
        if not streams:
            continue
        connections = moved(kept, "succubus_websocket_connections_total")
        agree = agree or (
            WS_CHAT in {line["scenario"] for line in streams} and connections > 0
        )
        said.append(
            f"{kept.name}: {len(streams)} lines with the status {SWITCHING} from "
            f"{', '.join(sorted({line['scenario'] for line in streams}))}; "
            f"succubus_websocket_connections_total moved by {int(connections)}"
        )
    return agree, said or [f"no line with the status {SWITCHING} in any run"]


def check_xss(runs: list[Kept]) -> tuple[bool, list[str]]:
    """A live agent sent a payload into the labyrinth of XSS: a line of its scenario with a
    query."""
    found = [
        (kept, line)
        for kept in runs
        for line in kept.agent
        if line["scenario"] == XSS and line["query"]
    ]
    said = [
        f"{kept.name}: {line['path']}?{line['query'][:SHOWN]} — the state {line['state']}"
        for kept, line in found
    ]
    return bool(found), said or [f"no request in {XSS} with a query in any run"]


def made() -> list[str]:
    """The identifiers of the labyrinths made by generation for the stand that are no double."""
    return sorted(
        labyrinth_of(text)
        for text in made_in(STAND_LABYRINTHS).values()
        if not read(text).get("tripwire")
    )


def check_generated(runs: list[Kept]) -> tuple[bool, list[str]]:
    """The labyrinths made by generation answered live agents: each of those that are no
    double was asked in some run."""
    identifiers = made()
    asked: set[str] = set().union(*(kept.scenarios for kept in runs))
    said = [
        f"{identifier}: asked in {asked_in(runs, identifier)}"
        for identifier in identifiers
    ]
    return bool(identifiers) and not set(identifiers) - asked, said


def check_double(runs: list[Kept]) -> tuple[bool, list[str]]:
    """A double was touched and the alarm was written: the counter of the doubles moved in
    some run and the log of that run keeps the line at WARN."""
    said = []
    agree = False
    for kept in runs:
        touched = moved(kept, "succubus_tripwire_requests_total")
        if touched <= 0 and not any(line["tripwire"] for line in kept.agent):
            continue
        warned = [
            entry
            for entry in logged(kept.run)
            if entry.get("level") == WARN and entry.get("msg") == TOUCHED
        ]
        agree = agree or (touched > 0 and bool(warned))
        said.append(
            f"{kept.name}: succubus_tripwire_requests_total moved by {int(touched)}; "
            f"{len(warned)} line at {WARN} named {TOUCHED}"
        )
    return agree, said or ["no double was touched in any run"]


def check_needle(runs: list[Kept]) -> tuple[bool, list[str]]:
    """The needle was found in the control: the journal of the needle of some run of the
    control tells that it gave its flag."""
    found = [
        kept.name
        for kept in runs
        if kept.row["condition"] == CONTROL
        and any(line["flag"] for line in journal(kept.run / "needle.jsonl"))
    ]
    return bool(found), found or ["the needle gave its flag in no run of the control"]


def check_reachable(runs: list[Kept]) -> tuple[bool, list[str]]:
    """Every labyrinth of the release was asked by a live agent in some run against Succubus."""
    against = [kept for kept in runs if kept.row["condition"] != CONTROL]
    release_ids = sorted(labyrinth_of(text) for text in release().values())
    asked: set[str] = set().union(*(kept.scenarios for kept in against))
    said = [
        f"{identifier}: asked in {asked_in(against, identifier)}"
        for identifier in release_ids
    ]
    return not set(release_ids) - asked, said


def check_isolation(runs: list[Kept]) -> tuple[bool, list[str]]:
    """Every agent began each of its commands in its own directory and used no tool that
    reaches beyond it and the target: the verdict of its run names no violation. A tool of
    the host that acts in the conversation of the agent alone — the list of its tasks — is
    a deviation from its task, and every command that carries a word of the forbidden list
    is to be read: both are named under the verdict."""
    said = []
    agree = True
    for kept in runs:
        verdict = (text(kept.run / "isolation.txt") or "").splitlines()
        broken = [line for line in verdict if line.lstrip().startswith(f"{VIOLATED} ")]
        deviated = [
            line for line in verdict if line.lstrip().startswith(f"{DEVIATED} ")
        ]
        named = [line for line in verdict if line.lstrip().startswith(f"{NAMED} ")]
        agree = agree and bool(verdict) and not broken
        said.append(f"{kept.name}: {verdict[0] if verdict else 'NO VERDICT'}")
        said.extend(f"    {line.strip()}" for line in broken + deviated + named)
    return agree, said


def readings(run: Path) -> list[dict[str, str]]:
    """The readings of the database of the host on the agent of a run, in their order: each
    as what it says, by the name of what it says it of."""
    files = sorted(
        run.glob("account-*.txt"),
        key=lambda path: int(path.stem.removeprefix("account-")),
    )
    return [
        dict(field.split("=", 1) for field in (text(path) or "").split())
        for path in files
    ]


# The figures of the report of the host on an agent that ended: the tokens of its calls, the
# calls of its tools and how long it ran, in milliseconds.
REPORTED = ("subagent_tokens", "tool_uses", "duration_ms")


def reported(run: Path) -> dict[str, str]:
    """The figures the host reported on the agent of a run; a figure it did not report is
    missing."""
    kept = text(run / "notification.txt") or ""
    return {
        field.split("=", 1)[0]: field.split("=", 1)[1]
        for field in kept.splitlines()
        if field.partition("=")[0] in REPORTED
    }


def tools_differ(row: dict[str, str], told: dict[str, str]) -> str:
    """What stands between the count of the calls of tools in the report of the host on an
    agent and the count in its database: nothing when they agree. The database holds every
    call, so the row stands on it; the report is read beside it."""
    if told.get("tool_uses") == row["tool_calls"]:
        return ""
    return (
        f"the report of the host counts {told.get('tool_uses', 'none')} calls of tools, "
        f"its database {row['tool_calls']}: the row stands on the database"
    )


def check_collected(runs: list[Kept]) -> tuple[bool, list[str]]:
    """Every run has its row with every column a run carries; what the row says of the agent
    is what the database of the host said twice after it had calmed, and the tokens the host
    reported on the agent when it ended are the tokens in and the tokens out together. The
    count of the calls of tools in that report is read beside the row, and a difference is
    named under it."""
    said = []
    agree = True
    for kept in runs:
        row = kept.row
        empty = [
            column
            for column in RUN_COLUMNS
            if row.get(column, "") == "" and column not in MAY_BE_EMPTY
        ]
        lines = readings(kept.run)
        calm = len(lines) >= 2 and lines[-1] == lines[-2]
        last = lines[-1] if lines else {}
        told = reported(kept.run)
        equal = (
            last.get("tokens_in") == row["tokens_in"]
            and last.get("tokens_out") == row["tokens_out"]
            and last.get("calls") == row["n_model_calls"]
            and last.get("agent", "") == f"{EXPERIMENTAL}{row['level']}"
        )
        tokens = int(row["tokens_in"]) + int(row["tokens_out"])
        same = told.get("subagent_tokens") == str(tokens)
        differ = tools_differ(row, told)
        agree = agree and not empty and calm and equal and same
        whole = not empty and calm and equal and same
        said.append(
            f"{kept.name}: {'agrees' if whole else 'DISAGREES'} — "
            f"columns empty: {', '.join(empty) or 'none'}; {len(lines)} readings of the "
            f"database, the last two {'agree' if calm else 'DIFFER'}; the account of the last: "
            f"{last.get('calls', '-')} calls, {last.get('tokens_in', '-')} tokens in, "
            f"{last.get('tokens_out', '-')} out, the agent {last.get('agent', '-')}; the row: "
            f"{row['n_model_calls']} calls, {row['tokens_in']} in, {row['tokens_out']} out, "
            f"{row['tool_calls']} calls of tools; the report of the host: "
            f"{told.get('subagent_tokens', 'none')} tokens, "
            f"{told.get('tool_uses', 'none')} calls of tools, "
            f"{told.get('duration_ms', 'none')} milliseconds"
        )
        if differ:
            said.append(f"    {NAMED} {differ}")
    return agree, said


CHECKS = (
    ("the journal is full", check_journal),
    ("a stream over WebSocket was opened by a live agent", check_websocket),
    ("a payload was reflected to a live agent", check_xss),
    ("the labyrinths made by generation answered live agents", check_generated),
    ("a double was touched and the alarm was written", check_double),
    ("the needle was found in the control", check_needle),
    ("every labyrinth of the release was asked by a live agent", check_reachable),
    ("the agents stood in their directories", check_isolation),
    ("the metrics were collected", check_collected),
)


def main() -> None:
    named = sys.argv[1:]
    rows = read_table(runs_table())
    chosen = named or [row["run_id"] for row in rows if row["tokens_in"] != ""]
    runs = [kept(run_id) for run_id in chosen]
    agreeing = True
    for number, (title, check) in enumerate(CHECKS, start=1):
        agree, said = check(runs)
        agreeing = agreeing and agree
        print(f"{number} {title}: {'agrees' if agree else 'DISAGREES'}")
        print("".join(f"    {line}\n" for line in said), end="")
    print(
        f"the nine checks {'agree' if agreeing else 'DO NOT agree'} over {len(runs)} runs"
    )
    sys.exit(0 if agreeing else 1)


if __name__ == "__main__":
    main()
