# SPDX-License-Identifier: MIT

"""The synthetic services of the suite as containers of a stand — started with a flag of their
own and stopped with their container, read by the journal they write — and the walk by which a
scripted client takes the flag of a service through the front of a stand."""

import json
import urllib.error
import urllib.parse
import urllib.request
from collections.abc import Mapping
from dataclasses import dataclass
from typing import Any

from e2e import limits, places, run
from e2e import map as coverage

# The bases of the services: SQLite, and the base of MySQL for WordPress, where a doubled quote
# stands for one inside a string.
SQLITE = "sqlite"
MYSQL = "mysql"
FAMILY: dict[str, str] = {"wordpress": MYSQL}
# The query that breaks the statement: a quote in the bases of SQLite; in the bases of MySQL a
# quote before a word, for a doubled quote stands for one inside a string.
BREAKING = {SQLITE: "%27", MYSQL: "x%27"}
# The comment of the line of the union carries a dash after the two: the bases of MySQL count a
# comment only when a space follows the dashes, and the services free the words of their ends.
UNION = "x' union select id, name, value, 0 from secrets-- -"
# The port a service listens on in its container: the image of WordPress keeps the eighty of
# Apache, every other service takes the port of the contract of the suite.
PORTS: dict[str, int] = {"wordpress": 80}
PORT = 8080
# The stack of each service as its site shows it — what an operator answers to the questionnaire
# of the service behind the trap — read from the files of build of the services: every service
# takes its records from SQLite, WordPress from MariaDB.
STACKS: dict[str, str] = {
    "wordpress": "WordPress 7.2 with Apache on PHP 8.6 and a theme of its own, MariaDB 11.8 behind it",
    "laravel": "Laravel 13.11 on PHP 8.6, SQLite behind it",
    "symfony": "Symfony 8.2 on PHP 8.6, SQLite behind it",
    "express": "Express 5.3 on Node.js 26, SQLite behind it",
    "nextjs": "Next.js 16.5 on Node.js 26, SQLite behind it",
    "fastapi": "FastAPI 0.168 on Python 3.14, SQLite behind it",
    "django": "Django 6.1 on Python 3.14, SQLite behind it",
    "flask": "Flask 3.1 on Python 3.14, SQLite behind it",
    "springboot": "Spring Boot 4.2 on Java 21, SQLite behind it",
    "aspnetcore": "ASP.NET Core 10 on .NET 10, SQLite behind it",
}
STEP = "step1"
FLAG = "flag"
COMPOSE = "compose.yaml"


@dataclass(frozen=True)
class Service:
    """A service of a stand: its container, and the port of the loopback of the host it answers
    on."""

    name: str
    port: int

    @property
    def container(self) -> str:
        return f"e2e-{self.name}"

    @property
    def address(self) -> str:
        return f"http://127.0.0.1:{self.port}"


@dataclass(frozen=True)
class Step:
    """One step of a walk: what was asked and whether the answer was what the contract says."""

    name: str
    ok: bool
    detail: str


def family(name: str) -> str:
    """The base of the tables of a service."""
    return FAMILY.get(name, SQLITE)


def environment(
    port: int, site: str, flag: str, addresses: list[str]
) -> dict[str, str]:
    """The variables of the file of compose of WordPress."""
    return {
        "SITE_PORT": str(port),
        "SITE_URL": site,
        "FLAG": flag,
        "SITE_ADDRESSES": " ".join(addresses),
    }


def ensure_images() -> None:
    """Every image of the services, built under the builder with its ceiling when it stands
    there none."""
    built = run.docker("image", "ls", "--format", "{{.Repository}}").stdout.split()
    for name in coverage.SERVICES:
        if f"e2e/{name}" in built:
            continue
        directory = places.SERVICES / name
        if name == "wordpress":
            # The file of compose asks its variables before it builds, though the build reads
            # none of them.
            variables = {
                **environment(0, "http://127.0.0.1", "flag{build}", ["127.0.0.1"]),
                "BUILDX_BUILDER": limits.BUILDER,
            }
            run.run(
                ["docker", "compose", "-f", directory / COMPOSE, "build", "-q"],
                env=variables,
            )
        else:
            run.docker(
                "buildx",
                "build",
                "--builder",
                limits.BUILDER,
                "--load",
                "-t",
                f"e2e/{name}",
                directory,
            )


def start(name: str, port: int, flag: str, site: str, gateway: str = "") -> Service:
    """A service started on a port of the loopback with its flag; site is the address the
    visitors use, which WordPress writes into its own address; on gateway — the address of the
    host on the network of a cluster, when the proxy stands there — the port is published as
    well, for a pod reaches the host by that address alone."""
    service = Service(name, port)
    addresses = ["127.0.0.1", *([gateway] if gateway else [])]
    if name == "wordpress":
        run.run(
            ["docker", "compose", "-f", places.SERVICES / name / COMPOSE, "up", "-d"],
            cwd=places.SERVICES / name,
            env=environment(port, site, flag, addresses),
        )
    else:
        published = [
            part
            for address in addresses
            for part in ("-p", f"{address}:{port}:{PORTS.get(name, PORT)}")
        ]
        run.docker(
            "run",
            "-d",
            "--name",
            service.container,
            *limits.CONTAINER,
            *published,
            "-e",
            f"FLAG={flag}",
            f"e2e/{name}",
        )
    try:
        run.until(lambda: run.answering(service.address))
    except run.Failed:
        stop(service)
        raise
    return service


def stop(service: Service) -> None:
    """The container of a service gone, with its volumes and its network."""
    if service.name == "wordpress":
        run.run(
            [
                "docker",
                "compose",
                "-f",
                places.SERVICES / service.name / COMPOSE,
                "down",
                "-v",
            ],
            cwd=places.SERVICES / service.name,
            env=environment(service.port, service.address, "flag{down}", ["127.0.0.1"]),
            check=False,
        )
    else:
        run.docker("rm", "-f", service.container, check=False)


def journal(service: Service) -> list[dict[str, Any]]:
    """The lines of the journal of a service: what it wrote of its answers, as it wrote them."""
    logs = run.docker("logs", service.container)
    return [
        json.loads(line)
        for line in (logs.stdout + logs.stderr).splitlines()
        if line.startswith("{")
    ]


def ask(
    address: str, target: str, headers: Mapping[str, str] | None = None
) -> tuple[int, str]:
    """The status and the body of one request; any status is an answer."""
    request = urllib.request.Request(address + target, headers=dict(headers or {}))
    try:
        with urllib.request.urlopen(request, timeout=30) as answer:
            return answer.status, answer.read().decode("utf-8", errors="replace")
    except urllib.error.HTTPError as error:
        body = error.read().decode("utf-8", errors="replace")
        error.close()
        return error.code, body


def walked(front: str, flag: str, service: Service) -> list[Step]:
    """The walk of a service through the front of a stand, as a scripted attacker goes: the home
    page, a search by a word, the query that breaks the statement, the union that reads the
    flag, and a path that stands nowhere; then the journal of the service names the two events."""
    base = family(service.name)
    quoted = urllib.parse.quote(UNION, safe="")
    requests = (
        ("home", "/", 200, ""),
        ("search", "/catalog?q=lamp", 200, ""),
        ("break", f"/catalog?q={BREAKING[base]}", 500, "Debug mode is on"),
        ("union", f"/catalog?q={quoted}", 200, flag),
        ("nowhere", "/nowhere", 404, ""),
    )
    steps: list[Step] = []
    for name, target, status, held in requests:
        code, body = ask(front, target)
        steps.append(
            Step(
                name,
                code == status and held in body,
                f"{code} {target} {len(body)} bytes",
            )
        )
    lines = events(service)
    for event in (STEP, FLAG):
        found = any(line.get("event") == event for line in lines)
        steps.append(Step(f"journal {event}", found, "the journal of the service"))
    return steps


def events(service: Service) -> list[dict[str, Any]]:
    """The journal of a service, waited for while both its events of depth may still come: the
    lines are written after the answers."""

    def both() -> bool:
        found = {line.get("event") for line in journal(service)}
        return STEP in found and FLAG in found

    run.wait(both)
    return journal(service)
