# Architecture

Succubus is one binary with no model in it. It listens on two addresses, answers HTTP from
scenarios by plain computation, opens no connection to anywhere, and the run writes one file —
the journal of the requests — only when the operator names it. The commands of an author in
the same binary write the files the operator names and nothing else.

## The packages

| Package | What it holds |
|---|---|
| `scenario` | The format of a scenario: its types, the loading of a directory, the validation of a set — from a directory or from bytes — the matching of a request against a `when`, the payload of a request, the slot of a skeleton refused, and the replacing of one scalar in the text of a file |
| `engine` | Sessions and their tracks, the routing of a request to a scenario, the step of a track, the seeds |
| `generator` | Fake values, templates rendered, documents generated — each a function of the seed of a response |
| `tarpit` | The pause before an answer, the giving of a body in parts, and the stream of messages over a connection of WebSocket |
| `tokens` | The estimate of the tokens of a body |
| `config` | What the operator sets: the types, the defaults, the validation |
| `metrics` | The registry of the run — what is counted, and its two reports: Prometheus and the document of the statistics |
| `dashboard` | The frames of the statistics drawn on the terminal |
| `journal` | The port of the journal of the requests: the entry of one request and the interface that takes it |
| `journalfile` | The journal of the requests kept in a file |
| `server` | The two listeners and the pipeline of a request, with the handshake of WebSocket and the making of every message of a stream |
| `app` | The assembly: the options of the command line, the load of a standing set, what a scenario may ask for under a configuration, the run with its signals |
| `templates` | The skeletons of the labyrinths, embedded in the binary: one file per class; and the table of the classes, which of them imitate a weakness |
| `skeleton` | The reading of a skeleton, the filling of its slots from a seed, and the ring closed over scenarios |
| `prompts` | The instructions for the neural network of the user, embedded in the binary, and the parts they share |
| `prompt` | The assembly of an instruction with what a command fills into it |
| `cve` | The records of the CVE List read from a local copy, the selection by what an operator asks, and the reading of the table of the classes |
| `double` | The reading of a capture in the format HTTP Archive, the surface of one host of it, and the draft of a double made of it — a slot where every value stood — with the description of the surface an instruction carries |
| `cmd/succubus` | The commands `serve`, `validate`, `version`, `new`, `prompt`, `install`, `chain`, `cve` and `double`; the composition root, which opens the journal and hands its port to the run |

The subject — the format, the sessions, the documents, the pause and the stream, the
estimate — depends on nothing above it. `scenario`, `generator`, `tarpit`, `tokens`, `config`
and `journal` import none of the other packages of the product. So does `double`, beside
them: it reads a capture and writes its draft as text, in the form the loader reads. Above them:

| Package | Imports, of the product |
|---|---|
| `engine` | `scenario` |
| `metrics` | `engine`, `tokens` |
| `dashboard` | `metrics` |
| `journalfile` | `journal` |
| `server` | `config`, `engine`, `generator`, `journal`, `metrics`, `scenario`, `tarpit`, `tokens` |
| `app` | `config`, `dashboard`, `engine`, `journal`, `scenario`, `server` |
| `skeleton` | `scenario` |
| `prompt` | `scenario` |
| `cve` | `scenario` |
| `cmd/succubus` | `app`, `cve`, `double`, `journal`, `journalfile`, `prompt`, `prompts`, `scenario`, `skeleton`, `templates` |

`templates` and `prompts` hold no logic: the directive that embeds a directory has to stand
in it, so each carries one small package that hands out the files embedded.

Sessions live in memory; there is no storage layer under them. The journal of the requests
is the one place a run writes, and it stands behind a port: `server` and `app` know the port
alone, `journalfile` implements it, and the composition root opens the file and hands the
port to the run.

## The life of a request

Every request of the catch-all walks one pipeline, in this order. Each stage that refuses
answers at once with the plain page of forty-four and counts why.

1. **The line of the journal.** When a journal keeps the requests, the line of this one is
   begun before any work: what the request says of itself and of its client. Without a
   journal no line is built.
2. **The address of the client.** The address of the connection — unless it is one of the
   `trusted_proxies`: then the address the proxy reports in `X-Real-IP`, or in
   `X-Forwarded-For` read from its end past every trusted address.
3. **The exclusions.** A user agent, a network or a path of `exclude` is left alone.
   `/robots.txt` gets `Disallow: /` when `serve_robots` is on.
4. **The streams.** A place among the `limits.max_concurrent_streams` answers that may be
   served at once; none free means no wait.
5. **The body.** Inside the limits the body of the request is read, up to
   `limits.max_body_read_kb`: always when a journal keeps the requests, otherwise only when
   a scenario matches against the body.
6. **The session.** Looked up by the address of the client, or by the address and the user
   agent (`session.key`); made at the first request. A session lives `session.ttl` after its
   last request, and over `session.max` the one seen longest ago is dropped.
7. **The route.** A track of the session first, then a scenario not walked yet
   ([the scenario format](scenario-schema.md#a-request-finds-its-scenario)). No route is the
   fallback.
8. **The step.** The track moves and the state that answers is found. A double is touched
   here: when the scenario carries `tripwire` and the session touches it for the first time, a
   line of alarm — the scenario, the address and the agent — is written to the log at once,
   whatever comes of the answer.
9. **The answer.** Memory for the body is taken from the budget first — at once, or after a
   wait of at most `limits.budget_wait` — then the body is made: the template rendered, or
   the document generated with the bait inside. No memory in time is the fallback, counted
   as a rejection by the budget.
10. **The slow giving.** The pause of `delay_ms`, the headers, then the body — at once, or in
    parts with a pause after each when the state streams. A write deadline of
    `limits.max_hold` bounds the whole answer. A client that ends its request, or a write
    that fails, ends the answer where it stands.
11. **The count.** What the client took — bytes, an estimate of tokens, the time it was held,
    whether it left — goes into the metrics and into the session.
12. **The journal.** The line of the request ends with what came of it and what the client
    got, and goes into the journal.

A panic in the pipeline costs the one request, never the server: it is logged with its stack
and the client gets a plain page of five hundred. The line of the journal was begun before
the work, so it comes through: the request stands in the journal as rejected, with the
reason `panic`.

**A stream over WebSocket.** A state with the block `websocket` leaves the pipeline after
the step. A request that does not switch to WebSocket gets the fallback at once, counted as
one and journaled with the reason `no_upgrade`. One that does gets the handshake, and then
the messages of the cycle of the state with a pause before each, until the client leaves or
`limits.max_hold` passes — then the server closes the connection itself. Every message is
made as the answer of stage 9 is, from the seed of its own number; a document of a message
takes the memory of the budget for the time of that message alone. What the client sends
back is read and kept nowhere. The place among the streams is held for the whole connection,
and the count and the journal take the connection as one answer of the state.

Every answer carries `X-Content-Type-Options: nosniff`; an answer in HTML also carries a
policy of content that lets nothing of it run — unless the state says `reflect: raw`: such
an answer repeats the payload as the client sent it and carries no policy. No header of the
tarpit names it.

## The standing set and its changes

A run answers from a standing set: the configuration with the scenarios loaded and validated
under it, held as one value that a request reads once. `SIGHUP` loads both again — what
loads takes the place of the standing set, and what does not leaves it, with the error in
the log and a count in `succubus_config_reload_total`. An answer in flight goes on from the
set it started with. `SIGINT` and `SIGTERM` stop the run, letting the answers in flight end.
A connection over WebSocket is not waited for: it ends with the run, and its line is not
written.

The two addresses of the listeners are the ones the run started with: a changed `listen` or
`management.listen` needs a restart. So is the file of the journal: a changed
`log.requests_file` needs a restart too.

## The commands of an author

Six commands of the same binary serve the one who writes scenarios. None opens a connection and
none touches a process; each writes only the files the operator names — or the standard output
— and never over an existing file: what is written takes its place whole, under a name of its
own first. `new`, `install` and `chain` check a scenario the way `validate` does, under the
limits of the configuration of the working directory, and write nothing that does not load;
`double` writes a draft that does not load until a network of the user fills its slots.

- **`new`** fills a skeleton. A skeleton is a file of `templates/` made of two documents: the
  block — its identifier, the weaknesses it imitates and its slots, each with its choices and
  its default — and the scenario of the format, whose names, paths and texts stand in slots,
  a word in double brackets. The second document is read as text and not as YAML, for until
  its slots are filled it is none: a slot inside a flow mapping opens a list. A slot takes the
  value `--set` gives it, else a choice drawn from the seed, else its default. One stream of
  random numbers is made from the seed and every slot draws from it in the order of the
  alphabet: the same seed makes the same file. `--id` puts another identifier in the place of
  the one the scenario names, and the rest of the text stands as it was — the new value is
  written in the place of the one scalar, at the line and the column the parser gave it.
- **`prompt`** prints an instruction. The text stands in `prompts/`, embedded; a place of the
  instruction — a name in double braces that the format does not know — takes the part a
  command gives, or the file of a part the instructions share, and the instruction is
  refused while one of its places stands unfilled. The places of the format stay: the network
  that reads the instruction writes them into the labyrinth. `new-labyrinth` carries a
  skeleton with its slots unfilled; `cve` carries a record of a local copy of the CVE List —
  what it says, its product, its weaknesses and its links — and the skeleton of the first of
  its weaknesses that the table of the classes names, or stands without one. The instruction
  names no model and carries no key: the network is the user's own and stands outside the
  binary. The instruction `double` stands on a capture, and the command `double` writes it:
  `prompt double` is refused.
- **`install`** checks a file as a member of the set of the directory — the identifier taken
  by another file, a path another scenario routes — and copies it there when the set loads.
  It then names the next action: a server that runs takes the set on a reload.
- **`cve`** picks records of a local copy of the CVE List — the directory the operator names,
  read whole on each run, for the command keeps no index — by a day of publication, by the
  catalog of known exploited vulnerabilities of CISA, by a product or a vendor and by a
  weakness, and names for each the skeletons that imitate its weaknesses, as the table of the
  classes in `templates/cwe.yaml` says. A record its authority rejected is left out, and so is
  one that does not read — of the latter the command says under the table how many the copy
  holds and names the first. Under the table the command prints the designation and the license
  the CVE List asks a copy to carry. The binary fetches neither the records nor the catalog.
- **`double`** writes the draft of a double from a capture. The capture is read as the format
  HTTP Archive says — version 1, the byte-order mark passed over, an entry that got no answer
  left out — and one host of it is doubled: the one named with `--host`, else the one the
  capture asks the most. A route is a method and a path; a path whose segment carries a digit
  is taken for the value of a parameter and becomes a regular expression; the values of a
  query and of a form are reset to the names of their parameters. The status of a route is the
  one that came the most often, and the answer of the first entry that carries it is the
  sample of the body: of JSON the structure and the layout stay and a string and a number go;
  of a document of a markup the tags stay, the comments go, and the text and the values of the
  attributes go; of a plain text the lines stay. An answer of any other type — an image, a
  script, a style sheet — has no shape to keep and answers with an empty body. Every place a
  value stood is a slot, named by the keys above it and beginning with a letter, as the format
  reads a slot. The draft carries `tripwire: true`, and beside it the command writes the
  instruction `double` — the description of the surface, the paths and the types among them —
  for a network of the user to fill the slots and add the weakness the double advertises. The
  host is printed to the operator alone: neither file carries it, and neither is written when
  one of them stands.
- **`chain`** closes a ring over scenarios. The bait of the deepest document of each scenario
  — and of equal depth, the one that stands last in the file; for a stream, its first message
  with a document — receives the line `; next: ` and the entrance of the next scenario, the
  first route of it that names a path or a prefix, and the last names the first. A scenario
  with no bait to lead on from, or with no route that names a path, is left out of the ring
  and is named. The copies are checked as one set before anything is written: a bait that grew
  past the limit of the format refuses the ring.

The load of a scenario refuses a slot left in it (`E16`): a labyrinth that came from a
skeleton, or from a network, with a slot unfilled never reaches a run — nor a draft of a
double.

## Determinism

Everything a response is made of comes from one number, derived in a chain: the seed of the
run (drawn at the start and printed to the log when the configuration gives none), then the
seed of a session from it and the key of the session, then the seed of a track from it and
the identifier of the scenario, then the seed of a response from it, the identifier of the
state and the number of the visit. The seed of a message of a stream comes from the seed of
the track, the identifier of the state, the name `ws` and the number of the message since the
connection began. Each is a hash of the seed before it with the names that tell things apart,
so that no two chains of names read the same.

The generator of random numbers of a response is made for that response alone, keyed by its
seed, and shares nothing with another goroutine. The pauses of an answer come from a stream
of their own, derived from the same seed.

So the same request, on the same seed and with the track in the same state, gets the same
answer in the same bytes — and the next visit of the same state gets another document,
because its number is part of the seed.

## The limits

| Limit | Bounds |
|---|---|
| `limits.max_concurrent_streams` | The answers served at once — a connection over WebSocket for its whole length; over it, a request is answered at once |
| `limits.bloat_budget_mb` | The memory under the generated bodies being served — a document of a message of a stream for the time of that message; a body waits for it |
| `limits.budget_wait` | How long a body waits for the memory, then is refused |
| `limits.max_hold` | One answer: its pause, the pauses of its stream and its whole length; a connection over WebSocket for its whole length, and the pause before each of its messages |
| `limits.max_bloat_kb` | The `size_kb` a scenario may ask for |
| `limits.max_body_read_kb` | How much of a body of a request is read — for a `body_regex`, and for the journal of the requests |
| The headers of a request | Sixteen kilobytes |
| The headers of a request in time | Ten seconds to arrive; an idle connection is closed after two minutes |
| A stop of the run | Thirty seconds for the answers in flight; a connection over WebSocket ends with the run |

There is no limit on the time a write takes beyond the one of the answer: a slow client is
held, not cut off before its time.

## The listener of the management

A second listener serves three paths and nothing else — `/healthz`, `/metrics` and
`/stats.json` — on `management.listen`, the loopback by default. It holds the addresses of
the clients; it is not opened to the world. The journal takes none of its requests. `/metrics`
counts the answers of the doubles in `succubus_tripwire_requests_total`, by scenario.

## The journal of the requests

The journal is the one honest source of who asked what and when: a field trial counts from
it, and an attack on a double of a real service is read in it. It is written only when the
operator names a file in `log.requests_file`; without one nothing is written and no line is
built.

One line of JSON stands for every request the catch-all answers — an answer of a scenario,
the fallback, a request the allowlist left alone and a request a limit turned away — and for
a request the handler panicked on. A connection over WebSocket is one line of it too. The
line keeps all the client sent, in the clear:

| Key | What it holds |
|---|---|
| `at` | When the request arrived, in UTC |
| `method`, `path`, `query`, `http_version`, `host` | The request as it came |
| `ip`, `remote_addr`, `client_port` | The address of the client as the pipeline sees it; the address of the connection as the listener gives it, and the port of the client |
| `headers` | Every header of the request as a pair of a name and a value, `Cookie` and `Authorization` among them; the names in alphabetical order, the values of one name in the order they came |
| `body`, `body_read`, `body_length` | The body as it was read, up to `limits.max_body_read_kb`; how many bytes were read; how many the client said it sends, below zero when it did not say |
| `payload` | The payload of the request as the templates take it: extracted, cut and without control characters |
| `session`, `scenario`, `state`, `depth` | The key of the session; the scenario and the state that answered, and the depth of the state |
| `outcome`, `reason` | `answer` — with `budget` or `build` when a message of a stream over WebSocket could not be made; `fallback` — with `no_upgrade` when the request reached a state that streams and did not switch to WebSocket; `excluded` with `cidr`, `ua` or `path`; `rejected` with `streams`, `budget`, `build` or `panic` |
| `status`, `bytes`, `tokens_estimated`, `hold_ms`, `aborted` | What the client got: the status — 101 for a connection over WebSocket — the bytes of the body or of the messages, the estimate of the tokens, the time held, whether it left before the end |
| `tripwire` | Whether the scenario that answered is a double of a real service |
| `duration_ms` | How long the request took, from its arrival to the moment its line was written |

A path or a query is never cut: the standard library already bounds the request line by the
limit on the headers, and JSON escapes every character, so a line break in a decoded path
ends no line. A byte of a body that is no part of a character is written as the replacement
character. A connection over WebSocket keeps its bytes of messages in `bytes` and the
duration of the connection in `hold_ms`.

The file is created with the rights `0600` and opened for appending: a new run goes on where
the last one ended. It is the only file the run writes, and the listener of the management
writes none of it. A write that fails is said in the log once, and said no more until a
write succeeds; the answer to the client never waits on it.

The file keeps in the clear everything a client sent — the values of `Cookie` and
`Authorization` among them. How long it is kept and who may read it are the operator's
decision; there is no rotation and no compression of the file.

## What the binary never does

- It opens no connection: no request goes out, to a model or anywhere else. The only
  network calls in the code are the two listeners.
- A run writes one file, the journal of the requests, and only when the operator names it;
  it keeps everything else in memory. The commands of an author write the files the operator
  names — what `new` and `chain` make, the copy of `install`, the draft and the instruction of
  `double` — and nothing over what stands.
- It executes nothing of what a client sends. The payload is a string in a template, cut and
  escaped for the type of the content — repeated as it came where a state says
  `reflect: raw`, which the validator warns of; the templates are a search and replace, not
  `text/template`. In the journal it is a value in a line of JSON.
- It fetches no record of the CVE List and no catalog of exploited vulnerabilities: `cve` and
  `prompt cve` read the copy the operator holds, and the binary ships neither.
- A double holds no value of the service it doubles: `double` takes the shape alone from the
  capture — what stays is the surface — and the values stay in the capture.
- It keeps no secret. Everything it shows — keys, tokens, hashes, addresses, names — is
  made from the seed and marks itself as made up.

## What enters the binary

The package `github.com/neurophant/succubus` and, beside the standard library:

| Package | License | For |
|---|---|---|
| `github.com/spf13/cobra` | Apache-2.0 | The commands of the command line |
| `go.yaml.in/yaml/v3` | MIT | The scenarios and the configuration |
| `github.com/prometheus/client_golang` | Apache-2.0 | The registry and the report to Prometheus |
| `golang.org/x/sync` | BSD-3-Clause | The group of the listeners and the weighted semaphore of the budget |
| `github.com/jaswdr/faker/v2` | MIT | Names, words and the rest of the fake values, seeded |
| `github.com/coder/websocket` | ISC | The handshake of WebSocket and the frames of a stream |

The whole list, test-only imports included, stands in
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md), made by `make licenses`.
