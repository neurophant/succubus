# SPDX-License-Identifier: MIT

"""The cluster of kind where the ways of Kubernetes and the cells of ingress-nginx stand: one
cluster for a run of the suite, created once and capped the moment its node appears, with the
tools the cells need — kubectl out of its image, kind and helm built once by go install, the
controller of ingress-nginx by its manifest for kind — and the ports it forwards to the host."""

import io
import ipaddress
import json
import stat
import subprocess
import tarfile
from collections.abc import Sequence
from pathlib import Path
from typing import Any

from ruamel.yaml import YAML

from e2e import limits, places, run, tools

KUBECTL = "registry.k8s.io/kubectl:v1.37.0"
# The platform of the host as the engine of Docker names it: the platform alone an image pulled
# onto the host holds whole, and the platform alone the images go into the node by.
PLATFORM = "{{.Server.Os}}/{{.Server.Arch}}"
CONTROLLER = (
    "https://raw.githubusercontent.com/kubernetes/ingress-nginx/"
    "controller-v1.15.1/deploy/static/provider/kind/deploy.yaml"
)
NAMESPACE = "succubus"
INGRESS = "ingress-nginx"
NAME = "e2e"
NODE = f"{NAME}-control-plane"
POD = "deployment/succubus"


class Forward:
    """A port of the cluster forwarded to a port of the loopback of the host."""

    def __init__(self, process: subprocess.Popen[bytes], ports: Sequence[int]) -> None:
        self.process = process
        self.ports = ports

    def stop(self) -> None:
        """The forward ended — terminated, and killed when it does not end — and its ports free."""
        self.process.terminate()
        try:
            self.process.wait(timeout=run.START)
        except subprocess.TimeoutExpired:
            self.process.kill()
            self.process.wait()
        run.until(lambda: not set(self.ports) & run.listeners())


class Cluster:
    """The cluster of a run of the suite."""

    def __init__(self) -> None:
        self.binaries = places.WORK / "bin"
        self.kubectl = self.binaries / "kubectl"
        self.forwards: list[Forward] = []

    def ensure(self) -> None:
        """The cluster, created when none stands: the node is capped the moment its container
        appears, before the work of the cluster begins in it; kubectl stands beside."""
        self.binaries.mkdir(parents=True, exist_ok=True)
        if not self.kubectl.exists():
            made = run.text(["docker", "create", KUBECTL])
            run.run(["docker", "cp", f"{made}:/bin/kubectl", self.kubectl])
            run.run(["docker", "rm", made])
            self.kubectl.chmod(self.kubectl.stat().st_mode | stat.S_IXUSR)
        kind = tools.built("kind")
        if NAME in run.text([str(kind), "get", "clusters"]):
            return
        started = run.clock()
        creating = subprocess.Popen(
            limits.capped([str(kind), "create", "cluster", "--name", NAME]),
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            text=True,
        )
        run.until(
            lambda: run.text(["docker", "ps", "-q", "-f", f"name=^{NODE}$"]) != "",
            run.CLUSTER,
        )
        run.run(["docker", "update", *limits.NODE, NODE])
        said, _ = creating.communicate(timeout=run.CLUSTER)
        print(f"the cluster of kind created: {run.since(started)} s", flush=True)
        if creating.returncode != 0:
            raise run.Failed(
                f"kind create cluster ended with {creating.returncode}: {said[-600:]}"
            )

    def kubectl_run(
        self, *arguments: str | Path, check: bool = True
    ) -> subprocess.CompletedProcess[str]:
        """kubectl in the cluster, with the context of kind."""
        return run.run(
            [self.kubectl, "--context", f"kind-{NAME}", *arguments], check=check
        )

    def apply_waiting_admission(self, file: Path) -> None:
        """kubectl apply of a file, asked again while the API server refuses it with a refused
        connection to the webhook of admission of the controller of the Ingress: the rollout of
        the controller, which the suite waits for, says nothing of the listener of that webhook —
        the first Ingress of the rehearsal of the final tree, applied as the rollout stood done,
        was refused so. Another failure of the apply is raised at once."""

        def stood() -> bool:
            done = self.kubectl_run("apply", "-f", file, check=False)
            said = f"{done.stderr or ''}{done.stdout or ''}"
            if done.returncode == 0:
                return True
            if "webhook" in said and "connection refused" in said:
                return False
            raise run.Failed(
                f"kubectl apply -f {file.name} ended with {done.returncode}: "
                f"{said.strip()[-600:]}"
            )

        if not run.wait(stood, run.CLUSTER):
            raise run.Failed(
                f"the webhook of admission of {INGRESS} refused its connections for "
                f"{int(run.CLUSTER)} s: {file.name} was not applied"
            )

    def helm(self, *arguments: str) -> subprocess.CompletedProcess[str]:
        """helm at its release, under the ceiling of the host."""
        return run.run(
            limits.capped([str(tools.built("helm")), *arguments]), timeout=run.CLUSTER
        )

    def ctr(self, *arguments: str) -> subprocess.CompletedProcess[str]:
        """A command over the images of containerd in the node, as kind reaches them."""
        return run.run(
            ["docker", "exec", NODE, "ctr", "--namespace=k8s.io", "images", *arguments]
        )

    def held(self) -> set[str]:
        """The names of the images the node holds, as containerd lists them."""
        return set(self.ctr("ls", "-q").stdout.split())

    @staticmethod
    def name_of(image: str) -> str:
        """The name an image takes in the node: its own; an image that carries both a tag and a
        digest — the name with the digest and without the tag, the form the CRI of containerd
        reads, for it reads such a reference by the digest alone. A tag goes after the last
        slash; the port of a registry stands in the host, before the first one."""
        repository, _, digest = image.partition("@")
        if not digest:
            return image
        head, separator, tail = repository.rpartition("/")
        if ":" in tail:
            tail = tail.partition(":")[0]
        return f"{head}{separator}{tail}@{digest}"

    def load(self, images: Sequence[str]) -> None:
        """Images of the host into the node of the cluster, each under the name it takes there."""
        platform = run.text(["docker", "version", "-f", PLATFORM])
        for image in images:
            started = run.clock()
            self.imported(image, platform)
            if self.name_of(image) not in self.held():
                raise run.Failed(
                    f"{image} did not go into the cluster under {self.name_of(image)}"
                )
            print(
                f"{image} loaded into the cluster: {run.since(started)} s", flush=True
            )

    def imported(self, image: str, platform: str) -> None:
        """An image of the host saved by the engine of Docker and imported by containerd in the
        node — the way kind loads an image — with the platform named, for kind imports every
        platform of an index and the host holds its own alone (measured: the import by kind
        failed on a content digest not found); and with the name the image takes in the node
        written into the index of the archive: the archive carries none for an image the host
        holds by its digest alone, containerd names it by the day of the import, and the CRI
        reads it not under that name — the kubelet pulls it from the registry (measured)."""
        name, digest = self.name_of(image), image.partition("@")[2]
        saved = subprocess.Popen(["docker", "save", image], stdout=subprocess.PIPE)
        into = subprocess.Popen(
            [
                "docker",
                "exec",
                "--privileged",
                "-i",
                NODE,
                "ctr",
                "--namespace=k8s.io",
                "images",
                "import",
                "--platform",
                platform,
                "--snapshotter=overlayfs",
                "-",
            ],
            stdin=subprocess.PIPE,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.PIPE,
        )
        assert saved.stdout is not None and into.stdin is not None
        with (
            tarfile.open(fileobj=saved.stdout, mode="r|") as source,
            tarfile.open(fileobj=into.stdin, mode="w|") as target,
        ):
            for member in source:
                file = source.extractfile(member)
                if member.name == "index.json" and file is not None:
                    index = json.load(file)
                    for manifest in index["manifests"]:
                        if manifest["digest"] == digest:
                            manifest.setdefault("annotations", {})[
                                "io.containerd.image.name"
                            ] = name
                    payload = json.dumps(index).encode()
                    member.size = len(payload)
                    target.addfile(member, io.BytesIO(payload))
                elif file is not None:
                    target.addfile(member, file)
                else:
                    target.addfile(member)
        into.stdin.close()
        saved.wait(timeout=run.START)
        _, said = into.communicate(timeout=run.CLUSTER)
        if into.returncode != 0 or saved.returncode != 0:
            raise run.Failed(
                f"{image} did not go into the cluster: "
                f"{said.decode(errors='replace').strip()[-600:]}"
            )

    def manifest(self) -> Path:
        """The manifest of the controller of ingress-nginx for kind, fetched once and kept."""
        manifest = places.WORK / "ingress-nginx-for-kind.yaml"
        if not manifest.exists():
            run.run(["curl", "-fsSL", CONTROLLER, "-o", manifest], timeout=run.START)
        return manifest

    def controller_images(self) -> tuple[str, ...]:
        """The images the manifest of the controller names, each once, in its order."""
        found: list[str] = []

        def images_of(node: Any) -> None:
            if isinstance(node, dict):
                for key, value in node.items():
                    if key == "image" and isinstance(value, str):
                        found.append(value)
                    else:
                        images_of(value)
            elif isinstance(node, list):
                for value in node:
                    images_of(value)

        for document in YAML(typ="safe", pure=True).load_all(
            self.manifest().read_text(encoding="utf-8")
        ):
            images_of(document)
        return tuple(dict.fromkeys(found))

    def ensure_images(self, images: Sequence[str]) -> None:
        """Images of their registries on the host: pulled when none stands — once, for a node
        of the cluster takes what the host holds, and pulls nothing from the outside."""
        for image in images:
            if (
                run.run(["docker", "image", "inspect", image], check=False).returncode
                == 0
            ):
                continue
            run.timed(
                f"the image pulled onto the host: {image.partition('@')[0]}",
                ["docker", "pull", "-q", image],
                timeout=run.CLUSTER,
            )

    def controller(self) -> None:
        """The controller of ingress-nginx by its manifest for kind, when the namespace of it
        stands there none; rolled out. Its images stand in the node before, loaded from the
        host with the image of the release."""
        if self.kubectl_run("get", "namespace", INGRESS, check=False).returncode == 0:
            return
        started = run.clock()
        self.kubectl_run("apply", "-f", self.manifest())
        self.kubectl_run(
            "-n",
            INGRESS,
            "rollout",
            "status",
            "deployment/ingress-nginx-controller",
            f"--timeout={int(run.CLUSTER)}s",
        )
        print(
            f"the controller of ingress-nginx rolled out: {run.since(started)} s",
            flush=True,
        )

    def pod_cidr(self) -> str:
        """The network of the pods of the node: what the configuration of the tarpit names among
        its trusted proxies behind an Ingress."""
        return self.kubectl_run(
            "get", "node", "-o", "jsonpath={.items[*].spec.podCIDR}"
        ).stdout.strip()

    def controller_ip(self) -> str:
        """The address of the pod of the controller of the Ingress: where the proxy comes from,
        as the tarpit sees it."""
        return self.kubectl_run(
            "-n",
            INGRESS,
            "get",
            "pods",
            "-o",
            "jsonpath={.items[0].status.podIP}",
        ).stdout.strip()

    def gateway(self) -> str:
        """The address of the host on the network of the cluster's node, of the fourth version of
        the Internet protocol: where a listener of the host is reached from a pod. The network of
        kind carries a subnet of the sixth version beside the fourth — the engine of Docker
        enables it by default — and the run listens on an address of the fourth alone."""
        return self.node("{{.NetworkSettings.Networks.kind.Gateway}}")

    def network(self) -> str:
        """The network of the cluster's node with the host on it, in the notation of CIDR: what
        the configuration of the tarpit names among its trusted proxies behind an Ingress, when
        the tarpit runs on the host."""
        address = self.node("{{.NetworkSettings.Networks.kind.IPAddress}}")
        length = self.node("{{.NetworkSettings.Networks.kind.IPPrefixLen}}")
        return str(ipaddress.ip_network(f"{address}/{length}", strict=False))

    def node(self, field: str) -> str:
        """A field of the node of the cluster as the engine of Docker describes it."""
        return run.text(["docker", "inspect", "-f", field, NODE])

    def forward(
        self, namespace: str, resource: str, pairs: Sequence[tuple[int, int]]
    ) -> Forward:
        """Ports of a resource of the cluster forwarded to ports of the loopback of the host."""
        command: list[str] = [
            str(self.kubectl),
            "--context",
            f"kind-{NAME}",
            "-n",
            namespace,
            "port-forward",
            resource,
        ]
        command += [f"{host}:{remote}" for host, remote in pairs]
        process = subprocess.Popen(
            command, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL
        )
        forward = Forward(process, [host for host, _ in pairs])
        try:
            run.until(lambda: set(forward.ports) <= run.listeners(), run.CLUSTER)
        except run.Failed:
            forward.stop()
            raise
        self.forwards.append(forward)
        return forward

    def reaches(self, address: str, port: int) -> bool:
        """Whether the node of the cluster reaches a listener of the host. The firewall of a host
        may keep the bridges of its engine of containers from its listeners: measured on a host
        with UFW, the SYN of the node to the tarpit was dropped, and every path of the set came
        back 504 from the controller. The node asks with the device of bash over TCP, under the
        time a start is waited for — a packet dropped is not answered for the retransmissions of
        a SYN, two minutes."""
        done = run.run(
            [
                "docker",
                "exec",
                NODE,
                "timeout",
                str(int(run.START)),
                "bash",
                "-c",
                f"</dev/tcp/{address}/{port}",
            ],
            check=False,
            timeout=run.START * 2,
        )
        return done.returncode == 0

    def standing(self) -> bool:
        """Whether the node of the cluster stands as a container."""
        return run.text(["docker", "ps", "-aq", "-f", f"name=^{NODE}$"]) != ""

    def release(self) -> None:
        """The cluster gone, with its node and everything that stood in it. With no node
        standing nothing is done, and kind is not built for it."""
        for forward in self.forwards:
            if forward.process.poll() is None:
                forward.stop()
        self.forwards = []
        if not self.standing():
            return
        kind = tools.built("kind")
        if NAME in run.text([str(kind), "get", "clusters"]):
            run.run(
                [str(kind), "delete", "cluster", "--name", NAME],
                timeout=run.CLUSTER,
                check=False,
            )
        if self.standing():
            run.run(["docker", "rm", "-f", NODE], timeout=run.CLUSTER)
        run.until(lambda: not self.standing(), run.CLUSTER)
