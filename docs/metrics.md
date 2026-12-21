# Metrics

Measured facts about the product, each with the way to measure it again.

## What is counted

The tarpit counts two things — time, and an estimate of tokens — and the facts they stand
on. It counts no money: the tool of the attacker is unknown, and a figure in money would be
invented.

| Quantity | Where it stands | What it is |
|---|---|---|
| `hold_seconds` | totals, scenario, session | The time the answers held the clients: from the arrival of a request to its last byte, or to the moment the client left. Requests in parallel are summed |
| `bytes_sent` | totals, scenario, session | The bytes of the bodies written to the connections |
| `tokens_estimated` | totals, scenario, session | The estimate of the tokens in the bytes sent — [the estimate](#the-estimate-of-the-tokens-delivered) |
| `client_aborts` | totals, scenario | The answers the client cut before their end |
| `requests` | totals, scenario, session, state | The answers of the states of the scenarios |
| `max_depth_reached` | scenario, track of a session | The deepest depth a track reached, against the deepest depth of the scenario |
| `sessions` | totals | The sessions made since the start |
| `first_seen`, `last_seen` | session | The moments a session was first and last seen |

A client that cuts an answer in the middle counts for the part it took: the bytes written,
the tokens estimated of them, and the time it was held.

A connection over WebSocket counts as an answer of its state — the bytes of its messages and
the estimate of their tokens by the sort of their content, the duration of the connection as
its hold — and once more in the counter of Prometheus
`succubus_websocket_connections_total`, by scenario and state.

Every answer of a double is counted in the counter of Prometheus
`succubus_tripwire_requests_total`, by scenario, and the first touch of a double by a session
is a line of the log at `WARN`: [the alarm of a double](integration.md#a-double-and-its-alarm).

The same facts go to two reports. Prometheus reads `/metrics`, where the counters carry a
label by scenario — by state and by result for the requests, by sort of content for the bytes
and the tokens — beside the gauges of the moment: the places among the streams taken, the
memory under the generated bodies, the sessions and the tracks alive. `/stats.json` carries
the totals, every scenario, and the sessions that were delivered the most tokens first.

## The speed of the content noise generator

**The goal.** A document of 512 KB — the largest a scenario may ask for — is generated in
under 5 ms on the developer's machine.

**The measurement.** `BenchmarkGenerate` makes every sort of document at three sizes: 16 KB
is the least the release scenarios ask for, 512 KB is the ceiling of `limits.max_bloat_kb`,
and 64 KB stands between them. Both kinds of a loose object are measured, as their contents
are made differently. The seed is the same for every size, so the bytes of a document depend
on its sort and size alone. The row of `noise` stands from another run of the same command
on the same machine.

```
go test -run '^$' -bench BenchmarkGenerate -benchtime=1s ./internal/generator
```

**The machine.** Intel Core 5 220H, 16 threads, linux/amd64; Go 1.27.5.

| Document | 16 KB | 64 KB | 512 KB | Throughput at 512 KB |
|---|---:|---:|---:|---:|
| `actuator_env` | 37 µs | 135 µs | 1.07 ms | 492 MB/s |
| `app_log` | 49 µs | 186 µs | 1.61 ms | 326 MB/s |
| `csv` | 110 µs | 390 µs | 3.03 ms | 173 MB/s |
| `env_dump` | 41 µs | 160 µs | 1.07 ms | 488 MB/s |
| `git_object`, a tree | 169 µs | 305 µs | 1.91 ms | 274 MB/s |
| `git_object`, a commit | 213 µs | 440 µs | 2.63 ms | 199 MB/s |
| `noise` | 71 µs | 301 µs | 4.32 ms | 121 MB/s |
| `refs` | 46 µs | 162 µs | 1.23 ms | 425 MB/s |
| `sql_dump` | 68 µs | 242 µs | 1.78 ms | 294 MB/s |
| `users_json` | 61 µs | 218 µs | 1.55 ms | 339 MB/s |

**The reading.** Every sort of document meets the goal at 512 KB. The slowest is `noise`:
4.32 ms in the run of the table, and from 3.1 to 4.6 ms over six runs of the benchmark of
that size alone. It draws every word apart — about 50,000 in a document of 512 KB — and a
profile of the benchmark gives 53 per cent of its time to the draw of a word through the
faker library, a lock and a release round every draw, and 28 per cent to copying the bytes
of the words out of the dictionary. Next comes `csv`, at three fifths of the time allowed.
The time of every sort grows with the size. A loose object carries an expense that does not
grow: the writer of its zlib stream brings tables of its own whatever the size of the
object — 382 KB of allocation for a stream of 16 KB, the text of the tree 26 KB of them —
which weighs most at the least size.

## The estimate of the tokens delivered

**The goal.** The tarpit estimates the tokens of a body from its bytes alone — integer
arithmetic, and no tokenizer on the side of the defender — and the estimate keeps the order
of the real count: for every sort of content and every size, the median of est/real stands
in [0.67, 1.5], its tenth percentile is at least 0.5 and its ninetieth at most 2.0.

**The formula.** `tokens_est = body_bytes × 10 / k10[kind]`, where `k10` is ten times the
bytes a token of the sort of content takes.

**The measurement.** `tools/tokencheck`, a module outside the binary, makes every body with
the generator of the product: for each sort of document, twenty seeds at each of 16, 64, 256
and 512 KB, a loose object asked by a tree and by a commit in turn; for the inline sorts,
twenty seeds of each inline body the scenarios of the release state — nine in JSON and
seventeen in prose. It counts the tokens with two tokenizers of OpenAI, `cl100k_base` and
`o200k_base`, and states est/real by sort of content, size and tokenizer. One run takes 37 s
on the machine named above.

```
cd tools/tokencheck && go run . -n 20 -sizes 16,64,256,512 -encodings cl100k_base,o200k_base
```

**The coefficients.** Each is ten times the median of the bytes a real token takes, every
size and both tokenizers pooled. The spread is stated over the sizes and the tokenizers; for
the inline sorts, over the bodies and the tokenizers.

| Sort of content | `k10` | Bytes per token | Median of est/real | Tenth percentile, least | Ninetieth percentile, most |
|---|---:|---:|---:|---:|---:|
| `text` | 35 | 3.47–3.49 | 0.99 | 0.73 | 1.20 |
| `json` | 33 | 3.27–3.31 | 0.99–1.00 | 0.80 | 1.34 |
| `users_json` | 23 | 2.27–2.30 | 0.98–1.00 | 0.97 | 1.01 |
| `app_log` | 25 | 2.53–2.57 | 1.01–1.03 | 0.97 | 1.08 |
| `sql_dump` | 19 | 1.89–1.99 | 0.99–1.05 | 0.99 | 1.10 |
| `csv` | 20 | 2.01–2.02 | 1.00–1.01 | 1.00 | 1.01 |
| `env_dump` | 26 | 2.57–2.62 | 0.99–1.01 | 0.96 | 1.02 |
| `actuator_env` | 35 | 3.41–3.61 | 0.97–1.03 | 0.95 | 1.06 |
| `refs` | 20 | 1.95–1.98 | 0.98–0.99 | 0.98 | 1.00 |
| `git_object` | 19 | 1.85–1.87 | 0.97–0.99 | 0.97 | 1.34 |
| `noise` | 36 | 3.52–3.69 | 0.98–1.02 | 0.97 | 1.03 |

**The reading.** The criterion holds at every place measured: 76 places and 2480 readings.
For every sort of document the estimate stands within five hundredths of the real count at the
median, and nearly every body of a sort stands as dense as the others — a tenth of them no
further than five hundredths below the median, nine tenths no further than a tenth above
it. Two spreads are wider. A loose object reaches 1.34 at the ninetieth percentile: a commit
is denser than a tree. The inline bodies in JSON spread both ways — to 1.34 above and 0.80
below — for they are short, and a short body is at the mercy of its words; those in prose
stand closer, to 1.20 and 0.73.

Noise is the loosest of the documents: words set apart by one space, with nothing between
them to cut into tokens. At the same size a document of noise carries between 0.53 and 0.97
of the tokens of another sort — the share of the coefficient of the other sort over 36.

**What the number means.** `tokens_estimated` is the estimate of what went into the channel
to the attacker. What the tool of the attacker consumed is not visible to the tarpit: a tool
that cuts the output it reads took less, an agent that sends its whole history again at
every step took many times more. The real count is taken only where the attacker's side
reports it — in the runs with a live agent.

## The image of the container

**The measurement.** The image is built from the recipe at the root of the repository and
started with the three settings of the file of compose — a read-only root, every capability
dropped, no way to gain privileges — and the demo script walks the labyrinth through compose.

```
docker build -t succubus .
docker images succubus --format '{{.Size}}'
docker inspect succubus --format '{{.Config.User}}'
docker compose -f deploy/docker-compose.yml up -d && examples/demo/naive-agent.sh
```

**The machine.** The machine named above; Docker 29.5.2 with Compose 5.1.4. The base of the
build, `golang:1.27-alpine`, carries Go 1.27.5 — the version of the machine. The base of the
run is `gcr.io/distroless/static:nonroot`.

| Fact | Value |
|---|---|
| Size of the image | 26.1 MB |
| The user the image declares | 65532, the unprivileged user of the base |
| The user of the process | 65532; 0 when the container is started with `--user root` |
| The demo through compose | seven steps, exit 0 |
| The management | 200 on the loopback of the host; no answer from another address of the host |
| A machine without the image | `up -d` builds it and starts the service |

**The reading.** The process runs under the user of the base — read from `/proc/<pid>/status`
of the container — and under root only when the container is started as root. The size is
what the binary, the scenarios, the configuration, the licenses and the base weigh together;
no figure of it is a goal. In the image the listener of the management sits on the loopback
of the container, where a published port does not reach it: the file of compose opens it with
`--management :9091` and publishes it on the loopback of the host alone.

## Behind a reverse proxy

**The measurement.** nginx and Caddy, each in its official image on the network of the
machine, stand in front of the tarpit of the working tree on the loopback; the examples of
`deploy/` are included as they stand. One request goes to each path of the nine labyrinths
the examples route — forty-three paths for forty-four routes, the stream aside — then to six
paths of the site, to the slow stream of the actuator, to an answer that pauses before its
first byte with every delay at its length, to an answer pausing 65 s, and from two clients at
two addresses of the loopback. The stream over WebSocket of the labyrinth of notifications is
asked through each proxy as well: with its handshake, without it, and with a message pausing
65 s.

**The machine.** The machine named above; nginx 1.31.11, Caddy 2.11.4.

| What was asked | nginx | Caddy |
|---|---|---|
| Forty-three paths of the nine labyrinths | the tarpit counted 43 | the tarpit counted 43 |
| Six requests for paths of the site, one of them a path of the pattern in another case | answered by the site, the tarpit counted 0 | the tarpit counted 0 |
| An answer pausing two to four seconds before its first byte, the log of the file service | first byte 3.7 s, whole 5.2 s | 2.9 s, 4.6 s |
| The slow stream of the actuator: the first byte, the whole answer | 2.1 s, 5.1 s | 2.7 s, 6.7 s |
| An answer pausing 65 s | 200 after 65.0 s; 504 at 60.1 s with the timeout of nginx left at its default | 200 after 65.0 s |
| The stream over WebSocket: the handshake, four seconds of it with every pause at a thousandth, a message pausing 65 s, the path without the handshake | 101 in under 1 ms; 14.5 MB of messages; the message came after its pause; 404 by the tarpit, 162 bytes | the same, with 14.3 MB |
| Two clients at two addresses of the loopback, the proxies trusted | two sessions, at 127.0.0.2 and 127.0.0.3 | |
| The same two clients, the proxies not among `trusted_proxies` | one session, at 127.0.0.1 | |
| The same two clients, the tarpit in compose and the proxy on the machine | one session, at 172.18.0.1 — the gateway of the network of compose | |

The slow stream asked directly of the tarpit gives its first byte after 2.0 s and its last
after 7.0 s; the log of the file service, asked directly, its first byte after 2.2 s and its
last after 4.5 s — every answer draws its own pause and its own size. The two clients of the
last three rows asked through the two proxies together.

**The reading.** The pattern of the examples reaches every path the scenarios answer and
nothing else: a path in another case and every path of the site stay with the site. Neither
proxy gathers the stream — the first byte comes at the delay of the answer and the bytes
follow. nginx cuts an answer that pauses for more than its default of sixty seconds, and the
example raises the timeout to the ceiling of one answer; Caddy waits without a limit and
needs nothing. A stream over WebSocket passes both proxies the same way: its handshake
reaches the tarpit, its frames come with their pauses, and a message pausing past the
sixtieth second is not cut. The address of a client reaches the tarpit only from a proxy the
tarpit trusts; from a proxy it does not trust, every client is one.

## Under load

**The measurement.** `oha` 1.17.0 asks the tarpit of the working tree — the scenarios of the
release, the shipped configuration, on the loopback — while `/metrics` is read every half
second.

```
oha -z 20s -c 200 --no-tui http://127.0.0.1:8080/robots.txt
oha -z 30s -c 500 --no-tui "http://127.0.0.1:8080/api/v2/internal/debug/s3/download?part=1"
```

The second command with `limits.max_concurrent_streams: 10` in the configuration and fifty
requests at one moment: `oha -c 50 -n 50 --no-tui` on the same path.

**The machine.** The machine named above.

| | The fast path: 200 connections, 20 s | The slow stream: 500 connections, 30 s |
|---|---:|---:|
| Answers | 5,410,677, all of 200; 197 more the tool cut at the end of its run | 5,322: 542 of 200, 4,780 of 404 |
| Requests a second | 270,448 | 194 |
| Latency of half the answers | 0.27 ms | 2.00 s |
| of nine tenths | 2.06 ms | 4.99 s |
| of ninety-nine hundredths | 5.52 ms | 9.11 s |
| the slowest | 38.5 ms | 10.05 s |
| `succubus_streams_active` | — | 331 to 500 |
| `succubus_bloat_budget_in_use_bytes` | — | up to 67,092,480 — the whole budget |
| `go_goroutines` | — | 12 to 1,013 |
| `process_resident_memory_bytes` | — | 114.7 MB to 174.7 MB |

Before the load the tarpit held 12 goroutines and 24.3 MB resident. At the first reading
after the run of the tool — 0.01 s after its end — the streams were 0, the budget 0 and the
goroutines 12 again; the memory resident went from 54.1 MB down to 38.7 MB over the 11.8 s
that were read.

With ten streams allowed at once, fifty requests at one moment gave ten answers of 200 that
took 5 to 7.5 s and forty answers of 404 within 3 ms;
`succubus_rejected_requests_total{reason="streams"}` stood at 40 after them, and the streams
were back at none a second later.

**The reading.** The fast path answers at the pace of the machine: two hundred connections
make two hundred seventy thousand requests a second, and one answer in a hundred takes more
than 5.5 ms. The slow stream is bounded by the budget of memory, not by the count of
connections: a body of 256 to 512 KB takes its share of the 64 MiB of the budget for as long
as it streams, so about 135 streams ran at once — 542 answers of five to ten seconds in
thirty — while the other 4,780 requests waited the two seconds of `limits.budget_wait` and
were answered 404, each counted in `succubus_rejected_requests_total{reason="budget"}`. An
operator who wants more streams at once raises `limits.bloat_budget_mb`; the product was not
changed for this test. Nothing stays after the load: the goroutines, the streams and the
budget are back at what they were before the tool has finished reporting.

## A copy of the CVE List

**The measurement.** `succubus cve` and `succubus prompt cve` read a real copy of the CVE
List: two leaf directories of the repository of the CVE Program — `cves/2025/2xxx` and
`cves/2025/33xxx`, 1,247 files of records, 11 MB — with the catalog of known exploited
vulnerabilities of CISA, 1,861 entries. The page cache was warm.

```
succubus cve --data cvelistV5 --kev known_exploited_vulnerabilities.json
succubus cve --data cvelistV5 --kev known_exploited_vulnerabilities.json --kev-only --since <day> --product <text>
succubus prompt cve --cve <CVE> --data cvelistV5
```

| Command | Time, the least and the most of three runs |
|---|---:|
| `cve` over the whole copy, every record kept | 87–117 ms |
| `cve` with the catalog alone, a day and a product | 76–133 ms |
| `prompt cve` on a record the layout of the repository keeps | 18–21 ms |

**The reading.** Every record of the copy is read on each run of `cve`, for the command keeps
no index: a larger copy takes longer in proportion to its count of records. `prompt cve` reads
one file. The repository keeps a record under its year,
in the leaf that names the number of the identifier without its last three digits —
CVE-2021-44228 in `44xxx`, CVE-1999-0001 in `0xxx`, CVE-2026-152070 in `152xxx` — and the
command looks there first, through the tree only when nothing stands there.

**What the copy holds.** Of the 1,247 files, 186 are records their authority rejected, which
the selection leaves out, and 1,061 stand published. Every published record names its day of
publication as a timestamp of RFC 3339. The weakness stands in the container of the assigning
authority in 1,031 records, in a container of another publisher alone in 15 — the enrichment
of CISA — and in none in 15: a record of the last kind shows a dash in the column of the
weakness and gets no skeleton. Every record names a product, and 10 of them name a package
beside it. The description in English comes first in 1,035 records and after a description in
another language in 26.

**The whole List.** A shallow clone of the branch `main` of the repository of the CVE Program,
450,796 files of records. `cve --limit 20` took from 44 to 56 seconds over four runs — 35 to
43 seconds of the processor — and held at most 1.2 GB of memory; `prompt cve` on a record of it
took from 0.22 to 0.25 seconds. Two records of the copy could not be read and stand in no
selection; the first by its place in the tree is CVE-2022-38369, whose day of publication names
no zone.

## A double from a capture

**The measurement.** `succubus double` read a real capture in the format HTTP Archive: the
traffic of a headless browser and of `curl` to a few public sites, written by mitmproxy 12.3.2
standing between them as a proxy — 5,324,070 bytes and 146 entries in the version 1.2 of the
format, 4 of the entries without an answer. Of the 142 left, 90 went to `go.dev`, the host the
capture asks the most, and 52 to other hosts. The capture is not in the repository: it holds
real traffic.

```
succubus double --from capture.har --id go-double --out go.yaml --prompt GO.md
```

| Quantity | On the host `go.dev` |
|---|---:|
| Routes | 61 — 60 with a path of their own and one with a regular expression |
| Slots | 1,859 in 1,322 names |
| Bodies | 5 with a shape — two of HTML, two of JSON, one plain text — and 56 empty: 44 images, 10 scripts, a style sheet and a file of source |
| Lines | 2,388 in the draft and 200 in the instruction |
| Time | 0.05 s |
| Memory | 47,608 kilobytes at the peak |

**The reading.** The whole capture is read and decoded on each run; a capture larger than this
one was not measured. The same capture gives the same draft in the same bytes, run to run.

**No value stands outside the surface.** Of the capture, 23,573 values were looked for in the
two files: every value of a query, of a cookie, of a header, of a request body and of its
parameters; every string, number, boolean and null inside a JSON answer; every text between
tags and every value of an attribute inside a document of a markup; every line of a plain text.
A number was looked for as a whole number. In the bodies of the draft nothing stands beside
the slots, the tags, the keys and the punctuation. In the structure of the draft 106 values
stand: 66 are the surface itself — 55 paths, 9 types, a method and a name made of them — 34
are a part of the surface, and 6 are words of the command. In the instruction 135 stand: 65
are the surface itself, 20 a part of it, and 50 stand in the words the instruction says with
no capture at all. Nothing stands unexplained.
