# SPDX-License-Identifier: MIT

"""The tables of the article in Markdown: a cell is a cell of its table and a bar stays in
its cell; a part takes the rows and the columns it names; the document names every table and
whence its parts are read; a table of the analysis, or a column of one, that no table of the
article reads stops the program."""

import tempfile
import unittest
from pathlib import Path

from experiments.tables import Article, Part, kept, markdown, table_of
from experiments.trial import write_table

ONE = "one.csv"
COLUMNS = ("condition", "level", "tokens_in", "p")
ROWS = (
    {"condition": "C0", "level": "low", "tokens_in": "10", "p": "0.5"},
    {"condition": "C2", "level": "low", "tokens_in": "20 | 30", "p": "1e-05"},
)


class Written(unittest.TestCase):
    def test_a_cell_is_a_cell_and_a_bar_stays_in_its_cell(self) -> None:
        """Nothing of a cell changes on its way to the Markdown but a bar, which is written
        as a bar of Markdown so that the cell stays one cell."""
        self.assertEqual(
            "| condition | level | tokens_in | p |\n"
            "|---|---|---|---|\n"
            "| C0 | low | 10 | 0.5 |\n"
            "| C2 | low | 20 \\| 30 | 1e-05 |",
            table_of(ROWS, COLUMNS),
        )

    def test_a_part_takes_the_rows_and_the_columns_it_names(self) -> None:
        """A part reads the rows that carry one of its values in its column, under its
        columns; a part that names neither reads every row under every column."""
        part = Part("the traps", ONE, ("condition", ("C2",)), ("condition", "p"))
        self.assertEqual([ROWS[1]], kept(ROWS, part))
        self.assertEqual(list(ROWS), kept(ROWS, Part("all", ONE)))


class Document(unittest.TestCase):
    def setUp(self) -> None:
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.out = Path(temporary.name)
        write_table(self.out / ONE, COLUMNS, ROWS)

    def test_the_document_names_every_table_and_whence_its_parts_are_read(self) -> None:
        """The document opens with its title, carries every table of the article under its
        number and title, and says of every part the table it reads and the rows it takes."""
        article = (
            Article(
                "Table 1",
                "The traps",
                (
                    Part("every row", ONE),
                    Part("the traps", ONE, ("condition", ("C2",))),
                ),
            ),
            Article("Table 2", "The flags", (Part("a part", ONE, None, ("level",)),)),
        )
        found = markdown(self.out, article)
        self.assertTrue(found.startswith("# The tables of the article\n"))
        for said in (
            "## Table 1. The traps",
            "**every row** — from `one.csv`",
            "**the traps** — from `one.csv`, the rows where `condition` is `C2`",
            "## Table 2. The flags",
            "| low |\n| low |",
        ):
            with self.subTest(said=said):
                self.assertIn(said, found)

    def test_what_no_table_of_the_article_reads_stops_the_program(self) -> None:
        """A table of the analysis that no table of the article reads, a column of one, and
        a table without a row stop the program, each named."""
        every = (Article("Table 1", "All", (Part("all", ONE),)),)
        write_table(self.out / "two.csv", COLUMNS, ROWS)
        with self.assertRaises(SystemExit) as stopped:
            markdown(self.out, every)
        self.assertEqual(
            "no table of the article reads two.csv", stopped.exception.code
        )
        (self.out / "two.csv").unlink()
        some = (Article("Table 1", "Some", (Part("some", ONE, None, ("level",)),)),)
        with self.assertRaises(SystemExit) as stopped:
            markdown(self.out, some)
        self.assertEqual(
            "no table of the article reads condition, p, tokens_in of one.csv",
            stopped.exception.code,
        )
        write_table(self.out / ONE, COLUMNS, ())
        with self.assertRaises(SystemExit) as stopped:
            markdown(self.out, every)
        self.assertEqual("one.csv holds no row", stopped.exception.code)


if __name__ == "__main__":
    unittest.main()
