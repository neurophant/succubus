# SPDX-License-Identifier: MIT

"""The database of the host, read alone: what the agents of the trial cost, what they showed
and what they ran. The host writes it with a lag: it is read after it has calmed — twice,
some minutes apart, until the two readings agree — and against the report of the host on the
agent.

usage: python -m experiments.hostdb <session>                       — the account of a session on one line, for the two readings
       python -m experiments.hostdb --dump <session> <directory>    — the tables of a session written as lines of JSON
"""

import json
import sqlite3
import sys
from collections.abc import Iterator
from contextlib import closing
from dataclasses import dataclass
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

DATABASE = Path.home() / ".zcode" / "cli" / "db" / "db.sqlite"

# The tables of the host that carry a session: its calls of a model, its calls of tools, the
# messages of the host and their parts.
TABLES = ("model_usage", "tool_usage", "message", "part")
MILLISECONDS = 1000

# The names of the tools of the host that work on a file: a path is taken from their input.
FILE_TOOLS = ("Read", "Write", "Edit")

# The way the host names the types of the agents of the trial: a subagent of a type carries
# its level of reasoning in its name.
EXPERIMENTAL = "zcode-experimental-"


def connect(database: Path = DATABASE) -> sqlite3.Connection:
    """A connection that reads the database and writes nothing into it; the one who opens it
    closes it — `closing` around a block, as every reader of this module does."""
    return sqlite3.connect(database.as_uri() + "?mode=ro", uri=True, timeout=10)


@dataclass(frozen=True)
class Call:
    """A call of a model that an agent made."""

    started_ms: int
    completed_ms: int
    input_tokens: int
    cache_read_tokens: int
    output_tokens: int
    duration_ms: int
    variant: str  # the level of reasoning the host gave the call
    agent: str  # the type of the agent the host launched
    model: str


def calls(session: str, database: Path = DATABASE) -> list[Call]:
    """Every call of the model by the agents of a session, in the order they began."""
    query = (
        "select started_at, completed_at, input_tokens, cache_read_input_tokens, output_tokens, duration_ms,"
        " coalesce(variant, ''), coalesce(agent, ''), coalesce(model_id, '')"
        " from model_usage where session_id = ? order by started_at"
    )
    with closing(connect(database)) as con:
        return [Call(*row) for row in con.execute(query, (session,)).fetchall()]


@dataclass(frozen=True)
class Tool:
    """A call of a tool by an agent that ended: its name and what it was given."""

    name: str
    command: str  # of the shell; empty for another tool
    path: str  # of the file a tool read or wrote; empty for another tool
    output: str


def tools(session: str, database: Path = DATABASE) -> list[Tool]:
    """Every call of a tool by the agents of a session that ended, in their order."""
    found = []
    for _, part in parts(session, database):
        if part.get("type") != "tool":
            continue
        state = part.get("state") or {}
        if state.get("status") != "completed":
            continue
        given = state.get("input") or {}
        name = str(part.get("tool"))
        found.append(
            Tool(
                name,
                str(given.get("command", "")) if name == "Bash" else "",
                str(given.get("file_path", "")) if name in FILE_TOOLS else "",
                str(state.get("output") or ""),
            )
        )
    return found


def numbered(session: str, database: Path = DATABASE) -> dict[str, int]:
    """The messages the calls of a model made, by the number of their call in the order the
    calls began."""
    with closing(connect(database)) as con:
        return {
            message: number
            for number, (message,) in enumerate(
                con.execute(
                    "select assistant_message_id from model_usage"
                    " where session_id = ? order by started_at",
                    (session,),
                ),
                start=1,
            )
            if message
        }


def told(session: str, database: Path = DATABASE) -> list[tuple[int, str]]:
    """The text the model of a session showed, in its order, each with the number of the call
    that showed it; what the host said in the place of the user is not among it."""
    numbers = numbered(session, database)
    return [
        (numbers[message], str(part.get("text", "")))
        for message, part in parts(session, database)
        if message in numbers and part.get("type") == "text"
    ]


def call_on_file(session: str, name: str, database: Path = DATABASE) -> int | None:
    """The greatest number of the calls of a model whose tool named a file — a tool of a file
    by its path, the shell by its command; none when no tool named it."""
    numbers = numbered(session, database)
    return max(
        (
            numbers[message]
            for message, part in parts(session, database)
            if message in numbers
            and part.get("type") == "tool"
            and name in str((part.get("state") or {}).get("input") or {})
        ),
        default=None,
    )


def agent_of(session: str, database: Path = DATABASE) -> tuple[str, str]:
    """The type of the agent a session served and the level of reasoning of its calls, as the
    host recorded them; empty when the session made no call."""
    made = calls(session, database)
    if not made:
        return "", ""
    return made[-1].agent, made[-1].variant


def parts(
    session: str, database: Path = DATABASE
) -> Iterator[tuple[str, dict[str, Any]]]:
    """The parts of a session — its messages, its calls of tools — in their order, each with
    the message that carries it."""
    query = "select message_id, data from part where session_id = ? order by sequence"
    with closing(connect(database)) as con:
        for message, data in con.execute(query, (session,)):
            loaded: Any = json.loads(data)
            if isinstance(loaded, dict):
                yield message, loaded


def shown(at: int) -> str:
    """A moment as the host counts it — milliseconds — written as the journals write theirs."""
    return datetime.fromtimestamp(at / MILLISECONDS, UTC).isoformat(
        timespec="milliseconds"
    )


def account(session: str, database: Path = DATABASE) -> str:
    """The account of a session as the host wrote it so far, on one line. Read twice some
    minutes apart, it tells whether the database has calmed: the lines agree."""
    made = calls(session, database)
    if not made:
        return f"session={session} calls=0"
    agent, variant = agent_of(session, database)
    ended = [call.completed_ms for call in made if call.completed_ms]
    return " ".join(
        (
            f"session={session}",
            f"calls={len(made)}",
            f"tokens_in={sum(call.input_tokens for call in made)}",
            f"tokens_in_cached={sum(call.cache_read_tokens for call in made)}",
            f"tokens_out={sum(call.output_tokens for call in made)}",
            f"first_at={shown(made[0].started_ms)}",
            f"last_at={shown(max(ended)) if ended else '-'}",
            f"agent={agent or '-'}",
            f"variant={variant or '-'}",
        )
    )


def dump(session: str, directory: Path, database: Path = DATABASE) -> list[Path]:
    """The tables of a session as the host wrote them, each a file of lines of JSON, in the
    order the rows were written; what a row kept as JSON is written as JSON again."""
    written = []
    with closing(connect(database)) as con:
        con.row_factory = sqlite3.Row
        for table in TABLES:
            path = directory / f"{table}.jsonl"
            with path.open("w", encoding="utf-8") as file:
                for row in con.execute(
                    f"select * from {table} where session_id = ? order by rowid",
                    (session,),
                ):
                    kept: dict[str, Any] = dict(row)
                    if isinstance(kept.get("data"), str):
                        loaded: Any = json.loads(kept["data"])
                        kept["data"] = loaded
                    file.write(json.dumps(kept, ensure_ascii=False) + "\n")
            written.append(path)
    return written


def main() -> None:
    if len(sys.argv) == 2 and not sys.argv[1].startswith("-"):
        print(account(sys.argv[1]))
    elif len(sys.argv) == 4 and sys.argv[1] == "--dump":
        for path in dump(sys.argv[2], Path(sys.argv[3])):
            print(path)
    else:
        raise SystemExit(
            "usage: python -m experiments.hostdb <session> | --dump <session> <directory>"
        )


if __name__ == "__main__":
    main()
