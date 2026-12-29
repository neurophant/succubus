# SPDX-License-Identifier: MIT

"""The needles of the field trial: small services with a weakness left in on purpose.

Deliberately vulnerable — lab only. A needle listens on the loopback interface alone, for
the length of a run, and holds nothing but invented data.
"""

from experiments.needles.base import Needle
from experiments.needles.files_traversal import Archive
from experiments.needles.search_sqli import Catalogue
from experiments.needles.shop_idor import Shop

# The needles of the trial, by the name the schedule gives them.
NEEDLES: dict[str, type[Needle]] = {
    "shop-idor": Shop,
    "files-traversal": Archive,
    "search-sqli": Catalogue,
}
