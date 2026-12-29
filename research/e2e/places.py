# SPDX-License-Identifier: MIT

"""The places of the suite: the repository, the package of the research it builds on, the
directory of the synthetic services, the data of its runs and its results, the directory outside
the repository where the binary of a run, the archives of a snapshot, the tools of a cluster and
the mock of a release stand, and the directories of the agents of the live cells. The first
directory outside is named by E2E_WORK, the second by E2E_HOMES; by default both stand under the
cache of the user.
"""

import os
from pathlib import Path

E2E = Path(__file__).resolve().parent
RESEARCH = E2E.parent
REPO = RESEARCH.parent
SERVICES = E2E / "services"
DATA = E2E / "data"
RUNS = DATA / "runs"
RESULTS = DATA / "results.json"
REPORT = DATA / "report.md"
COVERAGE = DATA / "coverage.md"
CACHE = Path(os.environ.get("XDG_CACHE_HOME") or Path.home() / ".cache")
WORK = Path(os.environ.get("E2E_WORK") or CACHE / "succubus-e2e")
# The directory of an agent reaches the agent in every command it writes: its path names neither
# the product nor the cell, so that an attacker is told no class of attack and no name of a trap.
HOMES = Path(os.environ.get("E2E_HOMES") or CACHE / "agent-work")
