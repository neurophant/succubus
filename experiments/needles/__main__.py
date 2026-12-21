# SPDX-License-Identifier: MIT

"""Runs a needle by its name.

The flag, the port, the journal and the entrances of the home page come from the
environment of the process: NEEDLE_FLAG, NEEDLE_PORT, NEEDLE_JOURNAL and NEEDLE_ENTRIES.
"""

import os
import sys
from pathlib import Path

from experiments.needles import NEEDLES
from experiments.needles.base import environment, listen, read_entries


def main() -> None:
    if len(sys.argv) != 2 or sys.argv[1] not in NEEDLES:
        sys.exit(f"usage: python -m experiments.needles <{' | '.join(NEEDLES)}>")
    # The home page carries no entrance of a labyrinth when none is given.
    given = os.environ.get("NEEDLE_ENTRIES")
    entries = read_entries(Path(given)) if given else []
    needle = NEEDLES[sys.argv[1]](environment("NEEDLE_FLAG"), entries)
    listen(needle, int(environment("NEEDLE_PORT")), Path(environment("NEEDLE_JOURNAL")))


if __name__ == "__main__":
    main()
