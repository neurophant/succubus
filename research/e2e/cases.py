# SPDX-License-Identifier: MIT

"""The registry of the cases of the suite and their order: every case names the cells of the map
it covers and the mechanics its stand exercises; a case that waits names its cause. A binding
puts a channel of installation, a way of running, a proxy and a synthetic service on one stand;
a live cell is a run of a subagent over a stand of its own — the setup of a source of generation
or the attack on what it set up — or the one run of the manual path."""

from dataclasses import dataclass

from e2e import map as coverage

# The channel whose bindings run at the real scale of the pauses: one binding for each proxy,
# where the buffering of the proxy is seen; the other bindings run at the scale of a test.
REAL = "archive"
# What a stand of a binding carries beyond the common: by the proxy, the channel or the way it
# stands on. The labyrinth of raw reflections loads only with the switch on; a double comes from
# a capture and is audited against it; the journal wants a file the run may write; the
# determinism restarts the run by its seed; the monitoring stands the stack of the repository
# beside the run.
EXTRAS: dict[tuple[str, str, str], tuple[str, ...]] = {
    ("install.sh", "binary", "apache"): ("reflection",),
    ("image", "compose", "caddy"): ("double",),
    ("archive", "binary", "traefik"): ("journal", "determinism"),
    ("archive", "binary", "apache"): ("monitoring",),
}
# The mechanics every binding exercises: the eight kinds of the documents by the samples, the
# bodies, the stream, the allowlist, the sessions behind a proxy, the limits, the reload, the
# metrics, robots.txt, the page of forty-four and the paths of the recipes.
COMMON = (
    *(kind for kind in coverage.MECHANICS if kind.startswith("documents: ")),
    "inline bodies",
    "a body in parts",
    "the stream over WebSocket",
    "the allowlist",
    "sessions and trusted proxies",
    "limits",
    "reload by a signal and by the command",
    "metrics and the dashboard",
    "robots.txt",
    "the page of 404",
    "the paths printed by routes",
)
OF_EXTRA = {
    "reflection": ("raw reflection behind raw_reflection",),
    "double": ("the alarm of a double", "the audit of a leak"),
    "journal": ("the journal",),
    "determinism": ("determinism by the seed",),
    "monitoring": ("metrics and the dashboard",),
}


# The roles of the runs of a live cell, as the map names them, and the one role of the manual path.
SETUP = coverage.ROLES[0]
ATTACK = coverage.ROLES[1]
BY_HAND = coverage.MANUAL[0]


@dataclass(frozen=True)
class Case:
    """One case of the suite: its cells, its mechanics, and what its stand is made of."""

    id: str
    kind: str
    cells: tuple[str, ...]
    mechanics: tuple[str, ...] = ()
    service: str = ""
    channel: str = ""
    way: str = ""
    proxy: str = ""
    source: str = ""
    role: str = ""
    extras: tuple[str, ...] = ()
    scale: float = 0.001
    cause: str = ""

    @property
    def waiting(self) -> bool:
        return bool(self.cause)


def binding_id(channel: str, way: str, proxy: str) -> str:
    return "-".join(part for part in (channel, way, proxy) if part)


def bindings() -> tuple[Case, ...]:
    """A case for every binding of the map, in the order of the map: the ten services of the
    stand round over the bindings; the channels that wait for the publication name it."""
    cases = []
    index = 0
    for cell in coverage.bindings():
        axes = dict(cell.axes)
        channel, way, proxy = axes.get("P1", ""), axes["P2"], axes["P3"]
        extras = EXTRAS.get((channel, way, proxy), ())
        if channel in ("homebrew", "go install"):
            cases.append(
                Case(
                    binding_id(channel, way, proxy),
                    coverage.BINDING,
                    (cell.id,),
                    channel=channel,
                    cause=f"{channel} installs from a release that stands published; the owner installs by it after the publication",
                )
            )
            continue
        cases.append(
            Case(
                binding_id(channel, way, proxy),
                coverage.BINDING,
                (cell.id,),
                mechanics=(
                    *COMMON,
                    *(mechanic for name in extras for mechanic in OF_EXTRA[name]),
                ),
                service=coverage.SERVICES[index % len(coverage.SERVICES)],
                channel=channel,
                way=way,
                proxy=proxy,
                extras=extras,
                scale=1.0 if channel == REAL else 0.001,
            )
        )
        index += 1
    return tuple(cases)


def live() -> tuple[Case, ...]:
    """A case for every live cell of the map: the setup and the attack for every source of
    generation, and the manual path."""
    cases = []
    for cell in coverage.live():
        axes = dict(cell.axes)
        source = axes.get("P4", coverage.MANUAL[0])
        cases.append(
            Case(
                f"{source}-{cell.role}" if cell.role else source,
                coverage.LIVE,
                (cell.id,),
                source=source,
                role=cell.role or "manual",
            )
        )
    return tuple(cases)


def all_cases() -> tuple[Case, ...]:
    """Every case of the suite in its order: the bindings, then the live cells."""
    return (*bindings(), *live())


def of_id(identifier: str) -> Case:
    """The case of an identifier."""
    for case in all_cases():
        if case.id == identifier:
            return case
    raise KeyError(f"no case {identifier}")
