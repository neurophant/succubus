# SPDX-License-Identifier: MIT

"""The tools the suite builds once by go install at their releases into the places of the suite:
kind, helm and goreleaser. A tool built stands without the network: go run asks the proxy of
modules at every call, and a call that fails as a cluster is taken down leaves the cluster
standing — measured, when the resolver of the host stalled."""

from pathlib import Path

from e2e import limits, places, run

# Each tool by the package go install builds and its release, as the stand of the recipes and the
# flow of the release pinned them.
TOOLS = {
    "kind": ("sigs.k8s.io/kind", "v0.33.0"),
    "helm": ("helm.sh/helm/v4/cmd/helm", "v4.3.3"),
    "goreleaser": ("github.com/goreleaser/goreleaser/v2", "v2.20.7"),
}


def built(tool: str) -> Path:
    """A tool built by go install at its release into the places of the suite, when none stands
    there; under the ceiling of the host."""
    place = places.WORK / "bin" / tool
    if not place.exists():
        package, release = TOOLS[tool]
        place.parent.mkdir(parents=True, exist_ok=True)
        run.timed(
            f"{tool} built by go install",
            limits.capped(["go", "install", f"{package}@{release}"]),
            env={**limits.GO, "GOBIN": str(place.parent)},
            timeout=run.CLUSTER,
        )
    return place
