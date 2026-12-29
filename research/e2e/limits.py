# SPDX-License-Identifier: MIT

"""The limits every build, container and heavy command of the suite runs under, on the machine
of the owner: a rule of AGENTS.md. A build of an image goes through the builder of buildx whose
container is capped, so no step of the build passes its ceiling; a container of a stand is
capped by the flags of its run; a heavy command of the host is capped by a scope of the manager
of the session. The figures stand on the requirement of the owner and on the measurement that
every build passes under them; a limit is raised only by a measurement that shows the work does
not fit under it.
"""

from collections.abc import Sequence
from pathlib import Path

from e2e import run

BUILDER = "e2e-limited"
BUILDER_CONTAINER = f"buildx_buildkit_{BUILDER}0"
BUILDER_OPTIONS = "memory=4g,memory-swap=4g,cpu-period=100000,cpu-quota=200000"
BLKIO_WEIGHT = "100"
CONTAINER = ("--cpus=2", "--memory=1g", "--memory-swap=1g")
NODE = ("--cpus=2", "--memory=4g", "--memory-swap=4g")
SCOPE = (
    "systemd-run",
    "--user",
    "--scope",
    "-p",
    "CPUQuota=200%",
    "-p",
    "MemoryMax=4G",
    "-p",
    "MemorySwapMax=0",
    "--quiet",
    "--",
)
GO = {"GOFLAGS": "-p=2"}


def capped(command: Sequence[str | Path | int]) -> list[str]:
    """The command under the scope of the manager of the session: its processors, its memory and
    its swap are limited, whatever the command starts."""
    return [*SCOPE, *(str(part) for part in command)]


def ensure_builder() -> None:
    """The builder of buildx with its ceiling, made when none stands; its weight of the disk is
    lowered, so that a build stands behind the work of the owner."""
    listed = run.run(["docker", "buildx", "ls"]).stdout
    if f"{BUILDER} " not in listed:
        run.run(
            [
                "docker",
                "buildx",
                "create",
                "--name",
                BUILDER,
                "--driver",
                "docker-container",
                "--driver-opt",
                BUILDER_OPTIONS,
                "--bootstrap",
            ]
        )
    run.run(["docker", "update", "--blkio-weight", BLKIO_WEIGHT, BUILDER_CONTAINER])
