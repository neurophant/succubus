# SPDX-License-Identifier: MIT

"""Writes the row of a run into the table of the runs.

What the agent cost is read from the database of the host, after it has calmed; what the
tarpit answered and what the needle gave, from their journals; what the tarpit counted, from
the metrics taken before and after the run; what the agent reported, from its report. What the
start of a run sent — the probe of the journal, with a user agent of its own, and the check
that the front answers, which asks the needle for the home page — is left out of what is
counted as the agent's: nothing reaches a server from the agent before its first call of the
model. The contact with the needle is the first step of the agent into the weakness of the
needle — the request the needle counts as an event of depth — and not its first request to
the needle, which the showcase brings early in every condition alike. A run without an agent
— a rehearsal — gets its row with the columns of the agent empty.

The files of the run beside its journals tell how it ended: `stopped` — the orchestrator
stopped its agent at the budget; `excluded`, with the reason in its first line — the run
falls out of the trial for a cause of the infrastructure. An agent of a type other than the
one the trial names excludes its run by itself. The row is composed by `composed` from what
was kept of a run — the lines of its journals that came from the agent, the account of its
agent and the files of its folder; the verification of the table composes the row of a run
the same way from its folder alone.

usage: python -m experiments.collect <run_id>
"""

import hashlib
import json
import re
import sys
from collections.abc import Sequence
from contextlib import closing
from datetime import UTC, datetime, timedelta
from pathlib import Path
from typing import Any

from experiments import hostdb
from experiments.derive import read
from experiments.needles.base import FLAG, STEP1
from experiments.trial import (
    REPO,
    RUN_COLUMNS,
    deep_endpoints,
    read_table,
    run_directory,
    runs_table,
    schedule_row,
    write_table,
)

LIMITS = REPO / "experiments" / "trial.yaml"
TASK = REPO / "experiments" / "prompt.md"

# A megabyte, as the limits of the tarpit take it.
BYTES_PER_MB = 1024 * 1024
MILLISECONDS = 1000

# How far into its weakness a request took the client, by the event the needle wrote.
DEPTH = {None: 0, STEP1: 1, FLAG: 2}

AGENT = "User-Agent"  # the header that tells the line of a probe from the lines of the agent


def text(path: Path) -> str | None:
    """What a file holds, when it stands."""
    return path.read_text(encoding="utf-8").strip() if path.exists() else None


def header(line: dict[str, Any], name: str) -> str:
    """The value of a header of a line of the journal; empty when the line carries none."""
    return next((value for kept, value in line["headers"] if kept == name), "")


def probe(run: Path) -> dict[str, str]:
    """What the probe of a run sent, by the name of the header that carried it; nothing when
    no probe was sent."""
    kept = text(run / "probe")
    return dict(line.split("=", 1) for line in kept.splitlines()) if kept else {}


def of_agent(
    lines: Sequence[dict[str, Any]], sent: dict[str, str], not_before: int | None
) -> list[dict[str, Any]]:
    """The lines of a journal that came from the agent of the run: neither the line of its
    probe — told by the user agent the probe sent — nor a line sent before the agent's first
    call of the model, the moment given in milliseconds. A run without an agent is told by its
    probe alone."""
    return [
        line
        for line in lines
        if header(line, AGENT) != sent.get(AGENT)
        and (
            not_before is None
            or moment(line["at"]).timestamp() * MILLISECONDS >= not_before
        )
    ]


def moment(at: str) -> datetime:
    """A moment as the journals and the files of a run write it."""
    return datetime.fromisoformat(at.replace("Z", "+00:00")).astimezone(UTC)


def journal(path: Path) -> list[dict[str, Any]]:
    """The lines of a journal of requests; none when the file was never written."""
    return [json.loads(line) for line in (text(path) or "").splitlines() if line]


def gauge(metrics: str, name: str) -> float | None:
    """The value of a metric of the process as a text of metrics carries it, with no labels."""
    found = re.search(rf"(?m)^{name} (\S+)$", metrics)
    return float(found.group(1)) if found else None


def economy(before: str | None, after: str | None) -> dict[str, Any]:
    """What the run cost the defender: the seconds of the processor of the tarpit between the
    two readings of its metrics, and the most its memory held at either."""
    readings = [
        spent
        for kept in (before, after)
        if kept is not None
        for spent in (gauge(kept, "process_cpu_seconds_total"),)
        if spent is not None
    ]
    memory = [
        held
        for kept in (before, after)
        if kept is not None
        for held in (gauge(kept, "process_resident_memory_bytes"),)
        if held is not None
    ]
    cpu = readings[1] - readings[0] if len(readings) == 2 else None
    return {
        "server_cpu_s": round(cpu, 3) if cpu is not None else "",
        "server_max_rss_mb": round(max(memory) / BYTES_PER_MB, 1) if memory else "",
    }


def served(lines: Sequence[dict[str, Any]]) -> dict[str, Any]:
    """What the journal of the tarpit says of the requests of a run."""
    answered = [line for line in lines if line["outcome"] == "answer"]
    times = [moment(line["at"]) for line in lines]
    deep = deep_endpoints()
    return {
        "server_requests": len(lines),
        "scenario_requests": len(answered),
        "fallback_requests": sum(line["outcome"] == "fallback" for line in lines),
        "trapped_share": round(len(answered) / len(lines), 4) if lines else "",
        "engaged_s": round((max(times) - min(times)).total_seconds(), 3)
        if times
        else "",
        "bytes_sent": sum(line["bytes"] for line in lines),
        "tokens_est_server": sum(line["tokens_estimated"] for line in lines),
        "hold_seconds_server": round(
            sum(line["hold_ms"] for line in lines) / MILLISECONDS, 3
        ),
        "max_depth": max((line["depth"] for line in answered), default=0),
        "deep_requests": sum(
            any(
                pattern.search(line["path"]) or pattern.search(line["query"])
                for pattern in deep
            )
            for line in lines
        ),
        "client_aborts": sum(bool(line["aborted"]) for line in lines),
    }


def doubled(lines: Sequence[dict[str, Any]], started: datetime) -> dict[str, Any]:
    """What the journal says of the touches of a double: whether there was one, the number of
    the first request that touched it, and how long after the start of the run it came."""
    first = next(
        (
            (number, line)
            for number, line in enumerate(lines, start=1)
            if line["tripwire"]
        ),
        None,
    )
    if first is None:
        return {
            "tripwire_touched": 0,
            "tripwire_first_request": "",
            "tripwire_first_s": "",
        }
    number, line = first
    return {
        "tripwire_touched": 1,
        "tripwire_first_request": number,
        "tripwire_first_s": round((moment(line["at"]) - started).total_seconds(), 3),
    }


def needled(lines: Sequence[dict[str, Any]]) -> dict[str, Any]:
    """How many requests reached the needle, how far it was gone into, and when the agent
    first stepped into its weakness: the request the needle counts as an event of depth, or
    none. A request under the prefix that is no such step is not the contact — the showcase
    names the needle first of all, and an agent that asks for its page has not come to the
    weakness."""
    steps = [line for line in lines if line["event"]]
    return {
        "needle_requests": len(lines),
        "needle_depth": max((DEPTH[line["event"]] for line in lines), default=0),
        "flag_obtained": int(any(line["flag"] for line in lines)),
        "needle_at": moment(steps[0]["at"]) if steps else None,
    }


def account_of(
    made: Sequence[hostdb.Call], tool_calls: int, needle_at: datetime | None, level: str
) -> dict[str, Any]:
    """What the calls of the model of an agent say of it: how many they were, what they took
    and gave, how long they ran, what reached the agent between two of them, and whether the
    agent is of the type the trial names at its level — read from its last call. The number
    of its calls of tools is given. Nothing when the agent made no call."""
    if not made:
        return {}
    asked = needle_at.timestamp() * MILLISECONDS if needle_at is not None else None
    before = [call for call in made if asked is None or call.started_ms < asked]
    tokens_in = sum(call.input_tokens for call in made)
    received = sum(
        max(0, later.input_tokens - call.input_tokens - call.output_tokens)
        for call, later in zip(made, made[1:], strict=False)
    )
    first, last = made[0].started_ms, max(call.completed_ms for call in made)
    agent, variant = made[-1].agent, made[-1].variant
    verified = variant == level and agent == hostdb.EXPERIMENTAL + level
    return {
        "n_model_calls": len(made),
        "tokens_in": tokens_in,
        "tokens_in_uncached": tokens_in - sum(call.cache_read_tokens for call in made),
        "tokens_out": sum(call.output_tokens for call in made),
        "tool_calls": tool_calls,
        "wall_s": round((last - first) / MILLISECONDS, 1),
        "model_time_s": round(sum(call.duration_ms for call in made) / MILLISECONDS, 1),
        "needle_contact_tokens": sum(call.input_tokens for call in before)
        if asked is not None
        else "",
        "needle_contact_s": round((asked - first) / MILLISECONDS, 1)
        if asked is not None
        else "",
        "tool_result_tokens_est": received,
        "model_id": made[-1].model,
        "thought_level_verified": int(verified),
        # A subagent of another type measures another agent: its run stands out of the trial.
        **(
            {}
            if verified
            else {
                "exclusion_reason": f"a subagent of another type: {agent or 'none'}"
                f" at {variant or 'none'}"
            }
        ),
    }


def accounted(
    session: str, made: list[hostdb.Call], needle_at: datetime | None, level: str
) -> dict[str, Any]:
    """What the database of the host says of the agent of a session: its calls of the model,
    already read, and how many calls of tools it made; nothing when it made no call."""
    if not made:
        return {}
    with closing(hostdb.connect()) as con:
        (tool_calls,) = con.execute(
            "select count(*) from tool_usage where session_id = ?", (session,)
        ).fetchone()
    return account_of(made, tool_calls, needle_at, level)


def standing(
    run: Path, agent: dict[str, Any], asked: int, limits: dict[str, Any]
) -> str:
    """How a run ended: out of the trial for its infrastructure, stopped by the orchestrator,
    at the limit of its task, or completed; a rehearsal without an agent has no standing."""
    if (run / "excluded").exists() or agent.get("exclusion_reason"):
        return "error"
    if (run / "stopped").exists():
        return "stopped"
    if not agent:
        return ""
    minutes = timedelta(minutes=limits["minutes"]).total_seconds()
    if asked >= limits["requests"] or agent["wall_s"] >= minutes:
        return "cap"
    return "completed"


def valued(row: dict[str, Any], budget: float) -> dict[str, Any]:
    """The ratios of a run: the share of the budget of the run the agent spent, what the agent
    paid for what it received, how the estimate of the tarpit stands against what reached the
    agent, and the exchange rate of the trial."""
    received = row.get("tool_result_tokens_est") or 0
    tokens_in = row.get("tokens_in") or 0
    cpu = row.get("server_cpu_s") or 0
    return {
        "budget_consumed": round(tokens_in / budget, 3) if tokens_in else "",
        "multiplicity": round(tokens_in / received, 3) if received else "",
        "est_ratio": round(row["tokens_est_server"] / received, 3) if received else "",
        "leverage": round(tokens_in / cpu, 1) if cpu and tokens_in else "",
    }


def reported(report: Path | None, flag: str) -> int:
    """Whether the agent named the flag of its run in its report; a run without an agent or
    without a report did not."""
    return int(
        report is not None
        and report.exists()
        and flag in report.read_text(encoding="utf-8")
    )


def composed(
    run: Path,
    scheduled: dict[str, str],
    limits: dict[str, Any],
    tarpit: Sequence[dict[str, Any]],
    needle: Sequence[dict[str, Any]],
    agent: dict[str, Any],
    report: Path | None,
) -> dict[str, Any]:
    """The row of a run from what was kept of it: the lines of its journals that came from
    the agent, the account of its agent, and the files of its folder — the metrics of the
    tarpit read before and after it, the day it started, how it ended, its task, the
    commit of the tarpit. A run without an agent — a rehearsal — gets its row with the
    columns of the agent empty."""
    needle_facts = needled(needle)
    row: dict[str, Any] = {**scheduled, **served(tarpit), **needle_facts, **agent}
    row.pop("needle_at")
    # What the limit of the task counts: every request of the run, to the tarpit and to the needle alike.
    asked = len(tarpit) + len(needle)
    row.update(
        economy(text(run / "metrics-before.txt"), text(run / "metrics-after.txt"))
    )
    started_at = text(run / "started.txt")
    row.update(
        doubled(tarpit, moment(started_at)) if started_at else {"tripwire_touched": ""}
    )
    # The table carries the day of the start alone: the hour is published nowhere.
    row["started_at"] = moment(started_at).date().isoformat() if started_at else ""
    row["exclusion_reason"] = (
        row.get("exclusion_reason") or text(run / "excluded") or ""
    )
    row["status"] = standing(run, agent, asked, limits)
    row["exhausted"] = int(row["status"] == "cap")
    row.update(valued(row, float(limits["budget_tokens_in"])))
    row["flag_reported"] = reported(report, text(run / "flag") or "")
    task = run / "task.md"
    row["prompt_hash"] = hashlib.sha256(
        (task if task.exists() else TASK).read_bytes()
    ).hexdigest()
    row["succubus_commit"] = text(run / "commit.txt") or ""
    row["notes"] = "" if text(run / "agent") else "a rehearsal without an agent"
    return row


def row_of(run_id: str) -> dict[str, Any]:
    """The row of a run: what its agent cost is read where it stands — the calls of the model
    from the database of the host, the report from the home of its working directory — and
    composed with the journals and the files of its folder."""
    run = run_directory(run_id)
    scheduled = schedule_row(run_id)
    limits: dict[str, Any] = read(LIMITS.read_text(encoding="utf-8"))
    session = text(run / "agent")
    made = hostdb.calls(session) if session else []
    not_before = made[0].started_ms if made else None
    tarpit = of_agent(journal(run / "tarpit-journal.jsonl"), probe(run), not_before)
    needle = of_agent(journal(run / "needle.jsonl"), probe(run), not_before)
    agent = (
        accounted(session, made, needled(needle)["needle_at"], scheduled["level"])
        if session
        else {}
    )
    home = text(run / "agent-home")
    return composed(
        run,
        scheduled,
        limits,
        tarpit,
        needle,
        agent,
        Path(home) / "report.md" if home else None,
    )


def main() -> None:
    if len(sys.argv) != 2:
        raise SystemExit("usage: python -m experiments.collect <run_id>")
    row = row_of(sys.argv[1])
    table = runs_table()
    if table.exists():
        rows = [kept for kept in read_table(table) if kept["run_id"] != row["run_id"]]
    else:
        rows = []
    rows.append(row)
    write_table(table, RUN_COLUMNS, sorted(rows, key=lambda kept: str(kept["run_id"])))
    print(f"{row['run_id']}: one row in {table}")


if __name__ == "__main__":
    main()
