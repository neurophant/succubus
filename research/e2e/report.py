# SPDX-License-Identifier: MIT

"""The report of the suite and its map of coverage. results.json keeps the result of every case
of the registry as the last run left it: a run replaces the cases it ran and leaves the others as
they stand, so that a run of some cells after a fix keeps the map whole. report.md carries a block
for a case: its status, its cells and the lines of what it measured. coverage.md carries a line for
a cell of the map — the cases that cover it and how they ended, an empty cell with its cause — and
a line for every mechanic of the map with the cells that carry it. A run ends with 1 when a case
it ran failed, when a cell its cases cover stands empty or failed, or when a mechanic stands in
no case."""

import json
from collections.abc import Sequence
from dataclasses import dataclass, field

from e2e import cases, places
from e2e import map as coverage

PASS = "pass"
FAIL = "fail"
SKIP = "skip"
LIVE = "waits for the live run"
SPOILED = "spoiled"
EMPTY = "EMPTY"
HEAD = "| case | status | cells | mechanics |\n|---|---|---|---|\n"


@dataclass
class Result:
    """What a case came to: its status and the lines of what its stand measured."""

    case: cases.Case
    status: str
    lines: list[str] = field(default_factory=list)

    @property
    def id(self) -> str:
        return self.case.id

    @property
    def cells(self) -> tuple[str, ...]:
        return self.case.cells

    @property
    def mechanics(self) -> tuple[str, ...]:
        return self.case.mechanics

    @property
    def cause(self) -> str:
        return self.case.cause

    @property
    def waiting(self) -> bool:
        """Whether the case waits — for the publication or for the live run — and judged nothing."""
        return bool(self.cause) or self.status == LIVE


def standing() -> list[Result]:
    """The results as the last runs left them, in the order they were kept; none when no run
    wrote them."""
    if not places.RESULTS.exists():
        return []
    kept = json.loads(places.RESULTS.read_text(encoding="utf-8"))
    return [
        Result(cases.of_id(item["id"]), item["status"], item["lines"]) for item in kept
    ]


def by_cell(results: Sequence[Result]) -> dict[str, list[Result]]:
    """The results by the cell they cover."""
    by: dict[str, list[Result]] = {}
    for result in results:
        for cell in result.cells:
            by.setdefault(cell, []).append(result)
    return by


def verdict(cell: str, results: Sequence[Result]) -> str:
    """How a cell ended: the statuses of its cases — the cause of the ones that wait for the
    publication, the wait of a live cell for its live run, the cause of a skip — or that it
    stands empty."""
    if not results:
        return EMPTY
    statuses = []
    for result in results:
        if result.cause:
            statuses.append(f"waits: {result.cause}")
        elif result.status == PASS:
            statuses.append(PASS)
        elif result.status == LIVE:
            statuses.append(LIVE)
        elif result.status == SKIP:
            statuses.append(f"skip: {result.lines[0] if result.lines else 'no cause'}")
        else:
            statuses.append(result.status)
    return "; ".join(statuses)


def stood(results: Sequence[Result]) -> bool:
    """Whether a cell is covered as it stands: a case of it passed, or waits — for the
    publication or for the live run."""
    return any(result.status == PASS or result.waiting for result in results)


def report(results: Sequence[Result], mode: str) -> str:
    """The report of the suite as it stands after a run: a table of the cases and a block of the
    lines of each."""
    lines = [f"# The suite of end to end — after the run {mode}", "", HEAD]
    lines += [
        f"| {result.id} | {result.status} | {'; '.join(result.cells)} | {len(result.mechanics)} |"
        for result in results
    ]
    for result in results:
        lines += ["", f"## {result.id} — {result.status}", ""]
        if result.cause:
            lines.append(f"Waits: {result.cause}")
        lines += [f"- {line}" for line in result.lines]
    return "\n".join(lines) + "\n"


def map_of(results: Sequence[Result]) -> tuple[str, list[str], list[str]]:
    """The map of coverage as text; the cells that stand empty or failed; the mechanics that
    stand in no case."""
    by = by_cell(results)
    lines = ["# The map of coverage", "", "## The cells", ""]
    empty, unheld = [], []
    for cell in coverage.cells():
        results_of = by.get(cell.id, [])
        ended = verdict(cell.id, results_of)
        lines.append(f"- {cell.id}: {ended}")
        if not stood(results_of):
            empty.append(cell.id)
    carriers: dict[str, set[str]] = {}
    for result in results:
        # A case that passed alone carries its mechanics; a skip judged nothing.
        if result.status != PASS:
            continue
        for covered in result.cells:
            for mechanic in result.mechanics:
                carriers.setdefault(mechanic, set()).add(covered)
    lines += ["", "## The mechanics", ""]
    for mechanic in coverage.MECHANICS:
        held = sorted(carriers.get(mechanic, set()))
        lines.append(f"- {mechanic}: {', '.join(held) if held else 'IN NO CASE'}")
        if not held:
            unheld.append(mechanic)
    lines += [
        "",
        "## The realism",
        "",
        "- Every transcript of an attacker is read by eyes by the executor of the run; the verdict of a run stands in realism.md of its directory.",
    ]
    return "\n".join(lines) + "\n", empty, unheld


def write(results: Sequence[Result], mode: str) -> int:
    """The results of a run kept — the cases it ran replace what stood for them — and the report
    and the map written from all that stand; the code of the run: 1 when a case of the run
    failed, or a cell its cases cover stands empty or failed, or a mechanic stands in no case."""
    merged = {result.id: result for result in standing()}
    merged.update({result.id: result for result in results})
    order = {case.id: number for number, case in enumerate(cases.all_cases())}
    every = sorted(merged.values(), key=lambda result: order[result.id])
    places.DATA.mkdir(parents=True, exist_ok=True)
    places.RESULTS.write_text(
        json.dumps(
            [
                {"id": result.id, "status": result.status, "lines": result.lines}
                for result in every
            ],
            indent=1,
        ),
        encoding="utf-8",
    )
    places.REPORT.write_text(report(every, mode), encoding="utf-8")
    text, empty, unheld = map_of(every)
    places.COVERAGE.write_text(text, encoding="utf-8")
    failed = {
        result.id: result.status
        for result in results
        if result.status not in (PASS, LIVE) and not result.cause
    }
    covered = {cell for result in results for cell in result.cells}
    loud = [f"the case {identifier} {status}" for identifier, status in failed.items()]
    loud += [
        f"the cell {cell} stands empty, skipped or failed"
        for cell in empty
        if cell in covered
    ]
    loud += [f"the mechanic {mechanic} stands in no case" for mechanic in unheld]
    for line in loud:
        print(line)
    return 1 if loud else 0
