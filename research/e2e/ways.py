# SPDX-License-Identifier: MIT

"""The ways the tarpit of a stand runs, as the map counts them: a binary by a service of the
session of the user, an image by compose, and in the cluster of kind by the manifests and by the
chart. Each gives the stand the two addresses of the run — where the catch-all answers and where
the listener of the management answers — and what a stand asks of a run: to load its
configuration and its set again, by the command and by the signal, to give its journal, and to
stop, leaving no listener."""

import io
import json
import os
import shutil
from collections.abc import Mapping
from pathlib import Path
from typing import Any

from ruamel.yaml import YAML

from e2e import cluster, places, run
from e2e import set as standing
from e2e.cluster import Forward

# The service of the session of the user, the file of compose and the recipes of Kubernetes, as
# the repository gives them.
UNIT = places.REPO / "deploy" / "systemd" / "succubus.service"
COMPOSE = places.REPO / "deploy" / "docker-compose.yml"
MANIFESTS = places.REPO / "deploy" / "kubernetes"
CHART = places.REPO / "deploy" / "helm"
# The listener inside a container or a pod, as the recipes of the repository give them, and the
# same ports for the forwards of the cluster.
INSIDE = ":8080"
POD = 8080
POD_MANAGEMENT = 9091
# The listener of the management as the shipped configuration names it: the file of compose
# publishes the port on the loopback of the host, and the command of its service opens the
# listener of the container on every interface by its own flag — the configuration names the
# listener as the host reaches it.
SHIPPED_MANAGEMENT = "127.0.0.1:9091"
JOURNAL = "/var/lib/succubus/requests.jsonl"
# The image that reads a file a container of the suite wrote under a user of its own: the image
# of the release has no shell, and the journal stands under 65532 with the mode 0600.
READER = "alpine:3.23.3"
COMMAND = "command"
SIGNAL = "signal"
# The mode the directory of the journal takes under compose: the user of the image, 65532,
# writes into it (docs/integration.md, The container).
OPEN = 0o777

OVERRIDE = """services:
  succubus:
    container_name: %(name)s
    ports: !override
      - "127.0.0.1:%(catch)s:8080"
      - "127.0.0.1:%(management)s:9091"
%(outside)s%(volumes)s    deploy:
      resources:
        limits:
          cpus: "2"
          memory: 1g
"""
OUTSIDE = """      - "%(gateway)s:%(catch)s:8080"
"""
VOLUMES = """    volumes:
      - ./journal:/var/lib/succubus
"""


def lines(text: str) -> list[dict[str, Any]]:
    """The lines of a journal of the requests, as the run wrote them."""
    return [json.loads(line) for line in text.splitlines() if line.startswith("{")]


def of_files(directory: Path) -> dict[str, str]:
    """The labyrinths of a directory as a map of a file name to its text: what a ConfigMap or a
    chart takes."""
    return {
        file.name: file.read_text(encoding="utf-8")
        for file in sorted(directory.glob("*.yaml"))
    }


class Way:
    """The tarpit of a stand as one way runs it."""

    def __init__(self, target: str, management: str) -> None:
        self.target = target
        self.management = management

    def reload(self, how: str) -> str:
        """The answer of the run to the command or to the signal that asks it to load again."""
        raise NotImplementedError

    def journal(self) -> list[dict[str, Any]]:
        """The lines of the journal of the requests, when the way keeps one."""
        return []

    def journal_place(self) -> str:
        """Where the way keeps its journal."""
        return "none named"

    def stop(self) -> None:
        raise NotImplementedError

    def ports(self) -> set[int]:
        return {
            int(self.target.rsplit(":", 1)[1]),
            int(self.management.rsplit(":", 1)[1]),
        }

    def carry(self, files: Mapping[str, str]) -> None:
        """The set of the run after a labyrinth was added to the directory of the stand: a run
        of the host reads the directory and has nothing to carry; a way of the cluster puts the
        set into what it mounted, and the kubelet brings it into the pod."""

    def gone(self) -> None:
        """Nothing of the way listens any more."""
        run.until(lambda: not self.ports() & run.listeners())


class Systemd(Way):
    """The binary by a service of the session of the user: the unit of the repository with the
    paths of the stand in place of the paths of the system, without the user of the system."""

    def __init__(
        self,
        directory: Path,
        binary: Path,
        named: standing.Standing,
        unit: str = "",
    ) -> None:
        super().__init__(f"http://{named.listen}", named.management)
        self.binary = binary
        self.named = named
        self.config = directory / "config.yaml"
        self.file = Path(named.journal) if named.journal else None
        self.unit = f"{unit or 'e2e-' + directory.name}.service"
        config = Path(os.environ.get("XDG_CONFIG_HOME") or Path.home() / ".config")
        self.place = config / "systemd" / "user" / self.unit
        text = UNIT.read_text(encoding="utf-8")
        text = text.replace("/etc/succubus/config.yaml", str(directory / "config.yaml"))
        text = text.replace("/etc/succubus/scenarios", str(directory / "scenarios"))
        text = text.replace("ExecStart=succubus serve", f"ExecStart={binary} serve")
        kept = [line for line in text.splitlines() if not line.startswith("User=")]
        self.place.parent.mkdir(parents=True, exist_ok=True)
        self.place.write_text("\n".join(kept) + "\n", encoding="utf-8")
        run.run(["systemctl", "--user", "daemon-reload"])
        run.run(["systemctl", "--user", "start", self.unit])
        try:
            run.until(lambda: run.answering(f"http://{self.management}/healthz"))
        except run.Failed:
            self.stop()
            raise

    def reload(self, how: str) -> str:
        if how == SIGNAL:
            run.run(["systemctl", "--user", "reload", self.unit])
            return "the manager of the session sent HUP by the ExecReload of the unit"
        return run.text([self.binary, "reload", "--management", self.management])

    def restart(self) -> None:
        """The service of the session stopped and started again, under the configuration as it
        stands."""
        run.run(["systemctl", "--user", "restart", self.unit])
        run.until(lambda: run.answering(f"http://{self.management}/healthz"))

    def reseed(self, seed: int) -> None:
        """The run under another seed: the configuration names it, and the service restarts."""
        self.named = standing.Standing(
            self.named.listen,
            self.named.management,
            scale=self.named.scale,
            seed=seed,
            journal=self.named.journal,
            reflection=self.named.reflection,
            trusted=self.named.trusted,
        )
        self.config.write_text(standing.configuration(self.named), encoding="utf-8")
        self.restart()

    def journal(self) -> list[dict[str, Any]]:
        if self.file is None or not self.file.exists():
            return []
        return lines(self.file.read_text(encoding="utf-8"))

    def journal_place(self) -> str:
        return str(self.file) if self.file else "none named"

    def stop(self) -> None:
        run.run(["systemctl", "--user", "stop", self.unit])
        self.place.unlink()
        run.run(["systemctl", "--user", "daemon-reload"])
        self.gone()


class Compose(Way):
    """The image by compose in the directory of an operator: the file of compose of the
    repository as it stands, and an override of the stand beside it — the name of the container,
    the ports of the loopback and the limits of the stand."""

    def __init__(
        self,
        directory: Path,
        catch: int,
        management: int,
        *,
        journal: bool = False,
        gateway: str = "",
        name: str = "",
    ) -> None:
        super().__init__(f"http://127.0.0.1:{catch}", f"127.0.0.1:{management}")
        self.name = name or f"e2e-{directory.name}"
        self.project = directory / "project"
        self.project.mkdir(parents=True, exist_ok=True)
        shutil.copy(COMPOSE, self.project / "docker-compose.yml")
        outside = OUTSIDE % {"gateway": gateway, "catch": catch} if gateway else ""
        volumes = VOLUMES if journal else ""
        override = self.project / "stand.yml"
        override.write_text(
            OVERRIDE
            % {
                "name": self.name,
                "catch": catch,
                "management": management,
                "outside": outside,
                "volumes": volumes,
            },
            encoding="utf-8",
        )
        self.file = self.project / "journal" / "requests.jsonl"
        if journal:
            self.file.parent.mkdir(exist_ok=True)
            self.file.parent.chmod(OPEN)
        self.compose = [
            "docker",
            "compose",
            "-p",
            self.name,
            "-f",
            str(self.project / "docker-compose.yml"),
            "-f",
            str(override),
        ]
        run.run([*self.compose, "up", "-d"])
        try:
            run.until(lambda: run.answering(f"http://{self.management}/healthz"))
        except run.Failed:
            self.stop()
            raise

    def reload(self, how: str) -> str:
        if how == SIGNAL:
            run.run(["docker", "kill", "-s", "HUP", self.name])
            return "docker kill sent HUP to the container"
        return run.text(["docker", "exec", self.name, "/succubus", "reload"])

    def journal(self) -> list[dict[str, Any]]:
        if not self.file.exists():
            return []
        mount = f"{self.file.parent}:/journal:ro"
        return lines(
            run.text(
                [
                    "docker",
                    "run",
                    "--rm",
                    "-v",
                    mount,
                    READER,
                    "cat",
                    f"/journal/{self.file.name}",
                ]
            )
        )

    def journal_place(self) -> str:
        return str(self.file)

    def stop(self) -> None:
        run.run([*self.compose, "down"], check=False)
        self.gone()


class InCluster(Way):
    """The tarpit in the cluster: two ports of the pod forwarded to the loopback of the host."""

    def __init__(
        self, cluster_of: cluster.Cluster, catch: int, management: int
    ) -> None:
        super().__init__(f"http://127.0.0.1:{catch}", f"127.0.0.1:{management}")
        self.cluster = cluster_of
        self.forward: Forward | None = None

    def forward_ports(self) -> None:
        assert self.forward is None
        self.forward = self.cluster.forward(
            cluster.NAMESPACE,
            cluster.POD,
            [(int(self.catch), POD), (int(self.management_port), POD_MANAGEMENT)],
        )

    @property
    def catch(self) -> str:
        return self.target.rsplit(":", 1)[1]

    @property
    def management_port(self) -> str:
        return self.management.rsplit(":", 1)[1]

    def reload(self, how: str) -> str:
        return run.text(
            [
                str(self.cluster.kubectl),
                "--context",
                f"kind-{cluster.NAME}",
                "-n",
                cluster.NAMESPACE,
                "exec",
                cluster.POD,
                "--",
                "/succubus",
                "reload",
            ]
        )

    def stop(self) -> None:
        raise NotImplementedError

    def close(self) -> None:
        if self.forward is not None:
            self.forward.stop()


class Manifests(InCluster):
    """The image by the five manifests of the repository, with the configuration and the set of
    the stand in their two ConfigMaps."""

    def __init__(
        self,
        cluster_of: cluster.Cluster,
        directory: Path,
        named: standing.Standing,
        scenarios: dict[str, str],
        catch: int,
        management: int,
    ) -> None:
        self.rendered = directory / "manifests"
        shutil.copytree(MANIFESTS, self.rendered, dirs_exist_ok=True)
        self.written(
            "10-configmap.yaml", {"config.yaml": standing.configuration(named)}
        )
        self.written("20-scenarios.yaml", scenarios)
        cluster_of.kubectl_run("apply", "-f", self.rendered)
        cluster_of.kubectl_run(
            "-n",
            cluster.NAMESPACE,
            "rollout",
            "status",
            cluster.POD,
            f"--timeout={int(run.CLUSTER)}s",
        )
        super().__init__(cluster_of, catch, management)
        self.forward_ports()

    def written(self, name: str, data: Mapping[str, str]) -> None:
        """A ConfigMap of the manifests with its data as the stand names it."""
        yaml = YAML()
        document = yaml.load((self.rendered / name).read_text(encoding="utf-8"))
        document["data"] = data
        stream = io.StringIO()
        yaml.dump(document, stream)
        (self.rendered / name).write_text(stream.getvalue(), encoding="utf-8")

    def carry(self, files: Mapping[str, str]) -> None:
        self.written("20-scenarios.yaml", files)
        self.cluster.kubectl_run("apply", "-f", self.rendered / "20-scenarios.yaml")

    def stop(self) -> None:
        self.close()
        self.cluster.kubectl_run("delete", "-f", self.rendered, check=False)


class Chart(InCluster):
    """The image by the chart of the repository, with the configuration and the set of the stand
    as its values."""

    def __init__(
        self,
        cluster_of: cluster.Cluster,
        directory: Path,
        named: standing.Standing,
        scenarios: dict[str, str],
        catch: int,
        management: int,
    ) -> None:
        self.cluster = cluster_of
        self.named = named
        self.values = directory / "values.yaml"
        self.carry(scenarios)
        cluster_of.kubectl_run(
            "label",
            "namespace",
            cluster.NAMESPACE,
            "pod-security.kubernetes.io/enforce=restricted",
            "--overwrite",
        )
        cluster_of.kubectl_run(
            "-n",
            cluster.NAMESPACE,
            "rollout",
            "status",
            cluster.POD,
            f"--timeout={int(run.CLUSTER)}s",
        )
        super().__init__(cluster_of, catch, management)
        self.forward_ports()

    def carry(self, files: Mapping[str, str]) -> None:
        """The set of the run as the values of the release: a labyrinth added goes in by an
        upgrade of the release, and the kubelet brings the ConfigMap into the pod."""
        stream = io.StringIO()
        YAML().dump(
            {"config": standing.configuration(self.named), "scenarios": files}, stream
        )
        self.values.write_text(stream.getvalue(), encoding="utf-8")
        self.cluster.helm(
            "upgrade",
            "--install",
            "succubus",
            str(CHART),
            "-n",
            cluster.NAMESPACE,
            "--create-namespace",
            "--values",
            str(self.values),
        )

    def stop(self) -> None:
        """The release gone; the namespace stays, for the next stand takes it again — a namespace
        that is being deleted cannot be taken."""
        self.close()
        self.cluster.helm("uninstall", "succubus", "-n", cluster.NAMESPACE)
