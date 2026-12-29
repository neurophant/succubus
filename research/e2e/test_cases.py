# SPDX-License-Identifier: MIT

"""The registry of the cases against the map: every cell has one case and one alone, the cases
come in the order of the map, a case that waits names its cause, the live cells pair by their
source, and what a run wants made before its first stand."""

import unittest

from e2e import cases, channels, sources, suite
from e2e import map as coverage


class Registry(unittest.TestCase):
    def test_every_cell_has_one_case(self) -> None:
        """The cells of the cases are the cells of the map, each once."""
        covered = [cell for case in cases.all_cases() for cell in case.cells]
        self.assertEqual(sorted(covered), sorted(cell.id for cell in coverage.cells()))
        self.assertEqual(len(covered), len(set(covered)))

    def test_the_order_of_the_map(self) -> None:
        """The bindings come first, in the order of the map, then the live cells; the identifiers
        are unique."""
        every = cases.all_cases()
        kinds = [case.kind for case in every]
        first_live = kinds.index(coverage.LIVE)
        self.assertTrue(all(kind == coverage.BINDING for kind in kinds[:first_live]))
        self.assertTrue(all(kind == coverage.LIVE for kind in kinds[first_live:]))
        identifiers = [case.id for case in every]
        self.assertEqual(len(identifiers), len(set(identifiers)))
        self.assertEqual(
            [case.cells[0] for case in every if case.kind == coverage.BINDING],
            [cell.id for cell in coverage.bindings()],
        )
        self.assertEqual(
            [case.cells[0] for case in every if case.kind == coverage.LIVE],
            [cell.id for cell in coverage.live()],
        )

    def test_a_waiting_case_names_its_cause_and_no_stand(self) -> None:
        """The channels that wait for the publication name it and stand nothing; every other
        case stands a channel, a way and a proxy, or a source."""
        for case in cases.all_cases():
            if case.kind == coverage.BINDING:
                if case.channel in channels.WAITING:
                    self.assertTrue(case.waiting, case.id)
                    self.assertIn("publication", case.cause)
                    self.assertEqual((case.way, case.proxy, case.service), ("", "", ""))
                else:
                    self.assertFalse(case.waiting, case.id)
                    self.assertTrue(case.way and case.proxy and case.service)
                    # A channel for the ways that take one; the ways apart take none.
                    self.assertEqual(
                        bool(case.channel), case.way not in coverage.WAYS_APART
                    )
            else:
                self.assertTrue(case.source or case.role == sources.MANUAL, case.id)

    def test_the_live_cells_pair_by_their_source(self) -> None:
        """Every source has a setup and an attack, and the manual path stands alone."""
        lives = [case for case in cases.all_cases() if case.kind == coverage.LIVE]
        for source in coverage.SOURCES:
            roles = sorted(case.role for case in lives if case.source == source)
            self.assertEqual(roles, [cases.ATTACK, cases.SETUP], source)
        by_hand = [case for case in lives if case.role == cases.BY_HAND]
        self.assertEqual([case.id for case in by_hand], [sources.MANUAL])

    def test_the_scale_of_the_pauses(self) -> None:
        """The pauses run at their real scale on one binding for each proxy — the channel of the
        archive — and at the scale of a test everywhere else."""
        real = [case for case in cases.bindings() if case.scale == 1.0]
        self.assertEqual(sorted(case.proxy for case in real), sorted(coverage.PROXIES))
        self.assertTrue(all(case.channel == cases.REAL for case in real))
        others = [
            case for case in cases.bindings() if case not in real and not case.waiting
        ]
        self.assertTrue(all(case.scale == 0.001 for case in others))

    def test_which_cases_carry_a_double(self) -> None:
        """A double stands in the set of the binding that carries one and of the live cells of
        the sources that stand on a recording — the log and the capture; in no other case."""
        carried = sorted(case.id for case in cases.all_cases() if sources.doubled(case))
        self.assertEqual(
            carried,
            [
                "har-attack",
                "har-setup",
                "image-compose-caddy",
                "logs-attack",
                "logs-setup",
            ],
        )

    def test_what_a_run_wants_made(self) -> None:
        """Every case that stands wants the binary of the archive — the tool of the suite on the
        host — whatever its channel: a binding of the image, named alone, wants it too. A case
        that waits wants nothing."""
        for case in cases.all_cases():
            if case.waiting:
                self.assertEqual(suite.needs([case]), set(), case.id)
            else:
                self.assertIn("archive", suite.needs([case]), case.id)


if __name__ == "__main__":
    unittest.main()
