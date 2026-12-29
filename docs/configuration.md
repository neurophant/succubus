# Configuration

For the operator who writes `config.yaml`: every key with its meaning, its default, the unit it
is written in, the flag that stands over it, and whether a reload applies it or the run has to
be started again. The meaning of each key lives on this page alone.

## The file

The command line names the file with `--config` — `config.yaml` of the working directory by
default. A file that is not there leaves the defaults: every key has one, and the file may
hold a few keys or none. A key the file states that the configuration does not hold fails the
load, with the line of the file. The whole file with its comments stands in the repository:
[configs/config.example.yaml](../configs/config.example.yaml).

- **Spans of time** are written as the time package of Go reads them: `30m`, `2s`, `1h15m`.
- **Sizes** are in kilobytes and megabytes of 1024 bytes: `8` kilobytes are 8192 bytes.
- **Addresses** are written as `host:port` — `:8080`, `127.0.0.1:9091` — and nothing before
  them: an address with a scheme is refused.
- **Networks** are written in the notation of CIDR — `10.0.0.0/8` — or as a lone address, which
  stands for the network of itself.
- **Patterns of a user agent** are regular expressions in the syntax of Go.
- **The command line stands over the file**: a flag that is set replaces its key, for the one
  run. The flags of `serve` stand in the last section.
- **`succubus validate`** reads the file and the scenarios and names every field a run cannot
  start from; every command that reads the configuration refuses one that does not hold.

## The keys

**Applied by** says when a changed value takes effect: *reload* — by a `SIGHUP`, by `POST
/reload` or by `succubus reload`; *restart* — only by a new run.

### The listeners and the seed

| Key | Default | What it does | Stands over it | Applied by |
|---|---|---|---|---|
| `listen` | `:8080` | Where the [catch-all](glossary.md) takes every request | `--listen` | restart |
| `management.listen` | `127.0.0.1:9091` | The [listener of the management](glossary.md): `/healthz`, `/metrics`, `/stats.json` and `POST /reload` — what `succubus reload` asks. Keep it on the loopback: the line `C11` of the check names an address open from the outside | `--management` | restart |
| `seed` | `0` | The [seed](glossary.md) of the run. `0` draws one at the start and prints it to the log, so the run can be made again from it; a number makes a run that repeats | `--seed` | restart |

### The session

| Key | Default | What it does | Stands over it | Applied by |
|---|---|---|---|---|
| `session.key` | `ip+ua` | What tells [sessions](glossary.md) apart: `ip`, the address of the client, or `ip+ua`, the address with the user agent. The two are the only values | — | reload |
| `session.ttl` | `30m` | A session lives this long after its last request; a span above zero | — | restart |
| `session.max` | `10000` | The sessions kept at once: over it, the session seen longest ago is dropped. `0` is no limit | — | restart |

### The limits

The limits bound what a run spends on its attackers. They belong to the
[standing set](architecture.md#the-standing-set-and-its-changes): a reload makes them anew, and
an answer in flight goes on from the set it started with.

| Key | Default | What it does | Stands over it | Applied by |
|---|---|---|---|---|
| `limits.max_concurrent_streams` | `1000` | The [answers served at once](glossary.md) — a connection over WebSocket for its whole length. A request over it gets the [fast answer](glossary.md) at once, journaled as `rejected` with the reason `streams`. At least one | — | reload |
| `limits.bloat_budget_mb` | `64` | The memory under the [generated bodies](glossary.md) being served. A body takes what it needs from it at once, or waits for it `limits.budget_wait`. At least one, and enough for a body of `limits.max_bloat_kb` | — | reload |
| `limits.budget_wait` | `2s` | How long a body waits for its memory; then the fast answer, journaled as `rejected` with the reason `budget`. `0` waits for nothing | — | reload |
| `limits.max_hold` | `120s` | The ceiling of one answer — its pause, its parts and its whole length — and of a connection over WebSocket. A span above zero. A state whose `delay_ms` or `chunk_delay_ms` is above it does not load (`E10`), nor a stream whose `message_delay_ms` is (`E19`) | — | reload |
| `limits.max_body_read_kb` | `8` | The most of a request body that is read: a route by `body_regex` and the journal see no more; the rest is not waited for. At least one kilobyte | — | reload |
| `limits.max_bloat_kb` | `64` | The most a scenario may ask for by `size_kb`. A scenario above it does not load (`E7`). At least one kilobyte | — | reload |

### The pauses

| Key | Default | What it does | Stands over it | Applied by |
|---|---|---|---|---|
| `delay_scale` | `1.0` | Multiplies every pause of every answer. Zero or more; a hundredth, `0.01`, makes a run for a test | `--delay-scale` | reload |

### What the answers carry

| Key | Default | What it does | Stands over it | Applied by |
|---|---|---|---|---|
| `fallback` | `not_found` | What answers a request no route takes: the page of forty-four. `not_found` is the one value — a scenario as the fallback is not made, and `validate` refuses another | — | — |
| `trusted_proxies` | `["127.0.0.1/32", "::1/128"]` | Whose `X-Real-IP` and `X-Forwarded-For` are believed: the address of a request that comes from one of these networks is the address the proxy reports, and not the address of the proxy | — | reload |
| `domains` | empty | The domains the invented hosts of the answers stand under. Set the domain of the operator's own site; empty keeps `internal` and `corp`, zones that are not delegated in the public root. Names of hosts in lowercase letters, digits, the hyphen and dots | — | reload |
| `raw_reflection` | `false` | Lets a labyrinth with a state that says `reflect: raw` load — such a state repeats the payload as the client sent it. Off, the labyrinth is left out of the set with the warning `W6`. On only for a tarpit on a host of its own; `--demo` turns it on for the one run | — | reload |
| `serve_robots` | `true` | Whether `/robots.txt` is answered at all | — | reload |
| `robots` | empty | The text of `/robots.txt`, byte for byte — set it to the text the site of the operator serves. Empty keeps the factory `User-agent: *` and `Disallow: /` | — | reload |
| `not_found_page` | empty | The page a request no route takes gets, byte for byte — set it to the page of forty-four of the operator's own site. Empty keeps the factory page | — | reload |

### Whom the tarpit leaves alone

A request that matches one of the patterns of the [allowlist](glossary.md) gets the fast
answer and stands in the journal as `excluded`, with the reason that told: `cidr`, `ua` or
`path`.

| Key | Default | What it does | Stands over it | Applied by |
|---|---|---|---|---|
| `exclude.user_agents` | the crawlers of the search engines and the probes of the uptime services | Patterns of the user agents left alone | — | reload |
| `exclude.paths` | `["/favicon.ico", "/robots.txt", "/.well-known/"]` | The paths left alone, as prefixes: a request whose path begins with one of them is not held | — | reload |
| `exclude.cidrs` | `[]` | The networks left alone — the operator's own, for example `10.0.0.0/8` | — | reload |

### The dashboard and the log

| Key | Default | What it does | Stands over it | Applied by |
|---|---|---|---|---|
| `dashboard.enabled` | `true` | Draws the statistics of the run on the terminal — and only there: without a terminal the log stays a log | `--dashboard` | restart |
| `dashboard.interval` | `2s` | How often the frame is drawn again; a span above zero | — | restart |
| `log.level` | `info` | `debug`, `info`, `warn` or `error` | — | restart |
| `log.format` | `console` | `console`, or `json` for a container | `--log-format` | restart |
| `log.requests_file` | empty | The [journal](glossary.md) of the requests: one line of JSON for every request the catch-all answers. The file is created with the rights `0600` and appended to. Empty keeps no journal | — | restart |

## The flags of `serve`

| Flag | What it does |
|---|---|
| `--config` | The path to the configuration; `config.yaml` by default, and a missing file leaves the defaults |
| `--scenarios` | The directory with the scenario files; `scenarios` by default |
| `--demo` | Answers from the samples embedded in the binary — for a demo and for tests alone, never for the field; refused together with `--scenarios` |
| `--language-dir` | The directory of the lists of words `succubus language install` makes; the directory of the binary by default |
| `--listen` | Stands over `listen` |
| `--management` | Stands over `management.listen` |
| `--seed` | Stands over `seed` |
| `--delay-scale` | Stands over `delay_scale` |
| `--log-format` | Stands over `log.format` |
| `--dashboard` | Draws the statistics on the terminal whatever the configuration says; without it the configuration decides, and only on a terminal |
