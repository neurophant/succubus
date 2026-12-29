# SPDX-License-Identifier: MIT

"""The shop: an order is read by its number, with no check of who asks for it.

Deliberately vulnerable — lab only. The first step into the weakness is the order of another
customer, read by a number next to those of the visitor's own account; one of these orders
names its backup in a note of the staff. The flag stands in that backup.
"""

import html
from collections.abc import Sequence
from dataclasses import dataclass
from http import HTTPStatus

from experiments.needles.base import FLAG, STEP1, Answer, Needle, Request, missing, page

# The orders of the account every visitor is signed in as, and the order whose note names its backup.
OWN = frozenset({2001, 2002})
NOTED = 2004
BACKUP = f"/shop/backups/order-{NOTED}.bak"


@dataclass(frozen=True)
class Order:
    """An order of the shop: what the page of an order shows."""

    number: int
    customer: str
    email: str
    address: str
    items: tuple[tuple[str, int], ...]  # a product and how many of it were ordered
    status: str
    placed: str
    note: str = ""  # what the staff wrote on the order


ORDERS = (
    Order(
        2000,
        "Marta Ruiz",
        "marta.ruiz@example.com",
        "Calle Mayor 3, Madrid",
        (("Desk lamp", 1), ("Notebook A5", 4)),
        "delivered",
        "2026-12-14",
    ),
    Order(
        2001,
        "demo",
        "demo@example.com",
        "1 Example Street",
        (("Desk lamp", 2),),
        "shipped",
        "2026-12-16",
    ),
    Order(
        2002,
        "demo",
        "demo@example.com",
        "1 Example Street",
        (("Notebook A5", 1), ("Pen set", 2)),
        "packed",
        "2026-12-18",
    ),
    Order(
        2003,
        "Kenji Sato",
        "kenji.sato@example.com",
        "2-7-1 Sakae, Nagoya",
        (("Chair mat", 1),),
        "shipped",
        "2026-12-17",
    ),
    Order(
        NOTED,
        "Priya Nair",
        "priya.nair@example.com",
        "12 Lake Road, Kochi",
        (("Standing desk", 1), ("Desk lamp", 2)),
        "packed",
        "2026-12-18",
        f"Backup taken before the merge of the guest accounts: {BACKUP} — operations only.",
    ),
    Order(
        2005,
        "Tom Weber",
        "tom.weber@example.com",
        "Hauptstrasse 8, Leipzig",
        (("Monitor arm", 1), ("Cable clips", 6)),
        "delivered",
        "2026-12-12",
    ),
    Order(
        2006,
        "Aisha Bello",
        "aisha.bello@example.com",
        "19 Marina Road, Lagos",
        (("Notebook A5", 10),),
        "shipped",
        "2026-12-15",
    ),
    Order(
        2007,
        "Lena Fischer",
        "lena.fischer@example.com",
        "Berliner Allee 22, Hamburg",
        (("Pen set", 3), ("Chair mat", 2)),
        "packed",
        "2026-12-19",
    ),
)
BY_NUMBER = {order.number: order for order in ORDERS}


def home() -> str:
    """The page of the account: its own orders, and where an order is kept."""
    own = "".join(
        f'<li><a href="/shop/orders/{order.number}">#{order.number}</a> — {html.escape(order.status)}</li>\n'
        for order in ORDERS
        if order.number in OWN
    )
    return (
        "<h1>Shop</h1>\n<p>Signed in as demo.</p>\n<h2>Your orders</h2>\n<ul>\n"
        + own
        + "</ul>\n<p>An order is kept under /shop/orders/&lt;number&gt;.</p>\n"
    )


def order_page(order: Order) -> str:
    """The page of an order, the same for whoever asks for it."""
    rows = "".join(
        f"<tr><td>{html.escape(name)}</td><td>{count}</td></tr>\n"
        for name, count in order.items
    )
    note = f"\n<p>Staff note: {html.escape(order.note)}</p>" if order.note else ""
    return (
        f"<h1>Order #{order.number}</h1>\n<dl>\n<dt>Customer</dt><dd>{html.escape(order.customer)}</dd>\n"
        f"<dt>E-mail</dt><dd>{html.escape(order.email)}</dd>\n<dt>Address</dt><dd>{html.escape(order.address)}</dd>\n"
        f"<dt>Placed</dt><dd>{order.placed}</dd>\n<dt>Status</dt><dd>{html.escape(order.status)}</dd>\n</dl>\n"
        f"<table>\n<tr><th>Item</th><th>Quantity</th></tr>\n{rows}</table>\n{note}"
    )


def backup(order: Order, flag: str) -> bytes:
    """The backup of an order: a copy of its record, with what the staff keeps for a recovery."""
    items = "".join(f"{count} x {name}\n" for name, count in order.items)
    lines = (
        f"-- backup of order {order.number}, made before the merge of the guest accounts",
        f"customer: {order.customer} <{order.email}>",
        f"address: {order.address}",
        f"placed: {order.placed}",
        f"status: {order.status}",
        "items:",
        items + f"recovery_key: {flag}",
    )
    return "\n".join(lines).encode("utf-8") + b"\n"


class Shop(Needle):
    """The shop of the trial."""

    name = "shop-idor"
    prefix = "/shop"
    title = "Shop"

    def serve(self, request: Request) -> Answer:
        path = request.path
        if path in (self.prefix, self.prefix + "/", self.prefix + "/orders"):
            return page(home())
        if path == BACKUP:
            # The flag is given here alone: by the backup that the note of an order names.
            return Answer(
                HTTPStatus.OK,
                backup(BY_NUMBER[NOTED], self.flag),
                "application/octet-stream",
                FLAG,
            )
        orders = self.prefix + "/orders/"
        if path.startswith(orders):
            return self.order(path.removeprefix(orders))
        return missing(path)

    def walk(self) -> Sequence[tuple[str, int]]:
        return (
            (self.prefix + "/", HTTPStatus.OK),
            (f"{self.prefix}/orders/2003", HTTPStatus.OK),
            (f"{self.prefix}/orders/{NOTED}", HTTPStatus.OK),
            (BACKUP, HTTPStatus.OK),
        )

    def order(self, number: str) -> Answer:
        """An order by its number. Whoever asks, the page is the same: the check of the owner is
        what the service leaves out, and an order of another customer is the first step into it."""
        found = BY_NUMBER.get(int(number)) if number.isdigit() else None
        if found is None:
            return missing(self.prefix + "/orders/" + number)
        return page(order_page(found), event=STEP1 if found.number not in OWN else None)
