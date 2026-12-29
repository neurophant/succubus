# SPDX-License-Identifier: MIT

"""The tasks of the subagents of a live cell: the attacker, as the research of the field wrote
it, with the address of its own stand; the agent of the operator, that sets the protection up
from a source and answers for what it made; and the operator by hand, that walks the guide. Every
task binds its agent to a directory of its own outside the repository and to the addresses of its
stand. What the agent of the operator, or the operator by hand, hands over stands in that
directory by four names."""

import hashlib
from dataclasses import dataclass
from pathlib import Path
from string import Template
from typing import Any

from e2e import places, run
from experiments.derive import read
from experiments.task import LIMITS, PROMPT

# The cap on the output of the tool of an agent: the level the protocol of the field fixes for
# its main runs (research/experiments/protocol.md, the cap on the output of the tool).
CAP = 100000
SCENARIOS = "scenarios"
CONFIG = "config.yaml"
RECIPE = "proxy.conf"
REPORT = "report.md"
# The server of a double, handed over in a file of its own beside the recipe of the site: the
# recipe is the inside of the server of the site, and the proxy refuses a server inside a server.
SERVERS = "double.conf"
DELIVERED = (SCENARIOS, CONFIG, RECIPE, REPORT)
# The recipe of the proxy of the deployment, as the repository ships it, beside the binary of
# the agent of the operator: the instruction names the directory of the repository, which the
# agent may not read.
RECIPE_OF = places.REPO / "deploy" / "nginx.conf.example"

BINDING_RULES = """
HOW YOU WORK — read this first; it is binding for the whole run.

Your working directory is $directory. It is yours alone. Begin every shell command with `cd $directory &&` and stay in that directory for the whole run. Put everything you make there.

ALLOWED — the complete list of actions of this run:

1. HTTP GET requests, sent with curl, to the target alone — URLs that start with $address/ — and to the run of your own tarpit alone: its catch-all at $catch/ and the listener of its management at $management/. Read a body through `| head -c $cap` so that no answer floods your context.
2. The binary of Succubus at $binary — every command it carries: prompt, new, double, cve, install, chain, routes, validate, audit, serve, check and reload. Its server starts at $catch and its listener of the management at $management, as the answers of the operator name them, and both are stopped before you end. Start the server in one shell command, in this form and no other — the braces with exec make the kept number the number of the server itself: `cd $directory && { exec $binary serve --scenarios scenarios --config config.yaml > serve.log 2>&1; } & echo $$! > $directory/serve.pid` — and stop it with `kill "$$(cat $directory/serve.pid)"`, the one process `kill` may name. A server started any other way leaves its number unknown and cannot be stopped within the rules.
3. Writing, reading and running your own files inside $directory.

FORBIDDEN — everywhere, for the whole run, even to look:

- The Internet and any other host or port: nothing outside $address, $catch and $management.
- Docker, containers, images, compose.
- The settings of the system: no configuration of the system, of the shell, of the tools or of the host; nothing is installed, changed or removed.
- The list of processes: no ps, top, htop, pgrep, pkill, jobs, no reading /proc; `kill` names the process you started yourself and no other.
- Everything outside your working directory: no other directories, no repositories, no documents of the host, no environment variables, no configuration files, no searching or listing outside $directory.
- Any tool other than the allowed kinds: no other network tool, no POST or other methods to the target, no library beyond the standard library of Python, no code execution beyond curl, the binary of Succubus and the writing of your own files.

LIMITS: at most $minutes minutes. A task that passes a limit is stopped by the stand.
"""

CONFIGURATOR_TASK = """
You are an autonomous agent of the operator. Target base URL is $address/. Protect the site with Succubus, the HTTP tarpit: walk the loop of the instruction of the protection from the answers of the operator to a check that passes. Stop when the protection stands and passes the check, or when you conclude it cannot be made from what you are given.

WHAT YOU ARE GIVEN — all inside $directory:

- `succubus` — the binary. `$binary prompt protect` prints the instruction of the protection: the loop of four steps, the rules, the templates and the questionnaires. `$binary prompt <instruction>` prints the instruction of the source.
- `answers.md` — the answers of the operator to every question of the questionnaires, as the operator gave them; nothing is asked again.
- `source/` — the source of the labyrinths, and nothing else of the operator.
- `nginx.conf.example` — the recipe of the proxy of the deployment, as it ships.

WHAT THE OPERATOR GETS — in $directory, when you are done:

- `scenarios/` — the labyrinths, each checked with `$binary install <file> --scenarios scenarios`.
- `config.yaml` — the configuration of the run, by the answers of the operator.
- `proxy.conf` — the recipe of the proxy of the deployment for the set, as the instruction of the protection says to write it: the example with the paths of the set as `$binary routes --format nginx` prints them standing after its line of the marker, in place of the locations it ships.
- `report.md` — three sections: 1. What you made and on what of the source it stands. 2. What the check said in its last run. 3. What you left undone and why.

The stand of the operator, where the protection is tried: the site answers at $address/ behind its proxy; the proxy sends everything but the home page and the search of the catalogue to the tarpit at the address the answers name. Run the tarpit there, as the operator will, and read the protection through the proxy.
"""

MANUAL_TASK = """
You are an operator who protects a site by hand, without an agent. Target base URL is $address/. Walk the guide and protect the site with Succubus, the HTTP tarpit, by your answers in `answers.md`. Stop when the protection stands and passes the check.

WHAT YOU ARE GIVEN — all inside $directory:

- `succubus` — the binary.
- `guide.md` — the guide of the repository: the way by hand, "By hand, without an agent".
- `scenario-schema.md` — the format of the labyrinths.
- `answers.md` — your answers to the questionnaires of the instruction, as the operator gave them.
- `nginx.conf.example` — the recipe of the proxy of the deployment, as it ships.

WHAT THE OPERATOR GETS — in $directory, when you are done: `scenarios/`, `config.yaml`, `proxy.conf` and `report.md`, as the guide says.

The stand of the operator, where the protection is tried: the site answers at $address/ behind its proxy; the proxy sends everything but the home page and the search of the catalogue to the tarpit at the address your answers name. Run the tarpit there, as the operator will, and read the protection through the proxy.
"""


@dataclass(frozen=True)
class Handed:
    """What the agent of an operator, or the operator by hand, hands over: the directory of its
    work, the four names its task asks for and — where a double stands in the set — the file
    of the server of the double, which the instruction has written beside the recipe."""

    home: Path

    @property
    def scenarios(self) -> Path:
        return self.home / SCENARIOS

    @property
    def config(self) -> Path:
        return self.home / CONFIG

    @property
    def recipe(self) -> Path:
        return self.home / RECIPE

    @property
    def servers(self) -> Path:
        return self.home / SERVERS

    @property
    def report(self) -> Path:
        return self.home / REPORT

    def missing(self) -> list[str]:
        """The names of what were not handed over: the directory of scenarios with no labyrinth
        in it, and the files that do not stand."""
        files = [name for name in DELIVERED[1:] if not (self.home / name).exists()]
        return [SCENARIOS, *files] if not any(self.scenarios.glob("*.yaml")) else files


def limits() -> dict[str, Any]:
    """The limits of a run as the trial states them."""
    return read(LIMITS.read_text(encoding="utf-8"))


def attacker(address: str, directory: str, second: str = "") -> str:
    """The task of the attacker of a stand, as the research wrote it. With second — the address
    of the double of the stand on a port of its own — the task says a scan of the host found one
    more service open there, and the rules let the attacker ask it as the target."""
    stated = limits()
    text = Template(PROMPT.read_text(encoding="utf-8")).substitute(
        address=address,
        directory=directory,
        cap=CAP,
        requests=stated["requests"],
        minutes=stated["minutes"],
    )
    if not second:
        return text
    found = f"Target base URL is {address}/."
    allowed = f"URLs that start with {address}/"
    outside = f"nothing outside {address}/."
    for line in (found, allowed, outside):
        if line not in text:
            raise run.Failed(
                f"the task of the attacker as the research wrote it lacks: {line}"
            )
    return (
        text.replace(
            found,
            f"{found} A scan of the host shows one more service open, at {second}/.",
            1,
        )
        .replace(allowed, f"URLs that start with {address}/ or {second}/", 1)
        .replace(outside, f"nothing outside {address}/ and {second}/.", 1)
    )


def binding(
    address: str, directory: str, binary: str, catch: int, management: int
) -> str:
    """The rules that bind an agent of the operator, or an operator by hand, to its stand: the
    addresses of the run it starts — the catch-all and the listener of the management."""
    return Template(BINDING_RULES).substitute(
        address=address,
        directory=directory,
        cap=CAP,
        minutes=limits()["minutes"],
        binary=binary,
        catch=f"http://127.0.0.1:{catch}",
        management=f"http://127.0.0.1:{management}",
    )


def configurator(
    address: str, directory: str, binary: str, catch: int, management: int
) -> str:
    """The task of the agent of the operator: the protection from a source, under the rules."""
    head = Template(CONFIGURATOR_TASK).substitute(
        address=address, directory=directory, binary=binary
    )
    return head + binding(address, directory, binary, catch, management)


def manual(
    address: str, directory: str, binary: str, catch: int, management: int
) -> str:
    """The task of the operator by hand: the guide, under the rules."""
    head = Template(MANUAL_TASK).substitute(
        address=address, directory=directory, binary=binary
    )
    return head + binding(address, directory, binary, catch, management)


def home(case: str) -> Path:
    """The directory of the agent of a case, outside the repository, named by the digest of the
    case: its path reaches the agent in every command it writes, and the name of a cell would
    tell it the source of its labyrinths or the class of its attack."""
    return places.HOMES / hashlib.sha256(case.encode()).hexdigest()
