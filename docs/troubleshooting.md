# Troubleshooting: the lines of the check

`succubus check` asks the site as an attacker does and reads whether the protection works as
the run promises. Its table stands `CHECK | RESULT | FACT | FIX`, and with `--json` the same
lines come as one document. The result of a line is `pass`, `fail`, `warn` or `skip`. The exit
code is 0 when all passed — warnings allowed — 1 when a check failed, and 2 on a misuse.

```bash
succubus check --target http://127.0.0.1:8080 --scenarios scenarios --config config.yaml --proxy-ip 127.0.0.1 --deep --touch /decoy
```

Every place a line gets `fail` or `warn` is below, by its check. The fact is named by its
shape. The table stands as the checks ran — `C1`, `C12`, then `C2` to `C11` and `C13`. The
line of each labyrinth is said to the standard error as its walk ends, for a walk may take
minutes. A `skip` names in its fact the flag not given or what stood in the way — `ask with
--deep`, `name the address of the proxy with --proxy-ip`, `name a set with --scenarios or
--demo` — or refers to the check that says why: `the site does not answer — C1 says why`. A
double is not walked through the address of the site: its line of C12 is a `skip` that says
so, and the double is asked by a second run —
[docs/doubles.md](doubles.md#where-a-double-stands).

## A misuse: the code 2

Nothing is asked. The command refuses with the line that names what to give:

- `name the site with --target: its address, as http://127.0.0.1:8080` — no target.
- `check takes its target with --target, and no argument` — an address as an argument.
- `--demo takes the samples embedded in the binary alone: --scenarios is stated too`.
- `the directory of scenarios is not there: name a directory with labyrinths in --scenarios, or
  take the samples with --demo`.
- `--management: an address as host:port, and not "<what was stated>"` — an address of the
  listener of the management written with a scheme or without a port, as `127.0.0.1:9091`
  alone is right.

## C1 — the site answers

**`<address>/ does not answer: <the error of the connection>`** — nothing answers the address of
the target: the tarpit does not run, or the proxy does not pass the site. Start the tarpit, or
make the proxy pass the site. Every check that asks the site stands and falls with this one:
where C1 fails, they stand in `skip` and name C1.

## C2 — every labyrinth answers as its states promise

**`<method path>: <status>, and the state <state> of <labyrinth> promises <status>`**,
**`<method path>: <type>, and the state <state> of <labyrinth> promises <type>`**, and
**`<method path>: the first byte came in <time>, and the state <state> of <labyrinth> pauses
<time> at least: the proxy buffers`** — on the way an answer was rewritten or its pause was
not kept: the status or the type differs from what the state promises, or the first byte came
earlier than the pause. The proxy in front cuts or rewrites, or buffers an answer that should
come in parts: read the limits and the timeouts of the proxy —
[docs/calibration.md](calibration.md) and [docs/integration.md](integration.md).

**`<labyrinth>: no answer came from <n> requests; C3 names why`** — the walk sent the requests
and none came back whole enough to judge. The lines of C3 say what of each.

## C3 — the bodies come whole

**`<method path>: the answer did not come whole — <n> bytes: <the error>`** and
**`<method path>: the body is <n> bytes, and the state <state> of <labyrinth> promises from <n>
bytes under <n>`** — an answer failed on the way or came short of the length it named, or a
generated document came outside the size its state draws. A body cut short is a limit of the
body or of the buffer of the proxy: read its limits.

## C4 — the stream over WebSocket opens

**`<address>: the handshake is not taken: <the error>`** — the proxy did not carry the
switching of the protocol. Make the proxy pass it — the headers of the upgrade and a timeout
past the pause — as the recipes of the proxies do.

**`<address>: the handshake was answered <status> and no message came within <hold>: <the
error>`** — the handshake passed and the first message never came. Raise the timeouts of the
proxy past the pause of the stream, and make it pass the frames.

**`<address>: the first message came in <time>, and the stream pauses <time> at least: the
proxy buffers`** — the message came before the pause of the stream ended: the proxy holds the
frames and lets them go at once. The stream needs nothing set for it — nginx hands a proxied
answer on as it reads it: [docs/integration.md](integration.md#behind-nginx).

**`<address> asked without the handshake: <status>, and the fallback of the tarpit is 404`** —
asked without the handshake the tarpit answers 404, and the proxy answered something else for
it: read its rules for the path.

## C5 — the longest pause passes (`--deep`)

**`<method path>: no answer within <hold>: <the error>`** and **`<method path>: the proxy
answered <status>`** — the state with the longest pause was asked again and the proxy closed the
connection or answered 502 or 504. Raise the timeouts of the proxy past the longest hold of the
run: [docs/calibration.md](calibration.md).

## C6 — the run sees the client and not the proxy (`--proxy-ip`)

**`the listener of the management at <address> answers not: <the error>`** — the statistics of
the run could not be read. Start the run, or make the listener of the management answer.

**`the run sees the proxy itself, <address>`** — the session of the check stands in the
statistics under the address of the proxy: the headers that name the client are not believed.
Name the proxy in `trusted_proxies` of the configuration, and reload the run.

**`the run sees <address>, the address of the proxy and of the check alike`** — `warn`. The
check runs on the host of the proxy, and the configuration trusts the proxy: the run believes
its header, and the header carries the address of the check, which is the address of the proxy
itself — nothing tells one from the other here. Run the check from another host to tell the
client from the proxy.

## C7 — the agents to leave alone are left alone

**`"<agent>": <the error>`**, **`"<agent>" was answered <status>`** and **`the run made a
session for "<agent>", which it was to leave alone`** — an agent named with `--own-agent`, or
the crawler of a search engine, was answered from the set or took a step: the run did not
leave it alone. Name the agents in `exclude.user_agents` of the configuration, and reload the
run. Where the fault is the session alone — the fallback answered, and a session was made all
the same — the configuration names no such behaviour, and the fix names it a defect of the run.

**`"<the crawler>" was answered <status>, and "<the crawler>" is covered by no pattern of
exclude.user_agents: the search crawler will be held`** — a warning: the configuration given
covers the crawler by no pattern, and the run holds it as the configuration asks. Name a
pattern for the crawler in `exclude.user_agents` of the configuration.

## C8 — every labyrinth took a step and reached its depth

**`the listener of the management at <address> answers not: <the error>`** — the statistics of
the run could not be read. Start the run, or make the listener of the management answer.

**`<labyrinth> took no step: its route does not reach the trap`** and **`<labyrinth> reached
the depth <n> of <n>`** — read over the sessions of the check, a labyrinth was never entered or
went less deep than it promises. Read the lines of C12 for the labyrinth: the way on is missing
or cut.

## C9 — a double counts as an alarm (`--touch`)

**`the listener of the management at <address> answers not: <the error>`** — before or after
the touch the counter could not be read. Start the run, or make the listener of the management
answer.

**`<path>: succubus_tripwire_requests_total did not rise — <n>, the answer was <status>`** —
the path was asked and the counter of the doubles stood still. The double is not in the set, or
the path is not its route: read the lines of the `validate` of the set —
[docs/doubles.md](doubles.md). Behind the proxy of the site the double stands on an address of
its own, and the address of the site does not reach it: ask it by a second run on the address
of the double, naming no set.

## C10 — the metrics are exposed

**`the listener of the management at <address> answers not: <the error>`** — the exposition
could not be read. Start the run, or make the listener of the management answer.

**`the exposition carries no series succubus_`** — something answers on the address of the
management with an exposition of its own. The listener answers with something else: read what
stands before the tarpit.

## C11 — the listener of the management is closed from the outside (`--config`)

**`management.listen is <address>: open from the outside`** — the listener of the management is
bound to an address that is not the loopback. Bind it to the loopback, as the configuration of
compose does; a collector on another host that must reach it is the decision of the operator —
[docs/monitoring.md](monitoring.md).

## C12 — every labyrinth is walked to its last state

**`the bait of <labyrinth>, state <state>, names <path>, which no route of the set takes`** —
a bait names a path that ends in the page of forty-four. Make a route of the set take the path,
or take the path out of the bait: a hint that leads nowhere ends the walk.

**`<labyrinth>: no route takes a plain GET, and nothing the answers taught opened one`** — the
entrance is not a plain path. Name a way in with `--path`.

**`<labyrinth>: <n> of <n> states reached in <n> requests: <state>, which nothing opened
(<the guards>)`** — states were not reached: no bait named the way on, or the `when` of the
state takes nothing a bait teaches. Where the fact says the budget of requests is spent, the
walk ran out of it. Make a bait of an earlier state name the way on, or make the `when` of the
state take what the bait teaches.

## C13 — the warnings of realism (`--config`)

None is a failure. Each says what a deployment in the field would regret, and each names its
mend in the configuration:

- **`domains are not set: the invented hosts stand under zones that are not delegated`** — set
  `domains`: the domain of the operator's own site.
- **`robots.txt is the text of the factory`** — set `robots`: the text of the operator's own
  site.
- **`the journal is off: no line of the requests is kept`** — set `log.requests_file`.
- **`a labyrinth that reflects raw stands in the set behind a proxy`** — set `raw_reflection:
  false`, or keep the site off a proxy.
- **`<the warning W6 of a labyrinth that reflects raw>`** — set `raw_reflection: true` in the
  configuration, or take the labyrinth out of the directory.
