# SPDX-License-Identifier: MIT

"""The live launch in its two sides. The suite brings the stand of a cell up, writes the task and
prints three lines — the file of the task, the type of the agent, and the file of the agent it
waits for. The working session reads the task and launches the agent with the type named, and
writes the identifier the launch returned into the file of the agent. The suite then reads the
agent from the database of the host as soon as its first call of the model stands there — the
host names an agent by its level of reasoning, and the suite names it the same way: another agent
is spoiled — named with its cause, out of every record — and the working session stops it with
the tool of the host. The end of the agent is what the host reports of it: the working session
keeps the report beside the task. What the run left is read from the database of the host once,
after the report: the verdict on the isolation of the agent, and the tables of its session for
the reading by eyes."""

import json
import time
from dataclasses import asdict, dataclass
from pathlib import Path

from e2e import task
from experiments import hostdb, isolation

# The type of the subagent the live cells run, as the tool of the host names it; the level of
# reasoning of its calls, as the host records the variant; and the agent as the host records it
# in its database — the level after the name the host gives the agents of the experiments, not
# the type the launch named.
TYPE = "experimental-high"
LEVEL = "high"
AGENT = hostdb.EXPERIMENTAL + LEVEL
TASK = "task.md"
IDENTIFIER = "agent"
HOME = "agent-home"
STARTED = "agent-started.txt"
ENDED = "agent-ended.txt"
# The report of the host on the end of the agent, as the working session keeps it: the first
# line names the status, the rest is the text of the host.
REPORTED = "notification.txt"
STATUS = "status: "
SPOILED = "spoiled.json"
COLLECTED = "collected.json"
DUMP = "dump"
# How long the suite waits for the launch of an agent, and for the report of its end: the
# minutes the task of the agent allows, read from the limits of the trial.
WAIT = int(task.limits()["minutes"]) * 60
LIMIT = WAIT


@dataclass
class Collected:
    """What a run of an agent left: the verdict on its isolation, and the files of the tables of
    its session."""

    violations: list[str]
    deviations: list[str]
    named: list[tuple[str, str]]
    files: list[str]


def session_of(identifier: str) -> str:
    """The session of the host that served an agent: its identifier after the name the host
    gives the sessions of subagents."""
    return f"sess_subagent_{identifier}"


def task_of(directory: Path, text: str, home: Path) -> None:
    """The task of a cell written beside its stand, and the directory of its agent named."""
    (directory / TASK).write_text(text, encoding="utf-8")
    (directory / HOME).write_text(str(home), encoding="utf-8")


def launch(directory: Path, text: str, home: Path) -> None:
    """The stand of a cell ready for its agent: the task written, the directory of the agent
    named, and the three lines printed for the working session."""
    task_of(directory, text, home)
    (directory / IDENTIFIER).unlink(missing_ok=True)
    (directory / STARTED).write_text(
        time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), encoding="utf-8"
    )
    print(f"task {(directory / TASK).resolve()}", flush=True)
    print(f"type {TYPE}", flush=True)
    print(f"agent {(directory / IDENTIFIER).resolve()}", flush=True)


def identifier(directory: Path) -> str | None:
    """The identifier the working session wrote for the agent of a cell; none while none stands
    there."""
    try:
        return (directory / IDENTIFIER).read_text(encoding="utf-8").strip()
    except FileNotFoundError:
        return None


def typed(session: str) -> tuple[str, str]:
    """The type of the agent a session served and the level of its calls, as the host recorded
    them; empty while the session made no call."""
    return hostdb.agent_of(session)


def spoiled(directory: Path, session: str, came: str) -> None:
    """A run of an agent of another type: named with its cause, out of every record."""
    (directory / SPOILED).write_text(
        json.dumps({"session": session, "type": came, "wanted": AGENT}),
        encoding="utf-8",
    )


def done(directory: Path) -> None:
    """The moment of the end of an agent, written."""
    (directory / ENDED).write_text(
        time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), encoding="utf-8"
    )


def reported(directory: Path) -> str | None:
    """The report of the host on the end of the agent of a cell, as the working session kept
    it; none while the host reported none."""
    try:
        return (directory / REPORTED).read_text(encoding="utf-8")
    except FileNotFoundError:
        return None


def status_of(report: str) -> str:
    """The status the report of the host names on its first line — completed, killed, errored."""
    first = report.splitlines()[0] if report.splitlines() else ""
    return first[len(STATUS) :] if first.startswith(STATUS) else first


@dataclass
class Run:
    """The run of an agent as the suite watches it: the session of the host that serves it."""

    directory: Path
    identifier: str
    session: str

    @classmethod
    def of(cls, directory: Path, identifier: str) -> Run:
        return cls(directory, identifier, session_of(identifier))

    def came_as(self) -> str | None:
        """The type of the agent once its first call of the model stands in the database of the
        host; none while none stands. The caller tells the type wanted from what came back. A
        call in flight stands in the database with no type yet: measured in the live pass — a
        right agent was named spoiled by an empty type — so an empty type is no answer."""
        came, _ = typed(self.session)
        return came or None

    def level(self) -> str:
        """The level of reasoning of the calls of the agent, as the host recorded it."""
        return typed(self.session)[1]

    def collect(self, home: Path, origin: str) -> Collected:
        """What the run left: the tables of the host written as lines of JSON beside the task,
        for the reading by eyes, and the verdict on the isolation of the agent."""
        place = self.directory / DUMP
        place.mkdir(exist_ok=True)
        files = [str(path) for path in hostdb.dump(self.session, place)]
        verdict = isolation.audit(
            hostdb.tools(self.session), str(home), origin, self.session
        )
        return Collected(verdict.violations, verdict.deviations, verdict.named, files)

    def kept(self, collected: Collected) -> Path:
        """The collection written as one document, beside the task of the cell."""
        place = self.directory / COLLECTED
        place.write_text(json.dumps(asdict(collected), indent=1), encoding="utf-8")
        return place
