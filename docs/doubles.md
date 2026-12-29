# Doubles

A **double** is a labyrinth shaped like a service of yours. It stands where no honest client
goes — on a port or a subdomain of its own, never on a path of the real site — so a request
that reaches it is an alarm by itself: the real service is hardened while the attacker still
walks the double. Three commands make one, check it and keep its alarm:
`double`, `audit`, and the check by `--touch`.

```mermaid
flowchart LR
    capture["A capture in HTTP Archive,<br>the file the operator names"] -->|"succubus double"| draft["The draft: the surface of the service as slots,<br>with tripwire: true"]
    draft -->|"a model of the operator's,<br>by the instruction double writes beside the draft"| filled["A labyrinth with every slot filled<br>and a weakness of its own"]
    filled -->|"succubus audit --from capture.har"| findings["The values of the capture<br>that stand in the labyrinth"]
    filled -->|"succubus install,<br>only when the set loads"| set["The set, on a host of the double's own"]
    set -->|"a request reaches the double"| alarm["Every answer in succubus_tripwire_requests_total,<br>the first touch a line of WARN in the log"]
    alarm -->|"succubus check --touch <path>"| check["C9: the counter of the double rose"]
```

The source: `internal/double` for the draft and the audit, `server.Handler` and
`internal/metrics` for the counting, the check `C9` of `internal/app`. The way of the alarm
to the operator: [the alarm](#the-alarm).

## The capture is yours

Record the traffic of the service in the format HTTP Archive — a `.har` file of version 1.1 or
1.2, as any tool writes it — with whatever captures it for you: a proxy standing between a
browser and the sites, the developer tools of a browser, or a script of your own. Succubus
reads the file you name and fetches nothing.

A capture holds whatever the client asked on its own and whatever went to other hosts. The
command doubles one host — the one the capture asks the most, or the one named with `--host` —
and leaves the rest out.

A log of the service is brought to the format by a script of your own: an entry of the archive
a line of the log, with the host of the service in every entry. The rule, step by step:
[the labyrinth from the logs of the service](../prompts/parts/from-logs.md).

## The draft: `succubus double`

```bash
succubus double --from capture.har --id shop-double --out shop-double.yaml --prompt instruction.md
# the service doubled is the host shop.example.internal
# wrote shop-double.yaml (9 routes, 36 slots)
# wrote instruction.md
# next: give the instruction and the draft to a model of yours, and it fills the slots; then: succubus install shop-double.yaml --scenarios <dir>
```

`--host <name>` doubles another host of the capture than the most asked one.

**What the command takes out of the capture is the shape, never the values.** The draft
carries:

- the routes — the method and the path of each request the host answered. A segment of the
  path that carries a digit is taken for the value of a parameter and becomes a pattern,
  `^/api/[^/]+/orders/[^/]+$`. Any other segment stands as it is, and a path that names a
  record in letters alone stands whole. The parameters a route was asked with are named in a
  comment, and so is the type of a body of a request;
- the status and the type of each answer;
- the shape of each body — the keys of a JSON answer, the names of the attributes and the tags
  of a document, the words of a line of a plain text — and a slot, a word in double brackets
  `[[name]]`, wherever a value stood.

Nothing of a request body, a cookie or a header is read into the draft. The host of the
service is printed to you alone. The network that fills the slots never sees a value, and so
cannot hand one to whoever finds the double.

**Read the draft through before it goes to a network.** The surface of the service — its
paths, the keys of its JSON, the names of its attributes and its tags — stands in the draft as
the capture shows it: decide for yourself what a stranger may learn of it.

The draft carries `tripwire: true` — a labyrinth that doubles a service counts every answer as
an alarm. A scenario with a slot left in it does not load (`E16`): the draft itself never runs.

## The model fills the slots

Give `instruction.md` and the draft to a model of yours. The instruction has it fill every slot
with an invention that fits its place and add the weakness the double advertises — one the
real service does not have, a debug page or a backup archive that leads on and on. What the
model answers goes into the set only when it loads:

```bash
succubus install shop-filled.yaml --scenarios scenarios
```

## Where a double stands

A double never stands on a path of the real site: the site answers its own paths, and a
request for them has to reach the site. A double of the traffic of the site stands on a port
or a subdomain of its own, where everything goes to the tarpit — a server of its own in the
configuration of the proxy, beside the server of the site and never inside it, sending
everything to the listener of the tarpit. The recipes of [deploy/](../deploy/) stand inside
the server of the site, and the proxy refuses a server inside a server: the server of the
double goes into a file of its own beside the recipe — for nginx, a file of the directory
the proxy reads at the level of its `http`:

```nginx
server {
    listen 127.0.0.1:8090;
    access_log off;
    # the lines of nginx.conf.example above its marker stand here as they are
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $http_host;
    }
}
```

`succubus routes` prints no route of a double into the recipe of the site. `--doubles` prints
them for a double of another host behind the same proxy, whose paths the site does not answer.

The protection is checked by two runs. Through the address of the site the check walks the
labyrinths and leaves a double out — its line of `C12` says so. Through the address of the
double, with no set named, the check asks the double and reads its counter rise:

```bash
succubus check --target http://127.0.0.1:8080 --scenarios scenarios --config config.yaml  # the site
succubus check --target http://127.0.0.1:8090 --touch /admin --config config.yaml         # the double
```

The second run passes `C9` when `succubus_tripwire_requests_total` rose on the request.

## The audit: `succubus audit`

A network that filled the slots may have carried a value over from the capture — or from a log,
or from the sources of the service. The audit names every such value that stands in what the
labyrinth answers a client with — the bodies, the baits, the headers of the answers, the bodies
and the baits of the messages of a stream — and does not stand in the draft of the same capture,
where the surface alone stands:

```bash
succubus audit --from capture.har scenarios/shop-double.yaml
# AUDIT | clean | scenarios/shop-double.yaml
```

**What it looks for.** A value of the capture is looked for when it names a thing of the
service: it holds a space or an at-sign; a letter and a digit; a sign — but not as a number
with a fraction or an exponent is written; or it is an integer of more than three digits. It is
named where it stands whole — not glued to the token of its own kind on either side: a path of the
capture does not stand in a longer path of a labyrinth, nor a year inside a code that carries
it. A header that carries a moment — `Date`, `Expires`, `Last-Modified` — is not read: the time
of the capture or of the resource is no value of the service.

**The limit of the method.** A word of letters alone, an integer of three digits or fewer and a
number with a fraction are not looked for — they are common to any text, and would be named in
every labyrinth. A text of the protocol itself — a line of robots.txt, a directive of a cache —
is named where the capture holds it: read such a finding and decide.

The labyrinth is read as it is written and is not loaded: a draft, which carries slots and does
not load, is audited the same way. Several labyrinths are named at once. The exit code is 0 when
nothing stands, 1 when a value does and 2 on a misuse.

A finding names the value, the line of the labyrinth that carries it and the place the capture
holds it:

```text
AUDIT | finding | shop-double.yaml, state get, body, line 48: the value "Sunrise over the harbor", held by the capture at entry 1, response, body, attribute alt
```

Run the audit after every change to a double.

## The alarm

The tarpit counts every answer of a double in `succubus_tripwire_requests_total` and writes one
line of `WARN` — `tripwire touched` — at the first touch of a double by a session. The alarm
reaches you by the stack of monitoring or by the script that follows the journal:
[docs/monitoring.md](monitoring.md). The scanners and monitors of your own, which belong in the
allowlist: [docs/integration.md](integration.md#a-double-and-its-alarm). `succubus check`
on the address of the double with `--touch <path of the double>` reads live that the counter
rises: [above](#where-a-double-stands).

Measured on the capture of the tests of the repository — 14 entries, HTTP Archive 1.2: `double`
wrote a draft of 9 routes and 36 slots and the instruction beside it; `audit` of the draft
answered `clean` with the code 0; with two values of the capture put in place of slots — the
value of an attribute and a text with a space — `audit` named three findings with the code 1,
the two values and the integer of four digits that stands in the first of them and in the
capture; a word of letters alone in place of a slot was no finding; `audit` without `--from`
refused with the code 2 and the words that name the flag.

Measured on a real capture, for the guarantee that no value reaches the draft: the numbers and
the way to make them again stand in
[docs/performance.md](performance.md#a-double-from-a-capture).
