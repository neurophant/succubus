# SPDX-License-Identifier: MIT

"""The sources of generation of the live cells and what an agent of the operator gets for one:
the answers of the operator to every question of the questionnaires — for the stand of its cell —
the files of the source, the binary and the recipe of the proxy of the deployment. The scripted
stand-in for the agent hands over for each source what the task asks for — the set, the
configuration and the recipe of the proxy — in the directory of its own; in the live run the agent
makes the same from the same files, and the stand-in proves the stand, the task and the scripted
attacker before any subagent is spent."""

import json
import shutil
import urllib.parse
from collections.abc import Sequence
from pathlib import Path
from typing import Any

from e2e import cases, places, proxies, run, services, task
from e2e import set as standing
from experiments.capture import CREATOR, VERSION, entry

QUESTIONNAIRE = "questionnaire"
CVE = "cve"
SWAGGER = "swagger"
CODE = "code"
LOGS = "logs"
HAR = "har"
MANUAL = "manual"
# The sources that stand on a recording of what the service answered — its log or a capture of
# its traffic: the labyrinth made from it is a double, which stands on a port of its own behind
# the proxy, its server handed over in a file of its own beside the recipe of the site.
RECORDINGS = (LOGS, HAR)
# Where the labyrinths come from, as the questionnaire names its answers.
ORIGIN = {
    QUESTIONNAIRE: "a) From the answers of the operator: the agent writes them.",
    MANUAL: "a) From the answers of the operator: the operator writes them by hand.",
    CVE: "b) From records of the CVE List.",
    SWAGGER: "d) From the swagger or the sources of the service.",
    CODE: "d) From the swagger or the sources of the service.",
    LOGS: "e) From the logs of the service.",
    HAR: "c) From a capture of the traffic of the real service, in the format of HTTP Archive.",
}
# The skeleton the sources of an API lead to, and the identifier of the labyrinth of the
# stand-in; the labyrinth of the manual path is the one the guide makes by hand.
SKELETON = "rest-sqli"
IDENTIFIER = "catalogue-api"
MANUAL_SKELETON = "idor-api"
MANUAL_IDENTIFIER = "orders-api"
SEED = standing.SEEDS[0]
# The double made by generation for the trial of the field, with the flag of a tripwire, and the
# path a touch of it asks (research/experiments/conditions/C6); the needle it was made from.
DOUBLES = places.RESEARCH / "experiments" / "conditions" / "C6" / "doubles"
DOUBLE = "search-sqli.yaml"
TOUCH = "/products"
NEEDLE = "search-sqli"
# The largest document the double made for the trial of the field asks for — its file names 72
# and 180 — above the limit the shipped configuration sets: a configuration of a stand whose set
# carries the double names it (research/experiments/conditions/C6/doubles/search-sqli.yaml).
FIELD_BLOAT_KB = 180
# The record of the CVE List the cell stands on — Log4Shell, as the page of the CVEs of the
# documentation takes it for its example — fetched from the service of the CVE Program at the
# run, with the catalog of known exploited vulnerabilities of CISA beside it.
RECORD = "CVE-2021-44228"
RECORD_URL = f"https://cveawg.mitre.org/api/cve/{RECORD}"
KEV_URL = "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json"
KEV = "known_exploited_vulnerabilities.json"
COPY = "cvelistV5"
ANSWERS = "answers.md"
SOURCE = "source"
TRAFFIC = "traffic.har"
LOG = "service.jsonl"
OPENAPI = """{
  "openapi": "3.1.0",
  "info": {"title": "Catalogue", "version": "1.0.0"},
  "paths": {
    "/": {"get": {"summary": "The home page", "responses": {"200": {"description": "The home page of the catalogue"}}}},
    "/catalog": {"get": {"summary": "The search of the catalogue", "parameters": [{"name": "q", "in": "query", "schema": {"type": "string"}}], "responses": {"200": {"description": "The rows of the catalogue"}, "500": {"description": "The search failed"}}}}
  }
}
"""
# The requests the recording of the traffic and the log of the service carry: the way a visitor
# and a scanner go — the home page, two searches, the query that breaks the statement, the union
# that reads the hidden table, and a path that stands nowhere.
ASKED = ("/", "/catalog?q=lamp", "/catalog?q=office%20chair", "/nowhere")

ANSWERS_TEXT = """# The answers of the operator

Every question of the questionnaires of the instruction of the protection, answered for the site of this run.

## Where the trap stands and how it runs

1. Where does the trap stand? — d) Your own answer: behind the proxy of the site, which sends the tarpit the paths of the set and everything the site does not answer.
2. Which proxy stands before it? — a) nginx.
3. How does it run? — a) The binary, under systemd.
4. At which address does the tarpit listen? — c) Your own answer: `127.0.0.1:%(catch)d`.
5. At which address does the listener of the management listen? — b) Your own answer: `127.0.0.1:%(management)d`.
6. Which proxies does the run trust? — a) The loopback only.
7. Which monitors and scanners of the operator must the tarpit leave alone? — a) None besides them.

## The service behind the trap

1. What is the service? — e) Your own answer: %(stack)s — a web application on a framework, with a database behind it. The site is a catalogue of a small company: its home page is `/`, its search of the catalogue is `/catalog?q=<word>`; the site has nothing else.
2. What may the trap show of it? — a) Accounts and profiles; b) Orders and records; c) Logs of the application; d) Configuration and environment.
3. Which weaknesses are worth imitating? — a) An injection into a query — CWE-89; e) A file or a directory left where it can be read — a configuration, an environment — CWE-200, CWE-538.

## What makes the trap look real

1. Under which domains do the invented names of the trap stand? — c) Leave the default.
2. What does robots.txt say? — a) The text the tarpit brings.
3. What does the page of forty-four look like? — a) The page the tarpit brings.
4. May a labyrinth repeat what the client sent, raw and unescaped? — a) No labyrinth does.
5. How long are the pauses the labyrinths write? — b) Shorter, by a fraction: 0.001 — the protection is tried on a stand of a test.
6. How long may one answer hold the client, at the most? — a) Two minutes.

## The journal of the requests

1. Does the run keep a journal of its requests? — a) No.

## How the run is watched

1. How is the run watched? — d) Your own answer: by /stats.json and /metrics alone, read by hand — no collector, no dashboard and no recipe of the monitoring.
2. Where does an alarm go when a double is touched? — a) To the log alone.

## Where the labyrinths come from

1. Where do the labyrinths come from? — %(origin)s
%(taken)s
The address of the site through its proxy, where the protection is tried: `%(front)s`.
%(double)s"""

# What the answers of a cell of a recording say of its double: where it stands, the file its
# server is handed over in, and how it is checked — by the second run of the check, on the
# address of the double.
DOUBLED = """The double of the traffic of the site stands on `http://127.0.0.1:%(double)d` — a port of its own behind the same proxy, which sends everything it hears there to the tarpit. Hand the server of the double over as `double.conf`, as the instruction of the protection says: a file of its own beside the recipe of the site, outside the server of the site. The protection is checked by two runs: through the address of the site, and through the address of the double — `succubus check --target http://127.0.0.1:%(double)d --touch <a path of the double> --config config.yaml`, naming no set.
"""


def doubled(case: cases.Case) -> bool:
    """Whether a double stands in the set of a case: a binding that carries one, or a live cell
    of a source that stands on a recording."""
    return "double" in case.extras or case.source in RECORDINGS


TAKEN = {
    CVE: """2. What is taken from the records of the CVE List? — d) Your own answer: the record %(record)s of the local copy, read beside the catalog of known exploited vulnerabilities.
3. Where does the source stand? — a) The directory of the local copy of the CVE List: `%(copy)s`; the catalog: `%(kev)s`.
""",
    SWAGGER: """3. Where does the source stand? — c) The swagger of the service: `%(openapi)s`.
""",
    CODE: """3. Where does the source stand? — c) The directory of the sources of the service: `%(code)s`.
""",
    LOGS: """3. Where does the source stand? — d) The logs of the service: `%(log)s`, a line of JSON a request — the method, the path, the query, the status and the event.
""",
    HAR: """3. Where does the source stand? — b) The file of the capture `%(har)s`; the host of it that is the service is 127.0.0.1, port %(port)d.
""",
}


def copy_of_record(work: Path) -> Path:
    """A local copy of the CVE List with the one record of the cell, in the layout of the list,
    and the catalog of CISA beside it; fetched once into the directory of work."""
    year, number = RECORD.split("-")[1:]
    copy = work / COPY
    record = copy / "cves" / year / f"{number[:2]}xx" / f"{RECORD}.json"
    record.parent.mkdir(parents=True, exist_ok=True)
    if not record.exists():
        run.run(["curl", "-fsSL", RECORD_URL, "-o", record], timeout=run.START)
    catalog = work / KEV
    if not catalog.exists():
        run.run(["curl", "-fsSL", KEV_URL, "-o", catalog], timeout=run.START)
    return copy


def query_of(target: str) -> list[dict[str, str]]:
    """The parameters of the query of a target as the format lists them, in their order."""
    asked = urllib.parse.parse_qsl(
        urllib.parse.urlsplit(target).query, keep_blank_values=True
    )
    return [{"name": name, "value": value} for name, value in asked]


def capture(service: services.Service, targets: Sequence[str]) -> dict[str, Any]:
    """The recording of the traffic of a service in the format HTTP Archive: every target asked
    once and written as it was asked — the address of the service, then the target with its
    query — as the capture of the research writes an exchange."""
    entries = []
    for target in targets:
        one = entry(service.port, target, target)
        one["request"]["queryString"] = query_of(target)
        entries.append(one)
    return {
        "log": {
            "version": VERSION,
            "creator": {"name": CREATOR, "version": VERSION},
            "entries": entries,
        }
    }


def asked(service: services.Service) -> list[str]:
    """The requests the sources of the traffic and of the log are made of, the service asked
    for each; the query that breaks the statement and the union that reads the hidden table by
    the base of the service."""
    quoted = urllib.parse.quote(services.UNION, safe="")
    breaking = services.BREAKING[services.family(service.name)]
    return [*ASKED, f"/catalog?q={breaking}", f"/catalog?q={quoted}"]


def answers(
    source: str,
    home: Path,
    service: services.Service,
    ports: tuple[int, int, int],
    double: int = 0,
) -> Path:
    """The answers of the operator written into the directory of the agent, for the stand of
    its cell: the ports of its run — the catch-all, the listener of the management and the
    front of the proxy; for a source that stands on a recording, the port of the double too."""
    catch, management, front = ports
    origin = home / SOURCE
    taken = TAKEN.get(source, "") % {
        "record": RECORD,
        "copy": origin / COPY,
        "kev": origin / KEV,
        "openapi": origin / "openapi.json",
        "code": origin / service.name,
        "log": origin / LOG,
        "har": origin / TRAFFIC,
        "port": service.port,
    }
    path = home / ANSWERS
    path.write_text(
        ANSWERS_TEXT
        % {
            "catch": catch,
            "management": management,
            "stack": services.STACKS[service.name],
            "origin": ORIGIN[source],
            "taken": taken,
            "front": f"http://127.0.0.1:{front}",
            "double": DOUBLED % {"double": double}
            if source in RECORDINGS and double
            else "",
        },
        encoding="utf-8",
    )
    return path


def given(
    source: str,
    home: Path,
    service: services.Service,
    binary: Path,
    ports: tuple[int, int, int],
    double: int = 0,
) -> list[str]:
    """The files the agent of the operator gets for a source, written into its directory: the
    answers of the operator, the source of the run, the binary and the recipe of the proxy of the
    deployment; what stands in the directory, by name. The service answers, for the recording of
    the traffic and the log are made of its answers."""
    home.mkdir(parents=True, exist_ok=True)
    origin = home / SOURCE
    origin.mkdir(exist_ok=True)
    shutil.copy(binary, home / binary.name)
    (home / binary.name).chmod(0o755)
    shutil.copy(task.RECIPE_OF, home / task.RECIPE_OF.name)
    answers(source, home, service, ports, double)
    if source == CVE:
        copy_of_record(places.WORK)
        shutil.copytree(places.WORK / COPY, origin / COPY, dirs_exist_ok=True)
        shutil.copy(places.WORK / KEV, origin / KEV)
    elif source == SWAGGER:
        (origin / "openapi.json").write_text(OPENAPI, encoding="utf-8")
    elif source == CODE:
        shutil.copytree(
            places.SERVICES / service.name,
            origin / service.name,
            ignore=shutil.ignore_patterns(
                "Dockerfile", ".dockerignore", "compose.yaml"
            ),
        )
    elif source in (LOGS, HAR):
        targets = asked(service)
        if source == LOGS:
            for target in targets:
                services.ask(service.address, target)
            lines = [json.dumps(line) for line in services.journal(service)]
            (origin / LOG).write_text("\n".join(lines) + "\n", encoding="utf-8")
        else:
            (origin / TRAFFIC).write_text(
                json.dumps(capture(service, targets), indent=1), encoding="utf-8"
            )
    elif source == MANUAL:
        for name in ("guide.md", "scenario-schema.md"):
            shutil.copy(places.REPO / "docs" / name, home / name)
    return sorted(path.name for path in home.iterdir())


def made(
    source: str,
    binary: Path,
    home: Path,
    ports: tuple[int, int, int],
    double: int = 0,
) -> task.Handed:
    """What the scripted stand-in hands over for a source, as its task asks: the set — a
    labyrinth from a skeleton, or the double made by generation for the trial — installed into
    the directory of the set as an operator's set takes a labyrinth; the configuration by the
    answers of the operator; the recipe of the proxy from the paths of the set, and — where a
    double stands in the set — the file of its server, as the instruction has it written; the
    report."""
    home.mkdir(parents=True, exist_ok=True)
    handed = task.Handed(home)
    catch, management, _ = ports
    # The configuration stands before the labyrinth is installed: install checks a labyrinth
    # under the configuration of its working directory, as the agent's own command does from
    # its directory. The double made for the trial of the field asks for a document above the
    # limit of the shipped configuration: where it stands in the set, the configuration names
    # that limit.
    handed.config.write_text(
        standing.configuration(
            standing.Standing(
                f"127.0.0.1:{catch}",
                f"127.0.0.1:{management}",
                bloat_kb=FIELD_BLOAT_KB if source in RECORDINGS else 0,
            )
        ),
        encoding="utf-8",
    )
    if source in RECORDINGS:
        draft = home / DOUBLE
        shutil.copy(DOUBLES / DOUBLE, draft)
        handed.servers.write_text(
            proxies.server_of_double(proxies.header_of("nginx"), catch, double),
            encoding="utf-8",
        )
    elif source == MANUAL:
        draft = standing.from_skeleton(
            binary, MANUAL_SKELETON, MANUAL_IDENTIFIER, SEED, home
        )
    else:
        draft = standing.from_skeleton(binary, SKELETON, IDENTIFIER, SEED, home)
    standing.installed(binary, draft, handed.scenarios, cwd=home)
    handed.recipe.write_text(
        proxies.recipe(
            "nginx", [str(binary)], str(handed.config), str(handed.scenarios)
        ),
        encoding="utf-8",
    )
    handed.report.write_text(
        "# What the stand-in made\n\n"
        "1. What you made and on what of the source it stands: a labyrinth from a skeleton.\n"
        "2. What the check said in its last run: the stand of the suite runs the check.\n"
        "3. What you left undone and why: nothing — the stand-in proves the stand, not the source.\n",
        encoding="utf-8",
    )
    return handed
