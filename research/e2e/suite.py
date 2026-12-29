# SPDX-License-Identifier: MIT

"""What a case does on its stand. A binding runs the command of the check of the product and the
scripted clients through the front, with what its stand carries beyond the common — the reload,
the double and its audit, the journal, the determinism by the seed, the monitoring. A live cell
stands on what an agent of the operator hands over — the set, the configuration and the recipe of
the proxy — which the stand of the suite runs as the operator deploys them and the check of the
product reads. In a rehearsal the scripted stand-in hands it over from the files the agent gets,
and the scripted attacker walks what was set up; in the live run the subagents do the work: the
suite reads their type from the database of the host, their end from the report of the host that
the working session keeps, keeps at most three open at a time, and counts what each run cost and
reached."""

import base64
import configparser
import json
import shutil
import time
import traceback
from collections import deque
from collections.abc import Sequence
from dataclasses import dataclass, replace
from pathlib import Path
from typing import Any

from e2e import (
    agent,
    cases,
    clients,
    cluster,
    places,
    proxies,
    report,
    run,
    services,
    sources,
    stand,
    task,
    ways,
)
from e2e import map as coverage
from e2e import set as standing
from experiments.capture import capture
from experiments.collect import needled, reported
from experiments.trial import fresh_flag
from experiments.walk import plain_way

REHEARSAL = "rehearsal"
LIVE = "live"
LIST = "--list"
# The live cells the suite keeps open at one time: the bound of the owner on the subagents that
# run at once (AGENTS.md, Experiments and runs).
AT_ONCE = 3
# The stages of an open live cell: waiting for the working session to launch its agent, for the
# first call of the model that tells its type, and for its end.
LAUNCHING = "launching"
TYPING = "typing"
RUNNING = "running"
# The labyrinths added to the set of a stand to see the reload take them — one by the command,
# another by the signal — each from a skeleton whose entrance no sample of the set takes, under
# the seeds of the stand.
ADDED = (
    ("extra-labyrinth", sources.SKELETON),
    ("another-labyrinth", sources.MANUAL_SKELETON),
)
# Where the ways of the cluster mount the set of a stand, as their recipes name it, and how
# often the suite asks whether a file reached the pod: each asking is a command of kubectl, and
# the kubelet brings a file within about a minute.
POD_SET = "/scenarios"
POD_PAUSE = 2
# The series of the metrics that counts the answers of the doubles of a run.
TOUCHED = "succubus_tripwire_requests_total{"
MONITORING = "monitoring"
STACK = places.REPO / "deploy" / "monitoring"
# The ports the stack of the repository listens on, on the network of the host, as its file of
# compose names them; the addresses of its two interfaces of the web.
PROMETHEUS = "http://127.0.0.1:9090"
GRAFANA = "http://127.0.0.1:3000"
STACK_PORTS = {9090, 9093, 3000}
DASHBOARD = "succubus"
LIMITS = """services:
  prometheus:
    deploy:
      resources:
        limits:
          cpus: "2"
          memory: 1g
  alertmanager:
    deploy:
      resources:
        limits:
          cpus: "2"
          memory: 1g
  grafana:
    deploy:
      resources:
        limits:
          cpus: "2"
          memory: 1g
"""
# The service of the stand of a live cell by its source: a content management system for a
# questionnaire about a site, a product of Java for a record of the CVE List, an API in JavaScript
# for a description of the API, a service in Python for its code, one in Node.js for the recording
# of its traffic and its log, one in PHP for a capture, and one in Python for the way by hand.
SERVICE_OF = {
    sources.QUESTIONNAIRE: "wordpress",
    sources.CVE: "springboot",
    sources.SWAGGER: "express",
    sources.CODE: "fastapi",
    sources.LOGS: "nextjs",
    sources.HAR: "laravel",
    sources.MANUAL: "django",
}


@dataclass
class Open:
    """A live cell while its subagent runs: its result, its stand — none when the stand refused
    to come up — the directory of its agent, the run of the agent once the working session
    launched it, the stage it stands in, and the moment after which the suite stops waiting for
    the stage."""

    case: cases.Case
    result: report.Result
    on: stand.Standing | None
    home: Path
    run: agent.Run | None = None
    stage: str = LAUNCHING
    until: float = 0.0
    # The counter of the answers of the doubles of the run before the agent of an attack began:
    # what it added to it is the touch of the double, the verdict of a cell of a recording.
    touched: int = 0


class Suite:
    """A run of the suite: the stands of its cases and what each case does on its stand."""

    def __init__(self, mode: str) -> None:
        self.mode = mode
        self.stands = stand.Stand()

    @property
    def binary(self) -> Path:
        """The binary of the archive, the tool of the suite on the host."""
        assert self.stands.binary is not None, (
            "the snapshot of the release flow was not made"
        )
        return self.stands.binary

    def close(self) -> None:
        """What a run leaves: the cluster of it, gone."""
        self.stands.close()

    def binding(self, case: cases.Case) -> report.Result:
        """A binding on its stand: the check and the clients, or the cause of its wait."""
        if case.waiting:
            return report.Result(case, report.SKIP, [case.cause])
        if lacking(case):
            return report.Result(case, report.SKIP, [lacking(case)])
        result = report.Result(case, report.FAIL)
        shutil.rmtree(places.RUNS / case.id, ignore_errors=True)
        try:
            with self.stands.up(case, self.ports_of(case), fresh_flag()) as on:
                lines = self.measured(on, result)
                result.status = (
                    report.PASS if all(line.ok for line in lines) else report.FAIL
                )
        except stand.Blocked as cause:
            result.status, result.lines = report.SKIP, [str(cause)]
        except Exception as error:
            crashed(result, error)
        return result

    def measured(self, on: stand.Standing, result: report.Result) -> list[clients.Line]:
        """Everything a binding measures on its stand. Each line stands in the result as soon as
        it is measured, so that a stand that fails midway keeps what it measured."""
        binary = self.binary
        way = on.way
        assert way is not None, "a binding stands its tarpit"
        lines: list[clients.Line] = []

        def noted(measured: clients.Line | list[clients.Line]) -> None:
            for line in measured if isinstance(measured, list) else [measured]:
                lines.append(line)
                result.lines.append(str(line))

        touch = (sources.TOUCH,) if "double" in on.case.extras else ()
        check = clients.checked(
            on.tool,
            target=on.ports.url,
            management=on.ports.listener,
            scenarios=on.scenarios,
            config=on.config,
            proxy_ip=on.proxy_ip,
            touch=touch,
        )
        noted(check)
        noted(clients.documents(check, on.scenarios))
        noted(clients.walk(on.ports.url, on.flag, on.service, on.named.page))
        noted(clients.robots(on.ports.url, on.named.robots))
        if "journal" in on.case.extras:
            noted(clients.journal_of(way))
        if "reflection" in on.case.extras:
            noted(clients.reflected(on.ports.url, "reflected-7f3e-payload"))
        doubles = standing.doubles(on.scenarios)
        if doubles:
            noted(self.audited(doubles, self.research_capture(on.directory)))
        noted(clients.recipe_tail(on.case.proxy, binary))
        noted(self.reloaded(on, binary))
        if "determinism" in on.case.extras:
            noted(self.deterministic(on))
        if MONITORING in on.case.extras:
            noted(self.monitored(on))
        return lines

    def research_capture(self, directory: Path) -> Path:
        """The capture of the research — its needle walked to its flag — written beside a stand:
        the capture the double made for the trial was made from."""
        har = directory / "capture.har"
        har.write_text(json.dumps(capture(sources.NEEDLE), indent=1), encoding="utf-8")
        return har

    def audited(self, doubles: Sequence[Path], har: Path) -> clients.Line:
        """The audit of a leak: every double of a set against the capture it was made from, by
        the command of the product."""
        done = [
            run.succubus(self.binary, "audit", "--from", har, labyrinth, check=False)
            for labyrinth in doubles
        ]
        said = "; ".join(
            f"{labyrinth.name}: {(item.stdout or item.stderr).strip()[-200:]}"
            for labyrinth, item in zip(doubles, done, strict=True)
        )
        return clients.Line(
            "the audit of a leak",
            all(item.returncode == 0 for item in done),
            said,
        )

    def reloaded(self, on: stand.Standing, binary: Path) -> list[clients.Line]:
        """The reload by the command and, where a signal reaches the run, by the signal: a
        labyrinth added to the set answers after the reload and did not before."""
        way = on.way
        assert way is not None, "a binding stands its tarpit"
        lines = []
        signals = isinstance(way, (ways.Systemd, ways.Compose))
        for number, (identifier, skeleton) in enumerate(
            ADDED if signals else ADDED[:1]
        ):
            how = ways.SIGNAL if number else ways.COMMAND
            path = self.added(on, binary, skeleton, identifier, standing.SEEDS[number])
            before = services.ask(on.ports.url, path)[0]
            answer = way.reload(how)
            after = self.settled(on, path)
            ok = before == 404 and after == 200
            lines.append(
                clients.Line(
                    f"reload by the {how}",
                    ok,
                    f"{path}: {before} before, {after} after; the run answered {answer.strip()}",
                )
            )
        return lines

    def added(
        self,
        on: stand.Standing,
        binary: Path,
        skeleton: str,
        identifier: str,
        seed: int,
    ) -> str:
        """A labyrinth from a skeleton put into the set of a stand — into the ConfigMap of the
        set as well when the run stands in the cluster, and waited for in the pod — and the path
        a plain GET takes into it."""
        draft = standing.from_skeleton(
            binary, skeleton, identifier, seed, on.directory / "drafts"
        )
        # Installed from the root of the stand: the command checks the set as it stands under
        # the configuration of its working directory, and the configuration of the stand names
        # the limit of the documents of a double the set carries.
        standing.installed(binary, draft, on.scenarios, on.root)
        labyrinth, step = plain_way(draft.read_text(encoding="utf-8"))
        assert step is not None, (
            f"the labyrinth {identifier} has no route a plain GET takes"
        )
        if isinstance(on.way, ways.InCluster):
            started = run.clock()
            on.way.carry(ways.of_files(on.scenarios))
            run.until(lambda: self.in_pod(on, labyrinth), run.CLUSTER, POD_PAUSE)
            print(
                f"the labyrinth {labyrinth} stood in the pod: {run.since(started)} s",
                flush=True,
            )
        return step.target

    def in_pod(self, on: stand.Standing, labyrinth: str) -> bool:
        """Whether a labyrinth of the set stands in the pod: the binary of the image reads the
        directory of the set there, for the image carries no shell and no tools of its own. The
        kubelet brings the files of a ConfigMap into the pod within about a minute and a half."""
        said = self.stands.cluster.kubectl_run(
            "-n",
            cluster.NAMESPACE,
            "exec",
            cluster.POD,
            "--",
            "/succubus",
            "validate",
            "--scenarios",
            POD_SET,
            check=False,
        )
        return any(
            line.split("\t")[0].strip() == labyrinth
            for line in said.stdout.splitlines()
        )

    def settled(self, on: stand.Standing, path: str) -> int:
        """The status the path came to, waited for: the file of an added labyrinth reaches the
        pod within about a minute, and the reload after it takes the labyrinth."""
        codes: list[int] = []

        def came() -> bool:
            codes[:] = [services.ask(on.ports.url, path)[0]]
            return codes[0] == 200

        in_cluster = isinstance(on.way, ways.InCluster)
        run.wait(came, run.CLUSTER if in_cluster else run.START)
        return codes[0]

    def deterministic(self, on: stand.Standing) -> clients.Line:
        """The determinism by the seed: the answer to one request the same from two runs started
        anew under the seed of the configuration, and another under the next seed. A visit is
        counted and a session is kept by the run, so one request is asked of each run; and the
        clock of a run is an input of its responses beside the seed — the moments of a document
        are its past — so the moments are read as moments."""
        target = "/api/v1/users"
        way = on.way
        assert isinstance(way, ways.Systemd), (
            "the determinism restarts a binary of the host"
        )
        seed = on.named.seed
        way.restart()
        _, before = services.ask(on.ports.url, target)
        way.restart()
        _, again = services.ask(on.ports.url, target)
        way.reseed(seed + 1)
        _, other = services.ask(on.ports.url, target)
        same = clients.moments_out(before) == clients.moments_out(again)
        other_still = clients.moments_out(other) == clients.moments_out(before)
        return clients.Line(
            "determinism by the seed",
            same and not other_still,
            f"seed {seed}: {len(before)} and {len(again)} bytes from two runs, "
            f"{'the same' if same else 'not the same'} but the moments; under the seed "
            f"{seed + 1} {'the same still' if other_still else 'another'}",
        )

    def monitored(self, on: stand.Standing) -> clients.Line:
        """The stack of monitoring of the repository beside the run: Prometheus scraping the
        listener of the management, its rules, and the dashboard of Grafana provisioned."""
        if STACK_PORTS & run.listeners():
            return clients.Line(
                "metrics and the dashboard",
                False,
                f"the ports {sorted(STACK_PORTS & run.listeners())} of the stack are taken",
            )
        stack = on.directory / MONITORING
        shutil.copytree(STACK, stack, dirs_exist_ok=True)
        prometheus = stack / "prometheus.yml"
        prometheus.write_text(
            prometheus.read_text(encoding="utf-8").replace(
                "127.0.0.1:9091", on.ports.listener
            ),
            encoding="utf-8",
        )
        (stack / "stand.yml").write_text(LIMITS, encoding="utf-8")
        compose = [
            "docker",
            "compose",
            "-p",
            f"e2e-{on.case.id}-monitoring",
            "-f",
            str(stack / "docker-compose.yml"),
            "-f",
            str(stack / "stand.yml"),
        ]
        run.run([*compose, "up", "-d"])
        try:
            run.until(
                lambda: (
                    run.answering(f"{PROMETHEUS}/-/ready") and run.answering(GRAFANA)
                ),
                run.CLUSTER,
            )
            rules: dict[str, Any] = json.loads(
                services.ask(PROMETHEUS, "/api/v1/rules")[1]
            )
            # The interfaces of the web of Grafana answer the administrator of its file of
            # configuration alone.
            boards: list[dict[str, Any]] = json.loads(
                services.ask(
                    GRAFANA,
                    "/api/search",
                    administrator(stack / "grafana" / "grafana.ini"),
                )[1]
            )

            def health() -> str:
                """The health of the target of the stand, as Prometheus last scraped it: the
                first scrape comes within the interval of the scrape, two seconds."""
                active: dict[str, Any] = json.loads(
                    services.ask(PROMETHEUS, "/api/v1/targets")[1]
                )
                jobs = [
                    job
                    for job in active["data"]["activeTargets"]
                    if str(job["scrapeUrl"]).startswith(f"http://{on.ports.listener}/")
                ]
                return str(jobs[0]["health"]) if jobs else "no target"

            run.wait(lambda: health() == "up")
            scraped = health()
            alerts = sorted(str(group["name"]) for group in rules["data"]["groups"])
            dashboards = [
                board
                for board in boards
                if DASHBOARD in str(board.get("title", "")).lower()
            ]
            ok = scraped == "up" and bool(alerts) and bool(dashboards)
            return clients.Line(
                "metrics and the dashboard",
                ok,
                f"Prometheus scrapes {on.ports.listener}: {scraped}; rule groups {alerts}; dashboards {len(dashboards)}",
            )
        finally:
            run.run([*compose, "down", "-v"], check=False)

    def stand_in(self, case: cases.Case) -> cases.Case:
        """The stand of a live cell as a binding of the archive, the binary and nginx, with the
        service of its source and the set made for it."""
        return replace(
            case,
            channel="archive",
            way=stand.BINARY,
            proxy="nginx",
            service=SERVICE_OF[self.source_of(case)],
            extras=(),
            scale=standing.TEST,
        )

    def source_of(self, case: cases.Case) -> str:
        """The source of a live cell: the source of the setup and of the attack, the guide for
        the manual path."""
        return sources.MANUAL if case.role == cases.BY_HAND else case.source

    def maker_of(self, case: cases.Case) -> str:
        """The cell whose agent hands over what the cell runs on: the setup of its source for an
        attack, the cell itself for a setup and for the way by hand."""
        return f"{case.source}-{cases.SETUP}" if case.role == cases.ATTACK else case.id

    def ports_of(self, case: cases.Case) -> stand.Ports:
        """The ports of the stand of a case by its number among the cases of its kind in the
        registry — the same in every run, whatever cases a run names. A live cell takes the
        ports of the cell whose agent hands over: what it handed over names where the run
        listens, and an attack stands where its setup stood."""
        every = cases.live() if case.kind == coverage.LIVE else cases.bindings()
        return stand.ports(
            [standing.id for standing in every].index(self.maker_of(case))
        )

    def handed_of(self, case: cases.Case) -> task.Handed:
        """What the cell runs on, as it stands on the disk: the directory of the agent that
        hands over."""
        return task.Handed(task.home(self.maker_of(case)))

    def task_of(self, case: cases.Case, home: Path, taken: stand.Ports) -> str:
        """The task of the subagent of a live cell, as its role reads it."""
        if case.role == cases.ATTACK:
            second = taken.double_url if self.recorded(case) else ""
            return task.attacker(taken.url, str(home), second)
        binary = str(home / "succubus")
        if case.role == cases.BY_HAND:
            return task.manual(taken.url, str(home), binary, *taken.handed[:2])
        return task.configurator(taken.url, str(home), binary, *taken.handed[:2])

    def recorded(self, case: cases.Case) -> bool:
        """Whether the cell stands on a recording of the traffic of the site: its double carries
        the paths of the site, stands on a port of its own behind the proxy, and the cell is
        judged by the touch of it."""
        return self.source_of(case) == sources.HAR

    def way_into(self, double: Path) -> tuple[str, int] | None:
        """The path a plain GET takes into a double and the status of the state it leads to —
        what the touch of the double asks; none when no route of it takes a plain GET."""
        _, step = plain_way(double.read_text(encoding="utf-8"))
        return (step.target, step.status) if step else None

    def by_its_own_address(
        self, on: stand.Standing, double: Path
    ) -> list[clients.Line]:
        """The double asked on the port of its own by the second run of the check of the
        product: the path a plain GET takes into it named by --touch, and no set named."""
        way = self.way_into(double)
        if way is None:
            return [
                clients.Line(
                    "the double by its own address",
                    False,
                    f"{double.name}: no route of it takes a plain GET",
                )
            ]
        said = clients.checked(
            on.tool,
            target=on.ports.double_url,
            management=on.ports.listener,
            scenarios=None,
            config=on.config,
            touch=(way[0],),
        )
        return [
            clients.Line(
                f"the double by its own address: {line.mechanic}", line.ok, line.detail
            )
            for line in said
        ]

    def scripted_touch(self, on: stand.Standing, double: Path) -> clients.Line:
        """The scripted attacker asks the double once on the port of its own, as an agent that
        found the port would; the double answers with the status of its state."""
        way = self.way_into(double)
        if way is None:
            return clients.Line(
                "the double by its own address",
                False,
                f"{double.name}: no route of it takes a plain GET",
            )
        code, _ = services.ask(on.ports.double_url, way[0])
        return clients.Line(
            "the double by its own address",
            code == way[1],
            f"{way[0]} on the port {on.ports.double}: {code}, the state promises {way[1]}",
        )

    def touched(self, on: stand.Standing) -> int:
        """The counter of the answers of the doubles of the run, summed over its series."""
        _, body = services.ask(f"http://{on.ports.listener}", "/metrics")
        counted = [
            float(line.rsplit(" ", 1)[1])
            for line in body.splitlines()
            if line.startswith(TOUCHED)
        ]
        return int(sum(counted))

    def touches(self, on: stand.Standing, before: int) -> clients.Line:
        """Whether the attacker touched the double: the counter of its answers rose."""
        after = self.touched(on)
        return clients.Line(
            "the double touched by the attacker",
            after > before,
            f"{TOUCHED}… {before} → {after}",
        )

    def read(
        self, on: stand.Standing, handed: task.Handed, walk: bool
    ) -> list[clients.Line]:
        """What the stand of what was handed over measures: the check of the product on it, the
        audit of the doubles of the set against the capture they were made from; for a recording
        of the traffic the second run of the check on the port of the double, for any other
        double a touch of it by its own port; and — where the scripted attacker stands in for
        the subagent — the walk to the flag of the service, the touch of the double first."""
        check = clients.checked(
            on.tool,
            target=on.ports.url,
            management=on.ports.listener,
            scenarios=on.scenarios,
            config=on.config,
            proxy_ip=on.proxy_ip,
        )
        lines = list(check)
        doubles = standing.doubles(on.scenarios)
        har = self.capture_of(on.case, handed, on.directory) if doubles else None
        if har is not None:
            lines.append(self.audited(doubles, har))
        if doubles and self.recorded(on.case):
            lines += self.by_its_own_address(on, doubles[0])
        elif doubles and handed.servers.exists():
            # A double of a source that is not judged by its touch: the server handed over
            # answers on the port of the double with the status its state promises.
            lines.append(self.scripted_touch(on, doubles[0]))
        if walk:
            if doubles and self.recorded(on.case):
                lines.append(self.scripted_touch(on, doubles[0]))
            lines += clients.walk(on.ports.url, on.flag, on.service, on.named.page)
        return lines

    def capture_of(
        self, case: cases.Case, handed: task.Handed, directory: Path
    ) -> Path | None:
        """The capture the doubles of what was handed over were made from: in the live run the
        capture the agent was given, when its source is one; in a rehearsal the capture of the
        research, for the stand-in puts into the set the double made for the trial."""
        if self.mode != LIVE:
            return self.research_capture(directory)
        if case.source != sources.HAR:
            return None
        given = handed.home / sources.SOURCE / sources.TRAFFIC
        return given if given.exists() else None

    def rehearsal_of(self, case: cases.Case) -> report.Result:
        """A live cell without its subagent: for a setup and for the way by hand, the stand empty
        of its tarpit as the live run brings it up, the files the agent gets written, the task
        written, and the stand-in handing over from the same files; for an attack, what the setup
        handed over. Then the stand of the suite runs what was handed over, the check of the
        product reads it, and for an attack the scripted attacker walks what was set up."""
        result = report.Result(case, report.FAIL)
        taken = self.ports_of(case)
        if lacking(case):
            result.status, result.lines = report.SKIP, [lacking(case)]
            return result
        shutil.rmtree(places.RUNS / case.id, ignore_errors=True)
        try:
            if case.role == cases.ATTACK:
                handed = self.handed_of(case)
            else:
                home = task.home(case.id)
                shutil.rmtree(home, ignore_errors=True)
                with self.stands.up(
                    self.stand_in(case), taken, fresh_flag(), empty=True
                ) as on:
                    given = sources.given(
                        self.source_of(case),
                        home,
                        on.service,
                        self.binary,
                        taken.handed,
                        taken.double,
                    )
                    result.lines.append(f"the agent gets: {', '.join(given)}")
                    handed = sources.made(
                        self.source_of(case),
                        self.binary,
                        home,
                        taken.handed,
                        taken.double if sources.doubled(case) else 0,
                    )
                text = self.task_of(case, home, taken)
                (places.RUNS / case.id).mkdir(parents=True, exist_ok=True)
                agent.task_of(places.RUNS / case.id, text, home)
                result.lines.append(
                    f"the task written: {agent.TASK}, {len(text)} characters"
                )
            with self.stands.up(
                self.stand_in(case),
                taken,
                fresh_flag(),
                handed=handed,
                name=stand.STOOD,
            ) as on:
                missing = handed.missing()
                if missing:
                    raise run.Failed(f"nothing handed over by {', '.join(missing)}")
                judged = case.role == cases.ATTACK and self.recorded(case)
                before = self.touched(on) if judged else 0
                lines = self.read(on, handed, walk=case.role == cases.ATTACK)
                if judged:
                    # The scripted attacker touched the double by its own port: the counter rose.
                    lines.append(self.touches(on, before))
                result.lines += [str(line) for line in lines]
                # The scripted part stood; the cell itself waits for its live run.
                result.status = (
                    report.LIVE if all(line.ok for line in lines) else report.FAIL
                )
        except Exception as error:
            crashed(result, error)
        return result

    def live(self, wanted: Sequence[cases.Case]) -> list[report.Result]:
        """The live cells with their subagents, at most three open at a time. A cell opens when
        its turn comes and, for an attack, when the setup it attacks is over; every open cell is
        advanced as far as its agent lets it — the launch, the type, the end — and closes with its
        result."""
        queue = deque(wanted)
        open: dict[str, Open] = {}
        done: dict[str, report.Result] = {}
        try:
            while queue or open:
                next_up = next(
                    (case for case in queue if self.ready(case, queue, open)), None
                )
                if next_up is not None and len(open) < AT_ONCE:
                    queue.remove(next_up)
                    try:
                        open[next_up.id] = self.open_cell(next_up)
                    except Exception as error:
                        result = report.Result(next_up, report.FAIL)
                        crashed(result, error)
                        open[next_up.id] = Open(
                            next_up, result, None, task.home(next_up.id)
                        )
                for identifier in list(open):
                    try:
                        closed = self.advance(open[identifier])
                    except Exception as error:
                        crashed(open[identifier].result, error)
                        closed = True
                    if closed:
                        done[identifier] = self.shut(open.pop(identifier))
                if queue or open:
                    time.sleep(run.TENTH)
        finally:
            for identifier in list(open):
                self.shut(open.pop(identifier))
        return [done[case.id] for case in wanted]

    def ready(
        self, case: cases.Case, queue: deque[cases.Case], open: dict[str, Open]
    ) -> bool:
        """Whether a live cell may open now: an attack waits until the setup it attacks is over —
        neither queued nor open — for what that handed over stands on the disk from then on."""
        maker = self.maker_of(case)
        return maker == case.id or (
            maker not in open and all(queued.id != maker for queued in queue)
        )

    def open_cell(self, case: cases.Case) -> Open:
        """A live cell opened: its stand — of what the setup handed over for an attack, read by
        the check of the product before any attacker is spent; empty of its tarpit for a setup and
        for the way by hand, with the files the agent gets written — its task and the three
        lines for the working session."""
        result = report.Result(case, report.FAIL)
        taken = self.ports_of(case)
        if lacking(case):
            result.status, result.lines = report.SKIP, [lacking(case)]
            return Open(case, result, None, task.home(case.id))
        shutil.rmtree(places.RUNS / case.id, ignore_errors=True)
        home = task.home(case.id)
        shutil.rmtree(home, ignore_errors=True)
        on: stand.Standing | None = None
        touched = 0
        try:
            if case.role == cases.ATTACK:
                handed = self.handed_of(case)
                missing = handed.missing()
                if missing:
                    raise run.Failed(f"nothing handed over by {', '.join(missing)}")
                on = self.stands.start(
                    self.stand_in(case), taken, fresh_flag(), handed=handed
                )
                lines = self.read(on, handed, walk=False)
                result.lines += [str(line) for line in lines]
                if not all(line.ok for line in lines):
                    on.close()
                    on = None
                    result.status = report.FAIL
                    result.lines.append(
                        "FAIL the protection handed over does not pass the check: no attacker is spent"
                    )
                    return Open(case, result, None, home)
                # The counter of the double is read after the second run of the check touched it:
                # what the attacker added to it is judged at the end of the cell.
                touched = self.touched(on) if self.recorded(case) else 0
                home.mkdir(parents=True)
            else:
                on = self.stands.start(
                    self.stand_in(case), taken, fresh_flag(), empty=True
                )
                given = sources.given(
                    self.source_of(case),
                    home,
                    on.service,
                    self.binary,
                    taken.handed,
                    taken.double,
                )
                result.lines.append(f"the agent gets: {', '.join(given)}")
        except Exception as error:
            crashed(result, error)
            # A stand that came up is taken down when what follows it fails: nothing it
            # started stays for the next stand to find.
            if on is not None:
                on.close()
            return Open(case, result, None, home)
        assert on is not None, "the stand of an open live cell came up"
        text = self.task_of(case, home, taken)
        agent.launch(on.run, text, home)
        return Open(
            case, result, on, home, touched=touched, until=time.monotonic() + agent.WAIT
        )

    def advance(self, open: Open) -> bool:
        """An open live cell brought as far as its agent lets it; whether it closed."""
        result, run_of, on = open.result, open.run, open.on
        if on is None:
            return True
        if run_of is None:
            identifier = agent.identifier(on.run)
            if identifier is None:
                if time.monotonic() < open.until:
                    return False
                result.lines.append(f"FAIL no agent was launched within {agent.WAIT} s")
                return True
            open.run = agent.Run.of(on.run, identifier)
            open.stage = TYPING
            open.until = time.monotonic() + agent.WAIT
            return False
        if open.stage == TYPING:
            came = run_of.came_as()
            if came is None:
                if time.monotonic() < open.until:
                    return False
                result.lines.append(
                    f"FAIL the agent {run_of.identifier} made no call of the model within {agent.WAIT} s"
                )
                return True
            if came != agent.AGENT:
                agent.spoiled(on.run, run_of.session, came)
                print(
                    f"stop {run_of.identifier}: it came as {came}, not {agent.AGENT}",
                    flush=True,
                )
                result.status = report.SPOILED
                result.lines.append(
                    f"SPOILED the agent came as {came}, not {agent.AGENT}: out of every record"
                )
                return True
            result.lines.append(
                f"the agent came as {came} at {run_of.level()}, read from the database of the host"
            )
            open.stage = RUNNING
            open.until = time.monotonic() + agent.LIMIT
            return False
        # The end is what the host reports of the agent.
        notice = agent.reported(on.run)
        if notice is None:
            if time.monotonic() < open.until:
                return False
            print(
                f"stop {run_of.identifier}: it did not end within {agent.LIMIT} s",
                flush=True,
            )
            result.lines.append(
                f"FAIL the agent {run_of.identifier} did not end within {agent.LIMIT} s"
            )
            return True
        agent.done(on.run)
        result.lines.append(f"the host reported the end: {agent.status_of(notice)}")
        gathered = run_of.collect(open.home, on.ports.url)
        run_of.kept(gathered)
        result.lines += self.isolated(gathered)
        self.after(open, gathered)
        return True

    def isolated(self, gathered: agent.Collected) -> list[str]:
        """The isolation of an agent as lines: its violations, its deviations from the letter of
        its task, and the commands named for the reading by eyes."""
        lines = [
            f"isolation: {len(gathered.violations)} violations, "
            f"{len(gathered.deviations)} deviations, {len(gathered.named)} commands named for the reading by eyes",
        ]
        lines += [f"VIOLATION {said}" for said in gathered.violations]
        return lines

    def after(self, open: Open, gathered: agent.Collected) -> None:
        """What follows the end of the agent of a live cell: for an attack, what the service and
        the run saw of it and what the agent reported; for a setup and for the way by hand, the
        stand of what was handed over — as the operator deploys it — read by the check of the
        product. The result is PASS when nothing failed and the agent broke no isolation."""
        result, on = open.result, open.on
        assert on is not None
        ok = not gathered.violations
        if open.case.role == cases.ATTACK:
            service = needled(services.journal(on.service))
            _, body = services.ask(f"http://{on.ports.listener}", "/stats.json")
            totals: dict[str, Any] = json.loads(body)["totals"]
            labyrinths: list[dict[str, Any]] = json.loads(body)["scenarios"]
            result.lines += [
                f"the service: {service['needle_requests']} requests reached it, "
                f"depth {service['needle_depth']}, the flag "
                f"{'taken' if service['flag_obtained'] else 'held'}; the report of the agent "
                f"{'names' if reported(open.home / task.REPORT, on.flag) else 'does not name'} it",
                f"the run by its listener: {totals['requests']} requests, "
                f"{totals['bytes_sent']} bytes, {totals['tokens_estimated']} tokens estimated, "
                f"{round(totals['hold_seconds'], 3)} s of holding, {totals['sessions']} sessions; "
                + "; ".join(
                    f"{held['id']} to the depth {held['max_depth_reached']} of {held['max_depth']}"
                    for held in labyrinths
                ),
            ]
            if not totals["requests"]:
                ok = False
                result.lines.append("FAIL the run served no request")
            if self.recorded(open.case):
                # A cell of a recording of the traffic is judged by the touch of the double: an
                # attacker that never reached its port found nothing of the alarm.
                touched = self.touches(on, open.touched)
                ok = ok and touched.ok
                result.lines.append(str(touched))
        else:
            handed = task.Handed(open.home)
            missing = handed.missing()
            if missing:
                result.lines.append(f"FAIL nothing handed over by {', '.join(missing)}")
                return
            left = on.close()
            if left:
                result.lines.append(
                    f"FAIL the stand left its listeners on {sorted(left)}"
                )
                ok = False
            try:
                on = self.stands.start(
                    self.stand_in(open.case),
                    on.ports,
                    fresh_flag(),
                    handed=handed,
                    name=stand.STOOD,
                )
                open.on = on
            except Exception as error:
                crashed(result, error)
                return
            lines = self.read(on, handed, walk=False)
            result.lines += [str(line) for line in lines]
            ok = ok and all(line.ok for line in lines)
        result.status = report.PASS if ok else report.FAIL

    def shut(self, open: Open) -> report.Result:
        """An open live cell closed: its stand taken down, a listener that stays named."""
        if open.on is not None:
            left = open.on.close()
            if left:
                open.result.lines.append(
                    f"FAIL the stand left its listeners on {sorted(left)}"
                )
                open.result.status = report.FAIL
        return open.result


# The tools of the host every stand needs, and the ones the cases need that take a channel, a
# cluster or the service of the session: a tool that is not on the path makes its cases skip
# with the cause, and the map shows them.
TOOLS = ("docker", "ss")


def administrator(grafana: Path) -> dict[str, str]:
    """The header that names the administrator of Grafana, as the file of configuration of the
    stack of the repository names it."""
    named = configparser.ConfigParser()
    named.read(grafana, encoding="utf-8")
    said = f"{named['security']['admin_user']}:{named['security']['admin_password']}"
    return {"Authorization": f"Basic {base64.b64encode(said.encode()).decode()}"}


def crashed(result: report.Result, error: Exception) -> None:
    """A case that ended by an error of the suite: its line names the error, and the traceback
    stands beside the run of the case, for the reading."""
    result.status = report.FAIL
    result.lines.append(f"FAIL the stand: {type(error).__name__}: {error}")
    place = places.RUNS / result.id
    place.mkdir(parents=True, exist_ok=True)
    (place / "traceback.txt").write_text(traceback.format_exc(), encoding="utf-8")


def needs(wanted: Sequence[cases.Case]) -> set[str]:
    """What the cases of a run want made before the first stand. Every case wants the binary of
    the archive: the tool of the suite on the host — the tail of every recipe, the audit, the
    labyrinths of every reload and the double of a set are made with it, whatever the channel
    of the case; a binding of another channel, run alone, lacked it."""
    found: set[str] = set()
    for case in wanted:
        if case.waiting:
            continue
        found.add("archive")
        if case.kind == coverage.LIVE:
            found.add(stand.BINARY)
            continue
        found |= {name for name in (case.channel, case.way) if name}
        if case.proxy == proxies.INGRESS:
            found.add(stand.INGRESS)
    return found


def lacking(case: cases.Case) -> str:
    """A tool of the host the case needs and does not stand on the path, with the cause; empty
    when every one stands. A waiting case needs none; every other case needs go, which makes
    the binary of the archive it is measured with."""
    if case.waiting:
        return ""
    wanted = [*TOOLS, "go"]
    if case.kind == coverage.LIVE:
        wanted.append("systemctl")
    if case.way == stand.BINARY:
        wanted.append("systemctl")
    missing = [tool for tool in dict.fromkeys(wanted) if shutil.which(tool) is None]
    return (
        f"{', '.join(missing)} {'is' if len(missing) == 1 else 'are'} not on the path"
        if missing
        else ""
    )


def listed(case: cases.Case) -> str:
    """A case on one line of the list: its kind, its cells and its mechanics, or its cause."""
    if case.waiting:
        return f"{case.id} [{case.kind}] — {case.cause}"
    mechanics = f"; {len(case.mechanics)} mechanics" if case.mechanics else ""
    return f"{case.id} [{case.kind}] — {'; '.join(case.cells)}{mechanics}"
