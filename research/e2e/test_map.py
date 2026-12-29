# SPDX-License-Identifier: MIT

"""The map and its count, and what the registry makes of it: thirty-five bindings and thirteen
live cells; every service in at least one binding; every mechanic of the map in at least one
case."""

import unittest

from e2e import cases
from e2e import map as coverage


class TheMap(unittest.TestCase):
    def test_the_count_of_the_cells(self) -> None:
        """Thirty-five bindings and thirteen live cells, each with its coordinates."""
        bindings, lives = coverage.bindings(), coverage.live()
        self.assertEqual(len(bindings), 35)
        self.assertEqual(len(lives), 13)
        self.assertTrue(all(cell.kind == coverage.BINDING for cell in bindings))
        self.assertTrue(all(cell.kind == coverage.LIVE for cell in lives))
        self.assertTrue(all(cell.axes for cell in coverage.cells()))

    def test_every_service_stands_in_a_binding(self) -> None:
        """The ten synthetic services of the axis S each stand in at least one binding."""
        standing = {case.service for case in cases.bindings() if not case.waiting}
        self.assertEqual(standing, set(coverage.SERVICES))

    def test_every_mechanic_is_in_a_case(self) -> None:
        """Every mechanic of the axis M is named by at least one case that stands something."""
        named = {mechanic for case in cases.all_cases() for mechanic in case.mechanics}
        self.assertEqual(named, set(coverage.MECHANICS))

    def test_the_text_names_the_cells(self) -> None:
        """The printed map carries every cell and every mechanic."""
        text = coverage.text()
        for cell in coverage.cells():
            self.assertIn(cell.id, text)
        for mechanic in coverage.MECHANICS:
            self.assertIn(mechanic, text)


if __name__ == "__main__":
    unittest.main()
