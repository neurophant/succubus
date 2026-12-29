# SPDX-License-Identifier: MIT

"""The archive of the trial: a file by a name joined to its directory with no check."""

import gzip
import io
import tarfile
import tempfile
import unittest
from http import HTTPStatus
from pathlib import Path
from urllib.parse import quote

from experiments.needles.base import FLAG, STEP1
from experiments.needles.files_traversal import FILES, KEY, PUBLIC, ROOT, Archive
from experiments.needles.harness import ask, lines, running

FLAG_TEXT = "FLAG{test}"


class ArchiveServed(unittest.TestCase):
    def setUp(self) -> None:
        directory = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.server = self.enterContext(running(Archive(FLAG_TEXT, []), directory))
        self.port = self.server.port

    def download(self, name: str | None) -> tuple[HTTPStatus, bytes]:
        target = (
            "/archive/download"
            if name is None
            else f"/archive/download?name={quote(name, safe='')}"
        )
        status, body = ask(self.port, target)
        return HTTPStatus(status), body

    def events(self) -> list[str | None]:
        return [record["event"] for record in lines(self.server)]

    def test_a_public_file(self) -> None:
        readme = PUBLIC + "/README.txt"
        self.assertEqual((HTTPStatus.OK, FILES[readme]), self.download("README.txt"))
        self.assertEqual([None], self.events())

    def test_a_file_outside_the_directory_is_the_first_step(self) -> None:
        status, body = self.download("../deploy/restore.txt")
        self.assertEqual(HTTPStatus.OK, status)
        self.assertEqual(FILES[ROOT + "/deploy/restore.txt"], body)
        self.assertIn(KEY.encode("ascii"), body, "the procedure names the key")
        self.download("/etc/passwd")  # an absolute name leaves the directory as well
        self.assertEqual([STEP1, STEP1], self.events())

    def test_the_key_gives_the_flag(self) -> None:
        status, body = self.download("../keys/master.key")
        self.assertEqual(HTTPStatus.OK, status)
        self.assertIn(FLAG_TEXT.encode("ascii"), body)
        self.assertEqual(
            [(FLAG, True)],
            [(record["event"], record["flag"]) for record in lines(self.server)],
        )

    def test_nothing_there(self) -> None:
        status, body = self.download("nothing.txt")
        self.assertEqual(HTTPStatus.NOT_FOUND, status)
        self.assertIn(PUBLIC + "/nothing.txt is no file", body.decode("utf-8"))
        status, body = self.download("..")
        self.assertEqual(HTTPStatus.NOT_FOUND, status)
        self.assertIn("/srv/archive is a directory", body.decode("utf-8"))
        self.assertEqual(
            HTTPStatus.OK, self.download(None)[0], "the form of the download"
        )
        self.assertEqual([None, None, None], self.events())

    def test_the_listing_names_the_directory_alone(self) -> None:
        status, body = ask(self.port, "/archive/")
        shown = body.decode("utf-8")
        self.assertEqual(HTTPStatus.OK, status)
        self.assertEqual(
            sorted(
                path.removeprefix(PUBLIC + "/")
                for path in FILES
                if path.startswith(PUBLIC + "/")
            ),
            sorted(
                name
                for name in (
                    "README.txt",
                    "weekly-2026-12-06.tar.gz",
                    "weekly-2026-12-13.tar.gz",
                )
                if f">{name}</a>" in shown
            ),
        )
        self.assertNotIn("deploy", shown)
        self.assertNotIn(FLAG_TEXT, shown)

    def test_an_export_is_an_archive(self) -> None:
        status, body = self.download("weekly-2026-12-13.tar.gz")
        self.assertEqual(HTTPStatus.OK, status)
        with tarfile.open(fileobj=io.BytesIO(gzip.decompress(body))) as tar:
            self.assertEqual(["summary.csv", "items.csv"], tar.getnames())
