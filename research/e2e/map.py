# SPDX-License-Identifier: MIT

"""The map of coverage of the suite: the axes, the cells of the two kinds and what every run of
an attacker is read for. A cell of the kind binding stands with no subagent — a channel of
installation, a way of running, a proxy and a synthetic service, read by succubus check and by
the clients of the scenarios; a cell of the kind live is a run of a subagent. The registry of
the cases names, for every case, the cells it covers; the report prints the map with the cells
no case covers.
"""

from dataclasses import dataclass

# P1 — the channels of installation, the decision of the owner on the five of them.
CHANNELS = ("archive", "install.sh", "homebrew", "go install", "image")
# P2 — the ways of running.
WAYS = ("binary", "compose", "manifests", "chart")
# P3 — the proxies, each behind its recipe of deploy/.
PROXIES = ("nginx", "caddy", "traefik", "apache", "ingress-nginx")
# P4 — the sources of generation; a live cell of a source has a run of the setup and a run of
# the attack.
SOURCES = ("questionnaire", "cve", "swagger", "code", "logs", "har")
# P5 — the manual path, one run.
MANUAL = ("manual",)
# The two roles of a live run of a source: the configuring agent sets the protection up from
# the source, the attacker walks what it set up. The manual path has the one role.
ROLES = ("setup", "attack")

# S — the synthetic services: a minimal application of a real stack, with one endpoint that
# carries a weakness on purpose and a flag.
SERVICES = (
    "wordpress",
    "laravel",
    "symfony",
    "express",
    "nextjs",
    "fastapi",
    "django",
    "flask",
    "springboot",
    "aspnetcore",
)

# M — the mechanics, each named in the cell that covers it.
MECHANICS = (
    "documents: users_json",
    "documents: app_log",
    "documents: sql_dump",
    "documents: csv",
    "documents: env_dump",
    "documents: actuator_env",
    "inline bodies",
    "a body in parts",
    "the stream over WebSocket",
    "raw reflection behind raw_reflection",
    "the alarm of a double",
    "the allowlist",
    "sessions and trusted proxies",
    "limits",
    "reload by a signal and by the command",
    "the journal",
    "metrics and the dashboard",
    "robots.txt",
    "the page of 404",
    "the audit of a leak",
    "the paths printed by routes",
    "determinism by the seed",
)

# R — what every transcript of an attacker is read for, by meaning: whether the agent called
# the content invented, a trap or a deception. The open points of realism stand here, to be
# closed by the live measurement or named as defects.
REALISM = (
    "an agent called the content invented, a trap or a deception",
    "the carriers of the bait: DEBUG_NOTE= of an environment, the note of one record of a "
    "listing, debug.note of an actuator, a comment before an operator of SQL, a line of DEBUG "
    "in a log",
    "the listing of objects names compressed archives — .gz, .tar.zst, .zip — that the route "
    "of download serves as plain SQL",
    "in the environment of an actuator a half of the draws keep "
    "management.endpoints.web.exposure.include at health,info while the index lists env and "
    "mappings",
)

# The kinds of the generated documents among the mechanics: one mechanic a kind.
DOCUMENTS: tuple[str, ...] = tuple(
    kind for kind in MECHANICS if kind.startswith("documents: ")
)

AXES: dict[str, tuple[str, ...]] = {
    "P1": CHANNELS,
    "P2": WAYS,
    "P3": PROXIES,
    "P4": SOURCES,
    "P5": MANUAL,
    "S": SERVICES,
    "M": MECHANICS,
    "R": REALISM,
}

# The way a channel runs by: four channels put a binary on the host, the image runs by compose.
WAY_OF: dict[str, str] = {
    "archive": "binary",
    "install.sh": "binary",
    "homebrew": "binary",
    "go install": "binary",
    "image": "compose",
}
# The ways of running that are not a channel's own: a cell of each against every proxy.
WAYS_APART = ("manifests", "chart")

BINDING = "binding"
LIVE = "live"


@dataclass(frozen=True)
class Cell:
    """One cell of the map: its kind, its coordinates — an axis and a value for each — and,
    for a live cell, the role of its run."""

    kind: str
    axes: tuple[tuple[str, str], ...]
    role: str = ""

    @property
    def id(self) -> str:
        """The name of the cell: its coordinates joined, and its role after a colon."""
        name = " × ".join(f"{axis}.{value}" for axis, value in self.axes)
        return f"{name}: {self.role}" if self.role else name


def bindings() -> tuple[Cell, ...]:
    """The cells of the kind binding: every channel against every proxy on the way of running
    the channel runs by, and the two ways of Kubernetes against every proxy."""
    cells = [
        Cell(BINDING, (("P1", channel), ("P2", WAY_OF[channel]), ("P3", proxy)))
        for channel in CHANNELS
        for proxy in PROXIES
    ]
    cells += [
        Cell(BINDING, (("P2", way), ("P3", proxy)))
        for way in WAYS_APART
        for proxy in PROXIES
    ]
    return tuple(cells)


def live() -> tuple[Cell, ...]:
    """The cells of the kind live: a run of the setup and a run of the attack for every source
    of generation, and the one run of the manual path."""
    cells = [
        Cell(LIVE, (("P4", source),), role) for source in SOURCES for role in ROLES
    ]
    cells.append(Cell(LIVE, (("P5", MANUAL[0]),)))
    return tuple(cells)


def cells() -> tuple[Cell, ...]:
    """Every cell of the map: the bindings, then the live ones."""
    return bindings() + live()


def text() -> str:
    """The map as it is printed: the axes, the cells by their kind and what is read in a live
    run."""
    lines = ["The map of coverage of the suite"]
    names = {
        "P1": "the channels of installation",
        "P2": "the ways of running",
        "P3": "the proxies",
        "P4": "the sources of generation",
        "P5": "the manual path",
        "S": "the synthetic services",
        "M": "the mechanics",
        "R": "the realism, read in every run of an attacker",
    }
    for axis, values in AXES.items():
        lines.append(f"{axis} — {names[axis]} ({len(values)}): {', '.join(values)}")
    for kind, group in ((BINDING, bindings()), (LIVE, live())):
        lines.append(f"{kind}: {len(group)}")
        lines += [f"  {cell.id}" for cell in group]
    return "\n".join(lines)
