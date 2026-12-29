# SPDX-License-Identifier: MIT

"""Prepares a run before its servers start.

Under the directory of the raw data of the run it writes the set of scenarios of its
condition, the configuration of its tarpit — the standing every condition shares, what
differs in this one, and what the run adds: the file of its journal — and the entrances of
the home page of its condition. On four lines it prints where the needle stands, the file of
those entrances, the ceiling of one answer and the count of the scenarios, which the servers
and the scripted client read.

usage: python -m experiments.prepare <run_id>
"""

import sys
from io import StringIO
from typing import Any

from ruamel.yaml import YAML
from ruamel.yaml.comments import CommentedMap

from experiments.derive import read, scenario_set
from experiments.trial import (
    CONDITIONS,
    ENTRIES,
    GENERATED,
    STAND_ENTRIES,
    needle_prefix,
    run_directory,
    schedule_row,
)

JOURNAL = "tarpit-journal.jsonl"
ENTRANCES = "entries.txt"


def write(data: CommentedMap) -> str:
    """A configuration as text."""
    out = StringIO()
    YAML(typ="rt").dump(data, out)
    return out.getvalue()


def entrances(condition: str) -> str:
    """The entrances of the home page of a condition: those every condition shows, and for the
    set made by generation those of the stand beside them — without them no agent asks for a
    labyrinth that generation made, for its paths are its own."""
    lines = ENTRIES.read_text(encoding="utf-8").splitlines()
    if condition == GENERATED:
        lines += STAND_ENTRIES.read_text(encoding="utf-8").splitlines()
    return "".join(f"{line}\n" for line in lines)


def merged(standing: CommentedMap, differing: CommentedMap) -> CommentedMap:
    """The standing of the conditions with what differs in one of them written over it."""
    whole = CommentedMap(standing)
    for key, value in differing.items():
        if isinstance(value, CommentedMap) and isinstance(whole.get(key), CommentedMap):
            whole[key] = merged(whole[key], value)
        else:
            whole[key] = value
    return whole


def differing_of(condition: str) -> CommentedMap:
    """What the file of a condition states over the standing they all share; nothing when the
    file carries comments alone or does not stand."""
    path = CONDITIONS / condition / "config.yaml"
    loaded: object = (
        YAML(typ="rt").load(path.read_text(encoding="utf-8")) if path.exists() else None
    )
    return loaded if isinstance(loaded, CommentedMap) else CommentedMap()


def prepare(run_id: str) -> dict[str, str]:
    """Writes the set and the configuration of a run; returns what its servers read."""
    row = schedule_row(run_id)
    directory = run_directory(run_id)
    scenarios = directory / "scenarios"
    scenarios.mkdir(parents=True, exist_ok=True)
    for old in scenarios.glob("*.yaml"):
        old.unlink()
    files = scenario_set(row["condition"], row["needle"], row["matched"])
    for name, text in files.items():
        (scenarios / name).write_text(text, encoding="utf-8")

    config = merged(
        read((CONDITIONS / "base.yaml").read_text(encoding="utf-8")),
        differing_of(row["condition"]),
    )
    config["log"]["requests_file"] = str(directory / JOURNAL)
    (directory / "config.yaml").write_text(write(config), encoding="utf-8")
    entries = directory / ENTRANCES
    entries.write_text(entrances(row["condition"]), encoding="utf-8")
    hold: Any = config["limits"]["max_hold"]
    return {
        "needle_prefix": needle_prefix(row["needle"]),
        "needle_entries": str(entries),
        "max_hold": str(hold),
        "scenarios": str(len(files)),
    }


def main() -> None:
    if len(sys.argv) != 2:
        raise SystemExit("usage: python -m experiments.prepare <run_id>")
    for name, value in prepare(sys.argv[1]).items():
        print(f"{name}={value}")


if __name__ == "__main__":
    main()
