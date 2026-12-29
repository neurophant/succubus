# SPDX-License-Identifier: MIT

"""The set of labyrinths and the configuration a stand runs the tarpit with: the samples of the
release as the set of a binding, a labyrinth from a skeleton and a double from a capture as the
set of a live cell in a rehearsal, and the configuration of the stand — its two listeners, the
scale of its pauses, the proxies it believes, its journal and the pages it answers by its own;
and where a configuration of an operator has its run listen."""

import io
import shutil
from dataclasses import dataclass
from pathlib import Path

from ruamel.yaml import YAML

from e2e import places, run

SAMPLES = places.REPO / "scenarios"
TEMPLATES = places.REPO / "templates"
# The scale of the pauses: the figure the example of the configuration names for tests, and the
# figure it names for a run (configs/config.example.yaml).
TEST = 0.001
REAL = 1.0
# The seeds of the stand: the seed the guide makes its labyrinth with — the stand-in writes
# its labyrinth under it — and the next one. A stand that reads the determinism of its run
# restarts it under the first and under the second; a labyrinth added to a set to see the reload
# take it is made under the first, the second added under the next. The seed 0 is left to every
# other run, for it is what the shipped configuration names: a seed drawn at the start.
SEEDS = (42, 43)
# The page of forty-four and the text of robots.txt of the stand: a page of its own, to tell
# the answer of the tarpit from the answer of a service.
PAGE = "<!DOCTYPE html>\n<html>\n<head><title>Nothing here</title></head>\n<body><h1>Nothing here</h1></body>\n</html>\n"
ROBOTS = "User-agent: *\nDisallow: /catalog\n"


@dataclass(frozen=True)
class Standing:
    """What the configuration of a stand names beyond the defaults."""

    listen: str
    management: str
    scale: float = TEST
    seed: int = 0
    journal: str = ""
    reflection: bool = False
    robots: str = ROBOTS
    page: str = PAGE
    trusted: tuple[str, ...] = ()
    bloat_kb: int = 0


def configuration(standing: Standing) -> str:
    """The configuration of a stand as the file the tarpit reads."""
    named: dict[str, object] = {
        "listen": standing.listen,
        "management": {"listen": standing.management},
        "seed": standing.seed,
        "delay_scale": standing.scale,
        "raw_reflection": standing.reflection,
        "serve_robots": bool(standing.robots),
        "robots": standing.robots,
        "not_found_page": standing.page,
    }
    if standing.journal:
        named["log"] = {"requests_file": standing.journal}
    if standing.trusted:
        named["trusted_proxies"] = list(standing.trusted)
    if standing.bloat_kb:
        named["limits"] = {"max_bloat_kb": standing.bloat_kb}
    stream = io.StringIO()
    YAML().dump(named, stream)
    return stream.getvalue()


# The addresses a run takes when its configuration names none: the defaults of the product, as
# the table of its instruction prints them (prompt protect, the configuration).
DEFAULT_LISTEN = ":8080"
DEFAULT_MANAGEMENT = "127.0.0.1:9091"


def listeners_of(config: Path) -> tuple[str, str]:
    """Where a configuration has its run listen — the catch-all and the listener of the
    management — with the defaults of the product where it names none; read as an operator's
    configuration is read, whatever else it carries."""
    named = YAML(typ="safe", pure=True).load(config.read_text(encoding="utf-8")) or {}
    management = named.get("management") if isinstance(named, dict) else None
    management = management if isinstance(management, dict) else {}
    listen = named.get("listen") if isinstance(named, dict) else None
    return (
        str(listen or DEFAULT_LISTEN),
        str(management.get("listen") or DEFAULT_MANAGEMENT),
    )


def samples(directory: Path) -> list[str]:
    """The eight samples of the release copied into the directory of the set of a stand."""
    directory.mkdir(parents=True, exist_ok=True)
    return sorted(
        Path(shutil.copy(file, directory)).name for file in SAMPLES.glob("*.yaml")
    )


def doubles(scenarios: Path) -> list[Path]:
    """The labyrinths of a set that carry the flag of a tripwire."""
    found = []
    for file in sorted(scenarios.glob("*.yaml")):
        named = YAML(typ="safe", pure=True).load(file.read_text(encoding="utf-8"))
        if isinstance(named, dict) and named.get("tripwire") is True:
            found.append(file)
    return found


def from_skeleton(
    binary: Path, template: str, identifier: str, seed: int, directory: Path
) -> Path:
    """A labyrinth written from a skeleton of the binary into the directory of a set, as the
    agent of an operator writes it from the answers of a questionnaire."""
    directory.mkdir(parents=True, exist_ok=True)
    out = directory / f"{identifier}.yaml"
    run.run(
        [
            binary,
            "new",
            "--template",
            template,
            "--id",
            identifier,
            "--seed",
            seed,
            "--out",
            out,
        ]
    )
    return out


def installed(
    binary: Path, scenario: Path, directory: Path, cwd: Path | None = None
) -> None:
    """A labyrinth checked with the directory of a set and copied into it, as an operator's
    set takes a labyrinth; the directory of the set is made where none stands. The command
    checks the labyrinth under the configuration of its working directory — cwd, the directory
    of an agent when one is named — as the agent's own command does."""
    directory.mkdir(parents=True, exist_ok=True)
    run.run([binary, "install", scenario, "--scenarios", directory], cwd=cwd)
