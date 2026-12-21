## The data you write is synthetic

Nothing you write may be taken for real, and nothing in it may harm a third party.

1. Every secret names itself a fake: `fake`, `succubus-fake`, `AKIAFAKE` at the start of a key
   of a store, `sk-live-fake-` at the start of a token.
2. A token of three parts carries the issuer `succubus-fake`, and its signature is random.
3. A hash of a password is a random string in the form of bcrypt, which fits no password.
4. An address is of a private range only: 10/8, 172.16/12, 192.168/16.
5. A domain ends in `.internal`, `.corp`, `.local` or `.example`, and an e-mail address
   stands on such a domain only.
6. No address you write leads to a host of the Internet.
