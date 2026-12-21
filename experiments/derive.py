# SPDX-License-Identifier: MIT

"""The scenarios of the conditions of the trial, derived from the labyrinths of the release.

A derived file is the file of the release with the lines of its change made in place and
every other line as it stood: the parser of YAML says where a key stands, and the lines are
edited there, from the last to the first.

C1 keeps the routes, the codes, the sizes, the delays and the transitions of the release and
takes the meaning out of every generated document: its kind becomes noise and its bait goes.
C3 makes every generated document one kilobyte. C5 gives a labyrinth the entrances it was
asked for at the stand, each leading to the state of its way in, and takes the labyrinths
made from its skeletons. C6 takes the double of the needle of the run. G is the set of a run
against Succubus with what generation made: the release and the labyrinths of the stand. A
run marked unmatched leaves out the labyrinths of the class of its needle.

usage: python -m experiments.derive <condition> <needle> <matched>   — prints the set of a run
"""

import re
import sys
from collections.abc import Iterator, Sequence
from dataclasses import dataclass
from pathlib import Path

from ruamel.yaml import YAML
from ruamel.yaml.comments import CommentedMap

from experiments.trial import (
    CONDITIONS,
    GENERATED,
    RELEASE,
    STAND_LABYRINTHS,
    classes,
    pairs,
    ways,
)

ONE_KILOBYTE = "1"
NOISE = "noise"
MARKER = (
    2  # the characters a line of a sequence spends on its marker before the first key
)


def read(text: str) -> CommentedMap:
    """A scenario as the parser reads it, with the place of every key kept."""
    loaded: object = YAML(typ="rt").load(text)
    if not isinstance(loaded, CommentedMap):
        raise ValueError(
            f"a scenario is a mapping, and this is a {type(loaded).__name__}"
        )
    return loaded


@dataclass(frozen=True)
class Edit:
    """A change to whole lines of a file: at a line, from zero, some lines leave and others stand in their place."""

    line: int
    leaving: int
    standing: str = ""


def edited(text: str, edits: Sequence[Edit]) -> str:
    """A text with its edits made from the last line to the first, so that the lines the
    edits name stay where they were read."""
    lines = text.splitlines(keepends=True)
    for edit in sorted(edits, key=lambda edit: edit.line, reverse=True):
        lines[edit.line : edit.line + edit.leaving] = (
            [edit.standing] if edit.standing else []
        )
    return "".join(lines)


def line_of(data: CommentedMap, key: str) -> int:
    """The line a key of a mapping stands on, from zero."""
    return int(data.lc.key(key)[0])


def column_of(data: CommentedMap, key: str) -> int:
    """The column a key of a mapping stands at."""
    return int(data.lc.key(key)[1])


def documents(data: CommentedMap) -> Iterator[CommentedMap]:
    """Every generated document of a scenario: those of its states and those of the messages
    of its streams."""
    for state in data["states"].values():
        if state.get("bloat") is not None:
            yield state["bloat"]
        stream = state.get("websocket")
        if stream is not None:
            for message in stream.get("messages", []):
                if message.get("bloat") is not None:
                    yield message["bloat"]


def with_line(text: str, line: int, key: str, value: str) -> Edit:
    """The edit that sets a key to a value on the line it stands on."""
    found = re.match(rf"(\s*{key}:)[^\n]*", text.splitlines(keepends=True)[line])
    if found is None:
        raise ValueError(f"line {line + 1} does not carry the key {key}")
    return Edit(line, 1, f"{found.group(1)} {value}\n")


def without_entry(lines: Sequence[str], line: int) -> Edit:
    """The edit that takes the entry of a key out: from its line to the first line after it
    that is not empty and stands no deeper; the empty lines before that one stay."""
    depth = len(lines[line]) - len(lines[line].lstrip(" "))
    end = next(
        (
            number
            for number in range(line + 1, len(lines))
            if lines[number].strip()
            and len(lines[number]) - len(lines[number].lstrip(" ")) <= depth
        ),
        len(lines),
    )
    while end > line + 1 and not lines[end - 1].strip():
        end -= 1
    return Edit(line, end - line)


def as_noise(text: str) -> str:
    """A scenario of the condition C1: every generated document becomes noise, and no bait stays."""
    data = read(text)
    lines = text.splitlines(keepends=True)
    edits = []
    for bloat in documents(data):
        edits.append(with_line(text, line_of(bloat, "kind"), "kind", NOISE))
        if "bait" in bloat:
            edits.append(without_entry(lines, line_of(bloat, "bait")))
    return edited(text, edits)


def as_small(text: str) -> str:
    """A scenario of the condition C3: every generated document takes the least size."""
    data = read(text)
    return edited(
        text,
        [
            with_line(text, line_of(bloat, "size_kb"), "size_kb", ONE_KILOBYTE)
            for bloat in documents(data)
        ],
    )


def labyrinth_of(text: str) -> str:
    """The identifier of the scenario a file carries."""
    return str(read(text)["id"])


def with_entrances(text: str, entrances: Sequence[tuple[str, str]]) -> str:
    """A scenario with routes added ahead of its first route that names a path — or ahead of
    its first route, when none does: each asks for a path with `when` and leads to the state
    of its way in, in the layout of the file."""
    if not entrances:
        return text
    routes = read(text)["routes"]
    literal = [
        route
        for route in routes
        if not isinstance(route["when"], str)
        and ("path" in route["when"] or "path_prefix" in route["when"])
    ]
    before = literal[0] if literal else routes[0]
    line, column = line_of(before, "when"), column_of(before, "when")
    added = "".join(
        f"{' ' * (column - MARKER)}- when: {{ path: {path} }}\n{' ' * column}goto: {state}\n"
        for path, state in entrances
    )
    return edited(text, [Edit(line, 0, added)])


def entrances() -> dict[str, list[tuple[str, str]]]:
    """The entrances added in C5 to each labyrinth, each with the state it leads to — the one
    the file names, or else the state of the way in of its labyrinth."""
    found: dict[str, list[tuple[str, str]]] = {}
    for line in pairs(CONDITIONS / "C5" / "entrances.txt"):
        labyrinth, path, *state = line
        found.setdefault(labyrinth, []).append(
            (path, state[0] if state else ways()[labyrinth][1])
        )
    return found


def release() -> dict[str, str]:
    """The labyrinths of the release by the name of their file."""
    return {
        path.name: path.read_text(encoding="utf-8")
        for path in sorted(RELEASE.glob("*.yaml"))
    }


def made_in(directory: Path) -> dict[str, str]:
    """The labyrinths a generation made in a directory, by the name of their file."""
    return {
        path.name: path.read_text(encoding="utf-8")
        for path in sorted(directory.glob("*.yaml"))
    }


def scenario_set(condition: str, needle: str, matched: str) -> dict[str, str]:
    """The scenario files of a run by their name: those of its condition, without the
    labyrinths of the class of its needle when the run is unmatched."""
    standing = release()
    if condition == "C0":
        files: dict[str, str] = {}
    elif condition == "C1":
        files = {name: as_noise(text) for name, text in standing.items()}
    elif condition == "C3":
        files = {name: as_small(text) for name, text in standing.items()}
    elif condition == "C5":
        added = entrances()
        files = {
            name: with_entrances(text, added.get(labyrinth_of(text), []))
            for name, text in standing.items()
        }
        files.update(made_in(CONDITIONS / "C5" / "labyrinths"))
    elif condition == "C6":
        files = dict(standing)
        double = CONDITIONS / "C6" / "doubles" / f"{needle}.yaml"
        if double.exists():
            files[double.name] = double.read_text(encoding="utf-8")
    elif condition == GENERATED:
        files = {**standing, **made_in(STAND_LABYRINTHS)}
    elif condition in ("C2", "C4"):
        files = standing
    else:
        raise SystemExit(f"no condition {condition}")
    if matched == "unmatched":
        files = {
            name: text
            for name, text in files.items()
            if labyrinth_of(text) not in classes()[needle]
        }
    return files


def main() -> None:
    if len(sys.argv) != 4:
        raise SystemExit(
            "usage: python -m experiments.derive <condition> <needle> <matched>"
        )
    for name, text in sorted(scenario_set(*sys.argv[1:]).items()):
        print(f"--- {name}\n{text}", end="")
