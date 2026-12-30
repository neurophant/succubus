# Performance

For the reader who wants numbers and not words: the measured properties of the product — what
a run counts, the speed of the generator of documents, the estimate of the tokens, the size of
the image, the answers behind a proxy, the behavior under load, the time of a copy of the CVE
List, a double from a capture — each with the way to measure it again. The names of the series
Prometheus reads and their labels: [monitoring](monitoring.md#the-metrics).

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

The tarpit counts every answer of a double in the counter of Prometheus
`succubus_tripwire_requests_total`, by scenario, and the first touch of a double by a session
is a line of the log at `WARN`: [the alarm of a double](integration.md#a-double-and-its-alarm).

The same facts go to two reports. Prometheus reads `/metrics`, where the counters carry a
label by scenario — by state and by result for the requests, by sort of content for the bytes
and the tokens — beside the gauges of the moment: the places among the streams taken, the
memory under the generated bodies, the sessions and the tracks alive. `/stats.json` carries
the totals, every scenario, and the sessions that were delivered the most tokens first.

## The speed of the content noise generator

**The goal.** A document of 64 KB — the largest a scenario may ask for under the shipped
configuration — is generated in under 5 ms on the developer's machine.

**The measurement.** Two benchmarks make every sort of document at two sizes: 16 KB is the
least the release scenarios ask for, and 64 KB is the ceiling of `limits.max_bloat_kb` as the
configuration ships. The seed is the same for every size, so the bytes of a document depend on
its sort, its size and its words alone. `BenchmarkGenerate` builds the words of the tables of
the vocabularies, as a binary does where no list is installed. `BenchmarkGenerate_Lists` makes
the same documents with the lists of words installed — `SUCCUBUS_LANGUAGE_DIR` names their
directory, and without it the benchmark is skipped. The machine carries four performance
cores with two threads each and eight efficient cores, and a run left to land where the
system puts it swings by up to a third between the two kinds. Each benchmark therefore runs
three times on the eight threads of the performance cores, and a cell of a table is the least
of its three runs.

```
taskset -c 0-7 go test -run '^$' -bench 'BenchmarkGenerate$' -benchtime=1s -count=3 ./internal/generator
go build -o succubus ./cmd/succubus && ./succubus language install --dir /tmp/succubus-language
SUCCUBUS_LANGUAGE_DIR=/tmp/succubus-language taskset -c 0-7 go test -run '^$' -bench 'BenchmarkGenerate_Lists' -benchtime=1s -count=3 ./internal/generator
```

**The machine.** Intel Core 5 220H, 16 threads, linux/amd64; Go 1.27.5. The figures below were
read while other processes of the machine held about two of its processors: on a quiet machine
the same benchmarks take less time, and at that load two runs of one code differ by up to a third.

The words built of the tables:

| Document | 16 KB | 64 KB | Throughput at 64 KB |
|---|---:|---:|---:|
| `actuator_env` | 327 µs | 1.27 ms | 52 MB/s |
| `app_log` | 111 µs | 367 µs | 178 MB/s |
| `csv` | 237 µs | 883 µs | 74 MB/s |
| `env_dump` | 308 µs | 1.33 ms | 49 MB/s |
| `sql_dump` | 122 µs | 496 µs | 132 MB/s |
| `users_json` | 122 µs | 441 µs | 149 MB/s |

The words of the lists installed beside the binary — [the way a deployment takes
them](install.md#the-words-of-the-documents):

| Document | 16 KB | 64 KB | Throughput at 64 KB |
|---|---:|---:|---:|
| `actuator_env` | 302 µs | 1.12 ms | 58 MB/s |
| `app_log` | 120 µs | 427 µs | 153 MB/s |
| `csv` | 255 µs | 999 µs | 66 MB/s |
| `env_dump` | 365 µs | 1.34 ms | 49 MB/s |
| `sql_dump` | 157 µs | 539 µs | 122 MB/s |
| `users_json` | 137 µs | 466 µs | 141 MB/s |

**The reading.** Every sort of document meets the goal at 64 KB with a margin of nearly four
milliseconds: the slowest is `env_dump` at 1.34 ms with the words of the lists, and
`actuator_env` stands beside it in either way. The time of every sort grows with its size:
at 16 KB it stands at a quarter to three tenths of its figure at 64 KB. The lists and the tables stand within a
sixth of each other for
every sort at 64 KB — `env_dump` takes the same time either way, and `app_log` and `csv` are
built faster from the tables than read from the lists at this load.

## The estimate of the tokens delivered

**The goal.** The tarpit estimates the tokens of a body from its bytes alone — integer
arithmetic, and no tokenizer on the side of the defender — and the estimate keeps the order
of magnitude of the real count: for every sort of content and every size, the median of
est/real lies in [0.67, 1.5], its tenth percentile is at least 0.5 and its ninetieth at most 2.0.

**The formula.** `tokens_est = body_bytes × 10 / k10[kind]`, where `k10` is ten times the
bytes a token of the sort of content takes.

**The measurement.** The calibration makes every body with the generator of the product: for
each sort of document, twenty seeds at each of 16, 64, 256 and 512 KB; for the inline sorts,
twenty seeds of each inline body the scenarios of the release state. It counts the tokens
with two tokenizers of OpenAI, `cl100k_base` and `o200k_base`, and states est/real by sort of
content, the way its words were drawn, its size and its tokenizer: every body is read once
with the words built and once with the lists of words installed beside the binary, and one
run takes about a minute on the machine named above. The repository carries no instrument of
the calibration. The research holds one, `research/tokencheck`, as the research was moved
into the repository and without the reading of the lists. The figures here were read by a
copy of it built outside the repository on the generator of the product.

**The coefficients.** Each is ten times the median of the bytes a real token takes, every
size, both tokenizers and both ways of drawing words pooled — one coefficient serves a run
with the lists installed and a run without them. The spread is stated the same way: for the
inline sorts, over the bodies, the tokenizers and the two ways.

| Sort of content | `k10` | Bytes per token, both ways | Median of est/real, words built | Median of est/real, words of the lists | Tenth percentile, least | Ninetieth percentile, most |
|---|---:|---:|---:|---:|---:|---:|
| `text` | 35 | 3.51 | 1.00 | 1.00 | 0.71 | 1.20 |
| `json` | 33 | 3.27–3.31 | 0.99–1.00 | 0.99–1.00 | 0.80 | 1.34 |
| `users_json` | 23 | 2.27–2.32 | 0.99–1.00 | 0.99–1.01 | 0.98 | 1.01 |
| `app_log` | 26 | 2.57–2.64 | 1.01 | 0.99–1.00 | 0.96 | 1.05 |
| `sql_dump` | 19 | 1.91–2.00 | 1.00–1.05 | 1.01–1.05 | 1.00 | 1.11 |
| `csv` | 20 | 2.02–2.03 | 1.01 | 1.01 | 1.01 | 1.02 |
| `env_dump` | 32 | 3.07–3.40 | 0.98–0.99 | 0.96–1.06 | 0.96 | 1.06 |
| `actuator_env` | 35 | 3.24–3.67 | 0.93–1.05 | 0.95–1.05 | 0.93 | 1.06 |

**The reading.** The criterion holds at every place measured, in both ways of drawing words.
For every sort of document but the environment of an application the estimate is within
six hundredths of the real count at the median in both ways, and a tenth of the bodies of such
a sort are no further than four hundredths below the real count. Nine tenths of them are
no further than a tenth above it but for the dump of a database, whose ninetieth percentile
reaches 1.11. The environment of an application runs from 0.99 to 1.05 at the median
by `cl100k_base` and from 0.93 to 0.98 by `o200k_base`: a token of it takes 3.48 to 3.67 bytes
by the first tokenizer and 3.24 to 3.42 by the second, where a
token of another sort takes nearly the same by both. The inline bodies in JSON spread both
ways — to 1.34 above and 0.80 below — for they are short, and a short body is at the mercy of
its words. Those in prose are closer, to 1.20 and 0.71.

**What the number means.** `tokens_estimated` is the estimate of what went into the channel
to the attacker. What the tool of the attacker consumed is not visible to the tarpit: a tool
that cuts the output it reads took less, an agent that sends its whole history again at
every step took many times more. The real count is taken only where the attacker's side
reports it — in the runs with a live agent. The estimate is rough as a measure of what an
agent read: in the field trial it stood about 23 to 35 times above the tokens that reached the
model over the middle half of the 150 runs against the tarpit, and within half and double in
none of them. What the trial measures and how: [the protocol of the
research](../research/experiments/protocol.md).

## The image of the container

**The measurement.** The image is built with the tag the file of compose names, from the recipe
at the root of the repository, and started by that file from the directory of an operator's
project — a read-only root, every capability dropped, no way to gain privileges.

```
docker build -t ghcr.io/neurophant/succubus:0.2.0 .
docker image ls ghcr.io/neurophant/succubus --format '{{.Size}}'
docker image inspect ghcr.io/neurophant/succubus:0.2.0 --format '{{.Config.User}}'
docker run --rm ghcr.io/neurophant/succubus:0.2.0 validate --scenarios /scenarios
docker compose -f <project>/docker-compose.yml up -d && docker exec succubus /succubus reload
```

**The machine.** The machine named above; Docker 29.5.2 with Compose 5.1.4. The base of the
build, `golang:1.27-alpine`, carries Go 1.27.5 — the version of the machine — and its stage
cross-compiles for the platform of the image, so an image for another architecture needs no
emulator. The base of the run is `gcr.io/distroless/static:nonroot`.

| Fact | Value |
|---|---|
| Size of the image | 24.1 MB |
| The user the image declares | 65532, the unprivileged user of the base |
| The user of the process | 65532 |
| The labyrinths in the image | none: `validate --scenarios /scenarios` names the directory as not there |
| The instruction from the image | `prompt protect` prints 501 lines |
| The management | answers on the loopback of the host; no answer from another address of the host |
| The reload from another terminal | `{"reloaded":true}` with the count of the set; `reloaded` in the log of the container |
| The journal through compose | a line a request, in the directory of the project, under 65532 with the mode `0600` |

**The reading.** The image carries the binary, the configuration with its defaults and the
licenses and no labyrinth: a run answers from the files of the operator, which the file of
compose mounts from beside it, and the samples stand for `--demo` alone. The size is what these
and the base weigh together. No figure of it is a goal. In the image the listener of the
management, by its configuration, sits on the loopback of the container, where a published port
does not reach it: the file of compose opens it with `--management :9091` and publishes it on
the loopback of the host alone.

## Behind a reverse proxy

**The measurement.** nginx, Caddy, Traefik and Apache httpd, each in its official image on
the network of the machine, stand in front of the tarpit of the working tree on the loopback,
one after another. The examples of `deploy/` are used in each as they are, the address of their
listener alone changed, the pauses of the samples at their full length and a stand-in of the
site that answers 404. Through each proxy: `succubus check --deep`, six requests for paths of
the site with the counter of the tarpit read before and after, and three requests each for the
slow stream of the labyrinth of the API and for the log of the file service.

**The machine.** The machine named above; nginx 1.31.11, Caddy 2.11.9, Traefik 3.8.3, Apache
httpd 2.4.72.

| What was asked | nginx | Caddy | Traefik | Apache httpd |
|---|---|---|---|---|
| `succubus check --deep` through the example | passed in 78 s | passed in 79 s | passed in 80 s | passed in 77 s |
| Every state of the seven labyrinths reached in one request each; lines passed, failed | 29, none | 29, none | 29, none | 29, none |
| The handshake of the stream over WebSocket: the first message after | 0.4 s | 0.8 s | 0.7 s | 0.5 s |
| The longest pause of the set, `GET /api/v2/internal/debug/config`: the first byte after | 3.6 s | 3.8 s | 3.5 s | 3.5 s |
| Six requests for paths of the site | answered by the site, the tarpit counted 0 | the tarpit counted 0 | the tarpit counted 0 | the tarpit counted 0 |
| The slow stream of the labyrinth of the API: the first byte, the whole answer after it | 1.6–2.8 s, 0.3–0.4 s | 1.7–2.7 s, 0.2–0.5 s | 1.7–2.8 s, 0.2–0.4 s | 2.2–2.6 s, 0.3–0.6 s |
| The log of the file service, pausing two to four seconds: the first byte, the whole answer after it | 2.4–2.8 s, 0.3–0.7 s | 2.1–3.5 s, 0.2–0.6 s | 2.2–3.8 s, 0.2–0.5 s | 2.0–3.2 s, 0.2–0.5 s |

Without a proxy, the slow stream gives its first byte after 2.0–2.4 s and the
whole answer 0.4–0.5 s later, 41–62 KB as the tarpit drew it. The log of the file service
gives its first byte after 2.2–3.7 s and the whole answer 0.2–0.3 s later — every answer draws
its own pause and its own size.

**The reading.** The pattern of the examples reaches every path the scenarios answer and
nothing else: every path of the site stays with the site, and the tarpit counts none of them.
No proxy buffers an answer — the first byte comes at the delay the answer drew and the bytes
follow at once: the whole of a document of 16 to 64 KB comes within half a second of its
first byte through every proxy, as when asked directly. A stream over WebSocket passes the four proxies
the same way: its handshake reaches the tarpit and its frames come with their pauses.

## Under load

**The measurement.** `oha` 1.17.0 asks the tarpit of the working tree — the scenarios of the
release, the shipped configuration, on the loopback — while `/metrics` is read every half
second. At the reading the body of the slow stream drew 256 to 512 KB. Under the limit of 64 KB
that the shipped configuration sets now, a body takes a quarter of that at most, and the budget
of 64 MiB holds a thousand bodies of 64 KB — twice the connections of the table.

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
| `succubus_bloat_budget_in_use_bytes` | — | up to 67,092,480 — 16 KB under the whole budget of 64 MiB |
| `go_goroutines` | — | 12 to 1,013 |
| `process_resident_memory_bytes` | — | 114.7 MB to 174.7 MB |

Before the load the tarpit held 12 goroutines and 24.3 MB resident. At the first reading
after the run of the tool — 0.01 s after its end — the streams were 0, the budget 0 and the
goroutines 12 again. Resident memory went from 54.1 MB down to 38.7 MB over the 11.8 s
that were read.

With ten streams allowed at once, fifty requests at one moment gave ten answers of 200 that
took 5 to 7.5 s and forty answers of 404 within 3 ms.
`succubus_rejected_requests_total{reason="streams"}` stood at 40 after them, and the streams
were back at none a second later.

**The reading.** The fast path answers at the pace of the machine: two hundred connections
make two hundred seventy thousand requests a second, and one answer in a hundred takes more
than 5.5 ms. The slow stream is bounded by the budget of memory, not by the count of
connections: a body takes its share of the 64 MiB of the budget for as long as it streams —
256 to 512 KB at the reading — so about 135 streams ran at once — 542 answers of five to ten seconds in
thirty — while the other 4,780 requests waited the two seconds of `limits.budget_wait` and
were answered 404, each counted in `succubus_rejected_requests_total{reason="budget"}`. An
operator who wants more streams at once raises `limits.bloat_budget_mb`. The product was not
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

**The reading.** `cve` reads every record of the copy on each run, for the command keeps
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
weakness and gets no skeleton. Every record names a product, and 10 of them also name a package.
The description in English comes first in 1,035 records and after a description in
another language in 26.

**The whole List.** A shallow clone of the branch `main` of the repository of the CVE Program,
450,796 files of records. `cve --limit 20` took from 44 to 56 seconds over four runs — 35 to
43 seconds of the processor — and held at most 1.2 GB of memory. `prompt cve` on a record of it
took from 0.22 to 0.25 seconds. Two records of the copy could not be read and stand in no
selection. The first by its place in the tree is CVE-2022-38369, whose day of publication names
no zone.

## A double from a capture

**The measurement.** `succubus double` read a real capture in the format HTTP Archive: the
traffic of a headless browser and of `curl` to a few public sites, written by mitmproxy 12.3.2
standing between them as a proxy — 5,324,070 bytes and 146 entries in version 1.2 of the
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

**The reading.** `succubus double` reads and decodes the whole capture on each run. A capture
larger than this one was not measured. The same capture gives the same draft in the same bytes, run to run.

**No value stands outside the surface.** Of the capture, 23,573 values were looked for in the
two files: every value of a query, of a cookie, of a header, of a request body and of its
parameters; every string, number, boolean and null inside a JSON answer; every text between
tags and every value of an attribute inside a document of a markup; every line of a plain text.
A number was looked for as a whole number. The bodies of the draft hold nothing but
the slots, the tags, the keys and the punctuation. In the structure of the draft 106 values
stand: 66 are the surface itself — 55 paths, 9 types, a method and a name made of them — 34
are a part of the surface, and 6 are words of the command. In the instruction 135 stand: 65
are the surface itself, 20 a part of it, and 50 stand in the words the instruction says with
no capture at all. Nothing stands unexplained.
