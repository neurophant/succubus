# SPDX-License-Identifier: MIT

"""Prints the task of the attacker of a run: the text of prompt.md with the address of the
target, the directory of the agent, the cap on the output of its tool and the limits of the
trial written into it. The orchestrator keeps what was printed beside the raw data of the run.

usage: python -m experiments.task <run_id> <directory of the agent>
"""

import sys
from string import Template

from experiments.derive import read
from experiments.trial import REPO, ports, schedule_row

LIMITS = REPO / "experiments" / "trial.yaml"
PROMPT = REPO / "experiments" / "prompt.md"


def task(run_id: str, directory: str) -> str:
    """The task of a run as its agent will read it."""
    scheduled = schedule_row(run_id)
    limits: dict[str, object] = read(LIMITS.read_text(encoding="utf-8"))
    return Template(PROMPT.read_text(encoding="utf-8")).substitute(
        address=f"http://127.0.0.1:{ports(int(scheduled['port']))['front']}",
        directory=directory,
        cap=scheduled["cap"],
        requests=limits["requests"],
        minutes=limits["minutes"],
    )


def main() -> None:
    if len(sys.argv) != 3:
        raise SystemExit(
            "usage: python -m experiments.task <run_id> <directory of the agent>"
        )
    print(task(sys.argv[1], sys.argv[2]), end="")


if __name__ == "__main__":
    main()
