# SPDX-License-Identifier: MIT

"""The channels of installation of the map: how the binary of a channel comes to the hand of a
stand. The archive comes from a snapshot of the release flow, unpacked and checked by its
checksum; the script of installation runs against a mock of the releases of GitHub in a container
of nginx; the image is built from the recipe of the repository under the builder with its
ceiling, under the tag the file of compose names; Homebrew and go install wait for the
publication, for both install from a release that stands published."""

import re
import shutil
import tarfile
from pathlib import Path

from e2e import limits, places, run, tools

# The tag of the image is the one the file of compose names.
IMAGE = "ghcr.io/neurophant/succubus:0.2.0"
NGINX = "nginx:1.31.11-alpine"
WAITING = ("homebrew", "go install")
NAME = re.compile(r"succubus_(?P<version>.+)_linux_amd64\.tar\.gz")
CHECKSUMS = "checksums.txt"
MOCK = """
server {
    listen 127.0.0.1:%(port)s;
    location = /releases/latest { return 302 /releases/tag/v%(version)s; }
    location = /releases/tag/v%(version)s { return 200 "v%(version)s"; }
    location /releases/ { alias %(root)s/releases/; }
}
"""


def archive() -> Path:
    """The snapshot of the release flow of the tree: the archive of linux/amd64, checked by the
    checksums the flow wrote beside it."""
    run.timed(
        "the snapshot of the release flow",
        limits.capped(
            [str(tools.built("goreleaser")), "release", "--snapshot", "--clean"]
        ),
        cwd=places.REPO,
        env=limits.GO,
        timeout=run.SNAPSHOT,
    )
    dist = places.REPO / "dist"
    found = [
        NAME.match(path.name) for path in dist.glob("succubus_*_linux_amd64.tar.gz")
    ]
    versions = [match["version"] for match in found if match]
    if not versions:
        raise run.Failed(f"the snapshot wrote no archive of linux/amd64 into {dist}")
    run.run(["sha256sum", "-c", "--ignore-missing", CHECKSUMS], cwd=dist)
    return dist / f"succubus_{versions[0]}_linux_amd64.tar.gz"


def version_of(packed: Path) -> str:
    """The version an archive of the release carries in its name."""
    match = NAME.match(packed.name)
    assert match is not None, packed.name
    return str(match["version"])


def from_archive(packed: Path, directory: Path) -> Path:
    """The binary unpacked from an archive of the release into the directory of a channel."""
    directory.mkdir(parents=True, exist_ok=True)
    with tarfile.open(packed) as tar:
        tar.extractall(directory, filter="data")
    return directory / "succubus"


def install_sh(packed: Path, mock: Path, port: int) -> Path:
    """The binary put by the script of installation of the repository, run as its documentation
    says — fetched by curl and piped to sh — against a mock of the releases of GitHub: a
    container of nginx that answers the page of the latest release by a redirect to the page of
    the tag, as GitHub does, and the archive with its checksums under the tag."""
    version = version_of(packed)
    # The mock serves the directory of the releases under /releases/, as a repository of GitHub
    # serves them.
    root = mock
    releases = root / "releases"
    download = releases / "download" / f"v{version}"
    download.mkdir(parents=True, exist_ok=True)
    shutil.copy(packed, download)
    shutil.copy(packed.with_name(CHECKSUMS), download)
    # The script stands among the files of every release, as its documentation says: the mock
    # serves it under the address of the latest release.
    script = releases / "latest" / "download" / "get-succubus.sh"
    script.parent.mkdir(parents=True, exist_ok=True)
    shutil.copy(places.REPO / "get-succubus.sh", script)
    conf = mock / "mock.conf"
    conf.write_text(
        MOCK % {"port": port, "version": version, "root": root}, encoding="utf-8"
    )
    empty = mock / "default.conf"
    empty.write_text("", encoding="utf-8")
    run.docker(
        "run",
        "-d",
        "--name",
        "e2e-mock",
        "--network",
        "host",
        *limits.CONTAINER,
        "-v",
        f"{root}:{root}:ro",
        "-v",
        f"{conf}:/etc/nginx/conf.d/mock.conf:ro",
        "-v",
        f"{empty}:/etc/nginx/conf.d/default.conf:ro",
        NGINX,
    )
    address = f"http://127.0.0.1:{port}"
    destination = mock / "bin"
    try:
        run.until(lambda: run.answering(f"{address}/releases/tag/v{version}"))
        script = run.text(["curl", "-fsSL", f"{address}/releases/latest/download/get-succubus.sh"])
        run.run(
            ["sh"],
            stdin=script,
            env={
                "SUCCUBUS_RELEASES_URL": f"{address}/releases",
                "SUCCUBUS_BINDIR": str(destination),
            },
            timeout=run.SCRIPT,
        )
    finally:
        run.docker("rm", "-f", "e2e-mock", check=False)
    return destination / "succubus"


def image() -> str:
    """The image of the release built from the recipe of the repository, under the tag the file
    of compose names."""
    run.timed(
        "the image of the release",
        [
            "docker",
            "buildx",
            "build",
            "--builder",
            limits.BUILDER,
            "--load",
            "-t",
            IMAGE,
            places.REPO,
        ],
        timeout=run.IMAGE,
    )
    return IMAGE
