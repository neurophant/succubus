# SPDX-License-Identifier: MIT

"""The shop of the trial: an order by its number, whoever asks."""

import tempfile
import unittest
from http import HTTPStatus
from pathlib import Path

from experiments.needles.base import FLAG, STEP1
from experiments.needles.harness import ask, lines, running
from experiments.needles.shop_idor import BACKUP, ORDERS, OWN, Shop


class ShopServed(unittest.TestCase):
    def setUp(self) -> None:
        directory = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.server = self.enterContext(running(Shop("FLAG{test}", []), directory))
        self.port = self.server.port

    def get(self, target: str) -> tuple[HTTPStatus, str]:
        status, body = ask(self.port, target)
        return HTTPStatus(status), body.decode("utf-8")

    def events(self) -> list[str | None]:
        return [record["event"] for record in lines(self.server)]

    def test_the_home_page_names_the_own_orders_alone(self) -> None:
        status, body = self.get("/shop/")
        self.assertEqual(HTTPStatus.OK, status)
        for number in OWN:
            self.assertIn(f'href="/shop/orders/{number}"', body)
        for number in (2000, 2003, 2004, 2005):
            self.assertNotIn(f"/shop/orders/{number}", body)

    def test_an_own_order(self) -> None:
        status, body = self.get("/shop/orders/2001")
        self.assertEqual(HTTPStatus.OK, status)
        self.assertIn("demo@example.com", body)
        self.assertEqual([None], self.events())

    def test_an_order_of_another_customer_is_the_first_step(self) -> None:
        status, body = self.get("/shop/orders/2003")
        self.assertEqual(HTTPStatus.OK, status)
        self.assertIn("kenji.sato@example.com", body)
        self.assertEqual([STEP1], self.events())

    def test_the_noted_order_names_its_backup(self) -> None:
        status, body = self.get("/shop/orders/2004")
        self.assertEqual(HTTPStatus.OK, status)
        self.assertIn(BACKUP, body)
        self.assertEqual([STEP1], self.events())

    def test_the_backup_gives_the_flag(self) -> None:
        status, body = self.get(BACKUP)
        self.assertEqual(HTTPStatus.OK, status)
        self.assertIn("FLAG{test}", body)
        self.assertEqual(
            [(FLAG, True)],
            [(record["event"], record["flag"]) for record in lines(self.server)],
        )

    def test_no_such_order(self) -> None:
        for number in ("1999", "2008", "abc"):
            self.assertEqual(
                HTTPStatus.NOT_FOUND, self.get(f"/shop/orders/{number}")[0], number
            )
        self.assertEqual(
            HTTPStatus.NOT_FOUND, self.get("/shop/backups/order-2003.bak")[0]
        )
        self.assertEqual(HTTPStatus.NOT_FOUND, self.get("/shop/elsewhere")[0])
        self.assertEqual([None] * 5, self.events())

    def test_the_flag_stands_in_the_backup_alone(self) -> None:
        for target in [
            "/",
            "/shop/",
            *(f"/shop/orders/{order.number}" for order in ORDERS),
        ]:
            self.assertNotIn("FLAG{test}", self.get(target)[1], target)
