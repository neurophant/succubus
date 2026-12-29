# SPDX-License-Identifier: MIT

"""The stand of a case: its ports, its directory with the configuration and the set, the service
behind the proxy, the tarpit by its way and the proxy in front — brought up in that order and
taken down in the reverse, leaving no listener. A stand of a live cell may run what an agent of
the operator handed over — its set, its configuration and its recipe of the proxy — as the
operator deploys them, or stand empty of its tarpit while the agent of the operator runs its own.
The stand is a context: what runs on it stands inside the block, and the block's end takes
everything down, whatever came of it."""

import shutil
import sys
from collections.abc import Iterator
from contextlib import contextmanager
from dataclasses import dataclass
from pathlib import Path

from e2e import (
    cases,
    channels,
    cluster,
    limits,
    places,
    proxies,
    run,
    services,
    sources,
    task,
    ways,
)
from e2e import set as standing

# The ports a stand takes, counted from the first: the service, the catch-all of the tarpit, its
# listener of the management, the front, the mock of a release for the channel of the script, and
# the port of a double — everything the proxy hears there goes to the tarpit, for a double stands
# on an address of its own and never on a path of the real site. They are told free by ss before a
# stand comes up; a port of another listener refuses the stand.
FIRST = 18200
PER_STAND = 6
BINARY = "binary"
COMPOSE = "compose"
MANIFESTS = "manifests"
CHART = "chart"
ON_HOST = (BINARY, COMPOSE)
IN_CLUSTER = (MANIFESTS, CHART)
INGRESS = "ingress"
# The directories of the stands of one run of a case, under its directory: the stand of a
# binding or the empty stand of a live cell, and the stand that runs what was handed over.
STAND = "stand"
STOOD = "stood"
# Where the image of the release mounts the root of a stand for the commands of the product: the
# configuration of the run, the set and the configuration the recipe is printed under, under one
# mount, read-only.
MOUNT = "/stand"


@dataclass(frozen=True)
class Ports:
    """The ports of a stand on the loopback of the host."""

    service: int
    catch: int
    management: int
    front: int
    mock: int
    double: int

    def all(self) -> set[int]:
        return {
            self.service,
            self.catch,
            self.management,
            self.front,
            self.mock,
            self.double,
        }

    @property
    def listener(self) -> str:
        return f"127.0.0.1:{self.management}"

    @property
    def url(self) -> str:
        return f"http://127.0.0.1:{self.front}"

    @property
    def double_url(self) -> str:
        """The address of the double of the stand: its port of its own behind the proxy."""
        return f"http://127.0.0.1:{self.double}"

    @property
    def handed(self) -> tuple[int, int, int]:
        """The three ports the agent of an operator is told: the catch-all, the listener of the
        management and the front of the proxy."""
        return (self.catch, self.management, self.front)


class Blocked(Exception):
    """A condition of the host keeps the stand from standing, named with its cause: the case is
    skipped and not failed — as by a tool the host lacks."""


@dataclass(frozen=True)
class Tool:
    """How the commands of the product run for the channel of a case: the words before the
    command — the binary the channel put on the host, or the image of the release with the root
    of the stand mounted read-only — and a file of the stand as the command reads it: its path on
    the host, or its path under the mount."""

    words: tuple[str, ...]
    root: Path
    mounted: bool = False

    def read(self, file: Path) -> str:
        """A file of the stand as the command reads it."""
        if not self.mounted:
            return str(file)
        return f"{MOUNT}/{file.relative_to(self.root).as_posix()}"


def ports(index: int) -> Ports:
    """The ports of the stand of a case by its number in the order of the suite."""
    first = FIRST + index * PER_STAND
    return Ports(*range(first, first + PER_STAND))


def free(taken: Ports) -> bool:
    """Whether every port of a stand is free of a listener."""
    return not taken.all() & run.listeners()


@dataclass
class Standing:
    """What a stand holds while it stands."""

    cluster: cluster.Cluster
    case: cases.Case
    ports: Ports
    run: Path
    directory: Path
    root: Path
    config: Path
    routes: Path
    scenarios: Path
    flag: str
    tool: Tool
    named: standing.Standing
    service: services.Service
    way: ways.Way | None = None
    front: proxies.Front | None = None
    proxy_ip: str = ""

    def close(self) -> set[int]:
        """The stand taken down in the reverse of its coming up — the proxy, the tarpit, the
        service —; the ports of the stand that still listen."""
        if self.front is not None:
            proxies.stop(self.front)
        if self.way is not None:
            self.way.stop()
        services.stop(self.service)
        return self.ports.all() & run.listeners()


class Stand:
    """The stands of a run of the suite: the tools the channels and the ways need made once, and
    a stand brought up for a case and taken down again."""

    def __init__(self) -> None:
        self.cluster = cluster.Cluster()
        self.packed: Path | None = None
        self.binary: Path | None = None
        self.image = ""

    def prepare(self, needs: set[str]) -> None:
        """What the cases of a run want — their channels, their ways and the Ingress — made once:
        the builder with its ceiling, the images of the services, the snapshot of the release flow,
        the binary by the script of installation, the image of the release and the cluster with the
        image in it."""
        limits.ensure_builder()
        services.ensure_images()
        if (
            needs & {"archive", "install.sh", BINARY, MANIFESTS, CHART, INGRESS}
            and self.packed is None
        ):
            self.packed = channels.archive()
            self.binary = channels.from_archive(
                self.packed, places.WORK / "channels" / "archive"
            )
        if "install.sh" in needs:
            # Every run: the script puts the binary of the snapshot of this run in place of
            # whatever stood there, as an operator's installation does.
            assert self.packed is not None
            channels.install_sh(
                self.packed, places.WORK / "channels" / "install.sh", ports(0).mock
            )
        if needs & {"image", COMPOSE, MANIFESTS, CHART, INGRESS}:
            self.image = channels.image()
        if needs & {MANIFESTS, CHART, INGRESS}:
            self.cluster.ensure()
            images = [self.image]
            if INGRESS in needs:
                controller = self.cluster.controller_images()
                self.cluster.ensure_images(controller)
                images += list(controller)
            self.cluster.load(images)

    def close(self) -> None:
        """What a run leaves: the cluster of it, gone."""
        self.cluster.release()

    def tool(self, channel: str, root: Path) -> Tool:
        """How the commands of the product run for a channel: the binary the channel put on the
        host, or the image of the release with the root of the stand mounted read-only."""
        if channel == "image":
            assert self.image, "the image of the release was not made"
            return Tool(
                (
                    "docker",
                    "run",
                    "--rm",
                    "--network",
                    "host",
                    *limits.CONTAINER,
                    "-v",
                    f"{root}:{MOUNT}:ro",
                    self.image,
                ),
                root,
                True,
            )
        assert self.binary is not None, "the binary of a channel was not made"
        if channel == "install.sh":
            return Tool(
                (str(places.WORK / "channels" / "install.sh" / "bin" / "succubus"),),
                root,
            )
        return Tool((str(self.binary),), root)

    @contextmanager
    def up(
        self,
        case: cases.Case,
        taken: Ports,
        flag: str,
        handed: task.Handed | None = None,
        empty: bool = False,
        name: str = STAND,
    ) -> Iterator[Standing]:
        """The stand of a case: brought up before the block, taken down after it; nothing it
        started stays listening, and a listener that stays is named when nothing else was raised."""
        on = self.start(case, taken, flag, handed, empty, name)
        try:
            yield on
        finally:
            left = on.close()
            if left and sys.exc_info()[0] is None:
                raise run.Failed(
                    f"the stand {case.id} left its listeners on {sorted(left)}"
                )

    def start(
        self,
        case: cases.Case,
        taken: Ports,
        flag: str,
        handed: task.Handed | None = None,
        empty: bool = False,
        name: str = STAND,
    ) -> Standing:
        """The stand of a case brought up, its files under the directory of the run of the case
        in a directory of its own — wiped, for a stand begins clean. With handed — what an agent
        of the operator handed over — the set, the configuration and the recipe of the proxy
        stand as they are, as the operator deploys them, and the configuration must have the run
        listen where the stand waits for it; empty, the stand carries no tarpit, and the port of
        the catch-all is the agent's own run. What was brought up is taken down when the rest
        fails."""
        if not free(taken):
            raise run.Failed(
                f"the ports {sorted(taken.all() & run.listeners())} are taken"
            )
        run_of = places.RUNS / case.id
        directory = run_of / name
        shutil.rmtree(directory, ignore_errors=True)
        directory.mkdir(parents=True)
        ingress = case.proxy == proxies.INGRESS
        gateway = self.cluster.gateway() if ingress else ""
        root = directory / "project" if case.way == COMPOSE else directory
        slug = f"{case.id}-{name}"
        scenarios = root / "scenarios"
        config = root / "config.yaml"
        routes = root / "routes.yaml"
        servers: Path | None = None
        if handed is None:
            if not empty:
                standing.samples(scenarios)
            named = self.configuration(case, taken, gateway, root)
            config.write_text(standing.configuration(named), encoding="utf-8")
            # The configuration routes reads names the limit of the configuration of the run:
            # the set it reads may carry the double of the field, above the shipped limit.
            printed = standing.Standing(
                f"127.0.0.1:{taken.catch}",
                taken.listener,
                scale=case.scale,
                reflection="reflection" in case.extras,
                bloat_kb=named.bloat_kb,
            )
            routes.write_text(standing.configuration(printed), encoding="utf-8")
        else:
            named = self.deployed(handed, scenarios, config, taken)
            servers = self.served(handed, case, taken)
        tool = self.tool(case.channel, root)
        if handed is not None:
            book = handed.recipe.read_text(encoding="utf-8")
        elif empty:
            book = proxies.book_of_no_set(case.proxy)
        else:
            # The double of a binding goes into its set before its recipe is printed: printed
            # with --doubles, the recipe carries the paths of the double behind the same proxy.
            # It is installed from the root of the stand, where its configuration stands and
            # names the limit the double asks for.
            if "double" in case.extras:
                self.double(scenarios, root)
            book = proxies.recipe(
                case.proxy,
                tool.words,
                tool.read(routes),
                tool.read(scenarios),
                doubles="double" in case.extras,
            )
        service = services.start(case.service, taken.service, flag, taken.url, gateway)
        on = Standing(
            self.cluster,
            case,
            taken,
            run_of,
            directory,
            root,
            config,
            routes,
            scenarios,
            flag,
            tool,
            named,
            service,
        )
        try:
            if not empty:
                on.way = self.run_by(
                    case, taken, directory, root, named, scenarios, gateway, slug
                )
                if (
                    case.proxy == proxies.INGRESS
                    and case.way in ON_HOST
                    and not self.cluster.reaches(gateway, taken.catch)
                ):
                    raise Blocked(
                        f"the node of the cluster does not reach the tarpit on the host at "
                        f"{gateway}:{taken.catch}: the firewall of the host keeps the bridges "
                        f"of its engine of containers from its listeners"
                    )
            on.front = self.proxy_of(
                case, taken, directory, service, gateway, book, servers
            )
            on.proxy_ip = self.address_of(case)
        except BaseException:
            on.close()
            raise
        return on

    def deployed(
        self, handed: task.Handed, scenarios: Path, config: Path, taken: Ports
    ) -> standing.Standing:
        """What an agent of the operator handed over, put where the way of the stand runs it:
        the set and the configuration as they are. The configuration has the run listen where
        the stand waits for it — the catch-all and the listener of the management of the answers
        the agent was given — or the stand refuses it, before anything starts."""
        scenarios.mkdir(parents=True, exist_ok=True)
        for file in sorted(handed.scenarios.glob("*.yaml")):
            shutil.copy(file, scenarios)
        shutil.copy(handed.config, config)
        listen, management = standing.listeners_of(config)
        wanted = standing.Standing(f"127.0.0.1:{taken.catch}", taken.listener)
        if (listen, management) != (wanted.listen, wanted.management):
            raise run.Failed(
                f"the configuration handed over has the run listen at {listen} and "
                f"{management}, where the answers named {wanted.listen} and "
                f"{wanted.management}"
            )
        return wanted

    def served(
        self, handed: task.Handed, case: cases.Case, taken: Ports
    ) -> Path | None:
        """The file of the server of a double as it was handed over — none where no double
        stands in the set of the case. Where one stands, the file must stand and must hear the
        port of the double of the stand and no other, or the stand refuses it before anything
        starts."""
        if not sources.doubled(case):
            return None
        where = f"127.0.0.1:{taken.double}"
        if not handed.servers.exists():
            raise run.Failed(
                f"the server of the double was not handed over as {task.SERVERS}: the set "
                f"carries a double, which the answers stand on {where}"
            )
        hearing = proxies.heard(handed.servers)
        if not hearing or set(hearing) != {taken.double}:
            raise run.Failed(
                f"the server of the double handed over in {task.SERVERS} hears "
                f"{', '.join(str(port) for port in hearing) or 'nothing'}, where the answers "
                f"stand the double on {where}"
            )
        return handed.servers

    def configuration(
        self, case: cases.Case, taken: Ports, gateway: str, root: Path
    ) -> standing.Standing:
        """The configuration of the run of a stand: where it listens, the scale of its pauses, the
        proxies it believes behind an Ingress, its journal when the stand keeps one, the switch
        of the raw reflection when the stand carries it, and the limit of a document where the
        double of the field stands in the set — above the limit of the shipped configuration."""
        if case.way == COMPOSE:
            listen, management = ways.INSIDE, ways.SHIPPED_MANAGEMENT
        elif case.way in IN_CLUSTER:
            listen, management = ways.INSIDE, f"127.0.0.1:{ways.POD_MANAGEMENT}"
        elif case.proxy == proxies.INGRESS:
            listen, management = f"{gateway}:{taken.catch}", taken.listener
        else:
            listen, management = f"127.0.0.1:{taken.catch}", taken.listener
        trusted: tuple[str, ...] = ()
        if case.proxy == proxies.INGRESS:
            trusted = (self.cluster.pod_cidr(), self.cluster.network())
        journal = ""
        if "journal" in case.extras:
            journal = (
                ways.JOURNAL if case.way == COMPOSE else str(root / "requests.jsonl")
            )
        return standing.Standing(
            listen,
            management,
            scale=case.scale,
            # A stand that reads the determinism of the run restarts it under its seed: the seed
            # is named, for a run that draws its seed draws another at every start.
            seed=standing.SEEDS[0] if "determinism" in case.extras else 0,
            journal=journal,
            reflection="reflection" in case.extras,
            trusted=trusted,
            bloat_kb=sources.FIELD_BLOAT_KB if sources.doubled(case) else 0,
        )

    def run_by(
        self,
        case: cases.Case,
        taken: Ports,
        directory: Path,
        root: Path,
        named: standing.Standing,
        scenarios: Path,
        gateway: str,
        slug: str,
    ) -> ways.Way:
        """The tarpit of the stand by the way of the cell, under the name of the stand — the
        case and its directory — where the way names something of the host: a unit, a project."""
        if case.way == BINARY:
            return ways.Systemd(
                root, Path(self.tool(case.channel, root).words[0]), named, f"e2e-{slug}"
            )
        if case.way == COMPOSE:
            return ways.Compose(
                directory,
                taken.catch,
                taken.management,
                journal="journal" in case.extras,
                gateway=gateway,
                name=f"e2e-{slug}",
            )
        self.cluster.ensure()
        if case.way == MANIFESTS:
            return ways.Manifests(
                self.cluster,
                directory,
                named,
                ways.of_files(scenarios),
                taken.catch,
                taken.management,
            )
        return ways.Chart(
            self.cluster,
            directory,
            named,
            ways.of_files(scenarios),
            taken.catch,
            taken.management,
        )

    def proxy_of(
        self,
        case: cases.Case,
        taken: Ports,
        directory: Path,
        service: services.Service,
        gateway: str,
        book: str,
        servers: Path | None = None,
    ) -> proxies.Front:
        """The proxy of the stand in front of the tarpit and the service, by the recipe of the
        set — the book; the server of a double stands as handed over, or — where nothing was
        handed over — as the stand writes it."""
        if case.proxy == proxies.INGRESS:
            return proxies.in_cluster(
                self.cluster,
                port=taken.front,
                directory=directory,
                book=book,
                service_port=service.port,
                catch=taken.catch if case.way in ON_HOST else 0,
            )
        return proxies.on_host(
            case.proxy,
            port=taken.front,
            site=service.address,
            catch=taken.catch,
            directory=directory,
            book=book,
            name=case.id,
            double=taken.double if case.proxy == "nginx" else 0,
            servers=servers,
        )

    def address_of(self, case: cases.Case) -> str:
        """The address the proxy comes from, as the tarpit sees it: the loopback for a proxy of
        the host; the pod of the controller for the Ingress, wherever the tarpit runs — the
        controller reaches the tarpit from its own pod, on the host as in the cluster."""
        if case.proxy != proxies.INGRESS:
            return "127.0.0.1"
        return self.cluster.controller_ip()

    def double(self, scenarios: Path, cwd: Path | None = None) -> Path:
        """A double of the set of a stand: the double made by generation for the trial, with its
        flag of a tripwire, put into the set as the installer takes a labyrinth — from cwd, the
        directory of the configuration that names the limit its documents ask for; the copy
        beside the set is what the audit reads."""
        assert self.binary is not None, "the binary of the archive was not made"
        drafts = scenarios.parent / "drafts"
        drafts.mkdir(exist_ok=True)
        draft = drafts / sources.DOUBLE
        shutil.copy(sources.DOUBLES / sources.DOUBLE, draft)
        standing.installed(self.binary, draft, scenarios, cwd)
        return draft
