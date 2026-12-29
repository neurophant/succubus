# SPDX-License-Identifier: MIT

"""The command of the suite, run from the directory of the research by its venv:
`python -m e2e <mode> [case ...]`. The flag `--list` prints the cases — every case, or the ones
named — with the cells they cover; the mode `rehearsal` runs the bindings and the scripted part
of the live cells without any subagent; the mode `live` runs the live cells with their subagents
first — printing three lines for every launch, which the working session reads — and the bindings
after them. A run
keeps its results, writes the report and the map of coverage, and ends with 1 when a case of it
failed, a cell it covers stands empty or failed, or a mechanic stands in no case."""

import argparse
import sys
from collections.abc import Sequence

from e2e import cases, report, suite
from e2e import map as coverage

PROGRAM = "python -m e2e"


def listed(ids: Sequence[str]) -> int:
    """The cases named — every case when none is — on one line each, with the cells each covers,
    and their count."""
    chosen = [cases.of_id(identifier) for identifier in ids] or list(cases.all_cases())
    for case in chosen:
        print(suite.listed(case))
    bindings = sum(case.kind == coverage.BINDING for case in chosen)
    lives = sum(case.kind == coverage.LIVE for case in chosen)
    waiting = sum(case.waiting for case in chosen)
    print(f"{bindings} bindings, {lives} live cells; {waiting} of them wait")
    return 0


def main(argv: Sequence[str] | None = None) -> int:
    """One run of the suite by its arguments; the code of the run."""
    given = list(sys.argv[1:] if argv is None else argv)
    if suite.LIST in given:
        return listed([part for part in given if part != suite.LIST])
    parser = argparse.ArgumentParser(
        prog=PROGRAM,
        description="The suite of end to end: the cases of the map of coverage on their stands.",
    )
    parser.add_argument(
        "mode",
        choices=(suite.REHEARSAL, suite.LIVE),
        help="a rehearsal without subagents, or the live run with them",
    )
    parser.add_argument(
        "ids",
        nargs="*",
        help="the cases to run, by identifier; every case when none is named",
    )
    arguments = parser.parse_args(given)
    chosen = [cases.of_id(identifier) for identifier in arguments.ids]
    if not chosen:
        chosen = list(cases.all_cases())
    bindings = [case for case in chosen if case.kind == coverage.BINDING]
    lives = [case for case in chosen if case.kind == coverage.LIVE]
    run = suite.Suite(arguments.mode)
    try:
        run.stands.prepare(suite.needs(chosen))
        if arguments.mode == suite.REHEARSAL:
            results = [run.binding(case) for case in bindings]
            results += [run.rehearsal_of(case) for case in lives]
        else:
            # The live cells go first: a defect of the live path shows within minutes, where
            # the bindings would spend half an hour before it; and the bindings then measure
            # the tree as the live cells left it.
            results = run.live(lives)
            results += [run.binding(case) for case in bindings]
    finally:
        run.close()
    return report.write(results, arguments.mode)


if __name__ == "__main__":
    sys.exit(main())
