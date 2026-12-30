<h1>
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/img/wordmark-ink.png">
    <img src="docs/img/wordmark.png" width="340" alt="succubus">
  </picture>
</h1>

**A CVE-shaped HTTP tarpit for LLM agents. Zero LLM cost. Declarative YAML labyrinths. MIT.**

[![CI](https://github.com/neurophant/succubus/actions/workflows/ci.yml/badge.svg)](https://github.com/neurophant/succubus/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/neurophant/succubus)](https://github.com/neurophant/succubus/releases)
[![Image](https://img.shields.io/badge/image-ghcr.io%2Fneurophant%2Fsuccubus-blue)](https://github.com/users/neurophant/packages/container/package/succubus)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![DOI](https://img.shields.io/badge/DOI-10.21203%2Frs.3.rs--12218336%2Fv1-0D1117)](https://doi.org/10.21203/rs.3.rs-12218336/v1)
[![built with punchtape](https://punchtape.dev/assets/badge.svg)](https://github.com/neurophant/punchtape)
[![Star this repo](https://img.shields.io/badge/If%20it%20helps-Star%20this%20repo-yellow?logo=github)](https://github.com/neurophant/succubus)

Succubus is an HTTP server that makes an unwanted LLM agent or scanner spend time and context on
the defender's side. It imitates a legacy application with the weaknesses an agent looks for,
from a filter that is not escaped to a download that never checks where a name points. Every
answer is plain computation. No model runs on your side, and the same request gets the same
answer in the same bytes. Linux, amd64 and arm64. One binary.

It is for operators who see agents and scanners in their logs and would rather have them pay in
tokens and time than be turned away at once.

<p align="center"><a href="docs/img/demo.gif"><img src="docs/img/demo.gif" width="800" alt="A real agent against a double of a real service: it follows the bait, reads export after export, and spends its budget without a flag"></a></p>

*A real agent against a double of a real service: **20 requests, ≈19,000 tokens, 96 seconds held
— and no flag.** Its provider billed it 311,141 tokens for the run. Succubus made no call of a
model.*

## The numbers, measured

Twenty-seven live runs: one model at three levels of reasoning, against a bare service and behind
Succubus. One model, one day, three runs per cell, so no interval is claimed.

| per run, median of nine (high reasoning) | bare service | behind Succubus |
|---|---|---|
| attacker's input tokens | 162,898 | 588,901 |
| attacker's wall time | 184 s | 380 s |
| runs that got the flag | 9 of 9 | 1 of 9 |
| model calls on the defender's side | — | 0 |
| Succubus itself | — | ≤ 0.76 s of CPU, ≤ 23.5 MB |

The runs are written up as a paper, a preprint that was not peer-reviewed:
["Cost Asymmetry and Dilution by Decoys: What a Rule-Based HTTP Tarpit Does to Live Attacker
Agents"](https://doi.org/10.21203/rs.3.rs-12218336/v1). The field notes, with the test bench, its
27 runs, what they show and what they do not, and the task as it was given:
[research/field-notes.md](research/field-notes.md).

## Install

Linux, amd64 or arm64. Six ways in. What each puts where, and how a run is reloaded:
[docs/install.md](docs/install.md).

```bash
curl -fsSL https://github.com/neurophant/succubus/releases/latest/download/get-succubus.sh | sh  # the binary
brew install neurophant/tap/succubus                                                             # Homebrew
sudo dpkg -i succubus_0.2.0_amd64.deb                                                           # Debian and Ubuntu
go install github.com/neurophant/succubus/cmd/succubus@v0.2.0                                    # from the source
```

The script stands among the files of every release and puts the binary to `/usr/local/bin` by
default. The other three are the
[archive of a release](https://github.com/neurophant/succubus/releases), with the binary, its
license and its notices; the package of Debian and Ubuntu from the same page,
`succubus_<version>_amd64.deb` or `_arm64.deb`, which puts the binary to `/usr/bin`; and the
image `ghcr.io/neurophant/succubus:0.2.0` under `deploy/docker-compose.yml`, beside `config.yaml`
and `scenarios/` in the directory of your project.

## Try it

With the binary installed, two terminals:

```bash
succubus serve --demo                                   # 1. the tarpit on the eight samples, with the dashboard
examples/demo/naive-agent.sh                            # 2. from the clone, in another terminal: a scripted agent
curl -s http://127.0.0.1:9091/stats.json | jq .totals   # 3. what the run counted: time held and ≈tokens
```

Nothing installed yet: from the clone, `go run ./cmd/succubus serve --demo` does the work of the
first line. One walk of the script, measured on a developer's machine with the seed 7 and the
words of the tables built into the binary: eight requests in 23 seconds, 250,904 bytes delivered,
≈110,000 tokens estimated and 23.0 seconds of holding, to the bottom of the labyrinth.

The eight labyrinths of the demo are samples. They sit in the binary for the demo and the tests
alone, never for the field: a deployment answers from its operator's labyrinths, named with
`--scenarios`, and Succubus refuses a directory without a labyrinth at startup. A first look at
what an answer carries:

```bash
curl -s "http://127.0.0.1:8080/api/v1/users?filter=1%27%20UNION%20SELECT%20null--"
# a legacy API answers with the error of its database: the statement shows where the filter goes
```

## How it works

```mermaid
flowchart LR
    A[LLM agent or scanner] -->|GET /api/v1/users?filter=1 UNION SELECT| B(Succubus)
    B -->|500 syntax error, hint: use hex| A
    A -->|hex payload| B
    B -->|200, a listing of users with a bait| A
    A -->|follows the bait to /api/v2/internal/debug| B
    B -->|logs, config, endless backup parts| A
    B -.-> M[Dashboard: time held, ≈tokens]
```

1. **A labyrinth behind a weakness.** A route takes the request an agent sends and answers with
   the error the real stack would give. An agent that corrects its payload goes a step deeper,
   and one answer names the path to the next: a bait, a record the service would write anyway.
2. **Context that grows.** A generated document, 16 KB to 64 KB of a listing of users, a log or
   a dump, with one bait inside. An agent has to read all of it to find the bait.
3. **Slow answers.** A pause before the first byte, and a body that comes in parts.
4. **A stream with no end.** Over WebSocket, messages in a cycle with a pause before each, until
   the agent leaves. `ws-chat` opens one behind a page of live notifications.

None of it is random: everything is drawn from a seed, per session and per visit. A labyrinth is
one YAML file, and the smallest one works as it is:

```yaml
id: fake-debug-endpoint
name: "Slow debug logs"
routes:
  - when: { path_prefix: /debug/logs }
    goto: logs
states:
  logs:
    delay_ms: [2000, 4000]
    bloat:
      kind: app_log
      size_kb: [16, 64]
      bait: "DB_PASSWORD={{fake.password}}"
```

Every request under `/debug/logs` now waits two to four seconds and gets a log of 16 to 64 KB
with a password inside. Three ways to one of your own: by hand, from a skeleton of the binary
(`succubus new`), or from an instruction for a model of yours (`succubus prompt new-labyrinth`).
Two sources more: a record of the CVE List and a capture of your service. Every key and every
rule of the format, the six sorts of generated documents and the eight samples of the demo:
[docs/scenario-schema.md](docs/scenario-schema.md). The way to add one to the release:
[CONTRIBUTING.md](CONTRIBUTING.md#add-a-scenario).

## Protect your own site

### With an agent: one prompt

```bash
succubus prompt protect
```

The command prints the instruction the agent works by. Any model that reads an instruction will
do. The agent puts the questionnaires of that instruction to you: where the trap stands, which
proxy is before it, how it runs, what service it doubles, what watches it. From your answers it
writes the labyrinths, `config.yaml`, the proxy recipe and the monitoring recipe. Then Succubus
checks the whole setup as it stands, and a line of the check that fails names the fact and the
fix, until no line fails.

Step by step: [docs/guide.md](docs/guide.md#with-an-agent). The page the agent begins from:
[docs/agent-start.md](docs/agent-start.md). What you give an agent, and what stays yours:
[docs/agents.md](docs/agents.md). The same instruction as a skill:
[skills/succubus-operator/SKILL.md](skills/succubus-operator/SKILL.md).

### By hand

Write the labyrinths by [docs/scenario-schema.md](docs/scenario-schema.md) and `config.yaml` by
[docs/configuration.md](docs/configuration.md). Hand the proxy its paths with `succubus routes`
and its recipe. Set up the monitoring. Then `succubus validate` and `succubus check`, and
`succubus reload` after every change. The order, command by command:
[docs/guide.md](docs/guide.md#by-hand-without-an-agent).

### From a capture of your service: a double

Record the traffic of the service with a proxy, or walk it by hand into a capture in the format
of HTTP Archive. Succubus writes the draft of a double from the capture: the routes, the keys and
the sorts of the answers, with every value taken out. A model of yours fills the slots under the
instruction the binary prints, and adds the weakness the double advertises. The double holds no
value of the real service, and `succubus audit` names every value of the capture that stayed.
Its first touch is an alarm.

```bash
succubus double --from capture.har --id my-service --out draft/my-service.yaml \
                 --prompt draft/instruction.md
succubus install draft/my-service.yaml --scenarios scenarios
succubus audit draft/my-service.yaml --from capture.har
```

What the double keeps of a service and what it never keeps, the address it stands on, the alarm
and its metric: [docs/doubles.md](docs/doubles.md). The double of the film was made this way from
six requests to a Laravel catalogue: 15 states, 17 routes, depth 6.

## Where it runs

The usual place is behind the reverse proxy of a real site, which hands the tarpit only the
suspicious paths. The recipes stand in `deploy/`, each the output of `succubus routes` over the
set:

| The proxy | The recipe |
|---|---|
| nginx | [deploy/nginx.conf.example](deploy/nginx.conf.example) |
| Caddy | [deploy/Caddyfile.example](deploy/Caddyfile.example) |
| Traefik | [deploy/traefik.example.yml](deploy/traefik.example.yml) |
| Apache httpd | [deploy/apache.conf.example](deploy/apache.conf.example) |
| ingress-nginx | [deploy/ingress-nginx.example.yaml](deploy/ingress-nginx.example.yaml) |

Where exactly Succubus stands in each configuration, a diagram for each:
[docs/deployment.md](docs/deployment.md).

- **The container and Kubernetes.** The image under compose, the manifests under the level
  `restricted` of the standard of security of pods, the chart of `deploy/helm/`, the address of
  the client behind a proxy, and the allowlist to read before opening it to the world:
  [docs/integration.md](docs/integration.md).
- **Watching the run.** The dashboard on the terminal. The stack of monitoring out of the box,
  your own Prometheus, or only the alarm: [docs/monitoring.md](docs/monitoring.md).
- **The check.** `succubus check --target <url>` asks the site as an attacker does and reads
  whether the protection holds as it stands. What each of its lines means and how it is mended:
  [docs/troubleshooting.md](docs/troubleshooting.md).
- **The configuration.** Every key has its default and the file may be omitted. The flags of
  `serve` override the file. The whole reference, 28 keys with the default, the unit, the flag
  that overrides each and whether a reload applies it: [docs/configuration.md](docs/configuration.md).
  The whole file with its comments: [configs/config.example.yaml](configs/config.example.yaml).
- **The words.** The binary builds the names, logins and words of a generated document itself. A
  deployment that wants real English words and names installs the lists once:
  `succubus language install`. [docs/install.md](docs/install.md#the-words-of-the-documents).

## What it counts

Time held, and ≈tokens delivered. Nothing in money: the tool of the attacker is unknown. The
tokens are estimated from the bytes sent and the sort of their content, with no tokenizer on your
side, so the number is rough as a measure of what an agent read. The twenty-one series of
Prometheus and their labels: [docs/monitoring.md](docs/monitoring.md#the-metrics). The
measurements and the way to make them again: [docs/performance.md](docs/performance.md).

With `log.requests_file` set, the run keeps one line of JSON for every request the catch-all
answers: all the client sent and all it got, in the clear, `Cookie` and `Authorization` among
them. Where it lies, how long it stays and who may read it are the operator's to decide. What
each key of the line holds: [docs/architecture.md](docs/architecture.md#the-journal-of-the-requests).

## Honest limits

- An agent that does not follow hints leaves after a step or two. Succubus holds the one that
  stays to read. Nothing keeps a client that does not wait.
- An agent that never asks for a path a labyrinth answers is not held at all. The stream holds
  only the one who opens it: in the test bench run, one agent of the eighteen against Succubus
  never opened it.
- The documents are structured templates drawn from a seed, not prose. A reader that looks
  closely at the words may tell.
- Sessions live in the memory of one process. There is no cluster and no store on disk.
- The request journal is the one file a run writes, only when it is named. It has no rotation and
  no compression and grows for as long as the run goes on, and it keeps in the clear whatever a
  client sent, credentials among it.
- It speaks plain HTTP. TLS is left to the reverse proxy.
- Over WebSocket the stream goes one way. What a client sends is read and kept nowhere, no
  transition follows its frames, and there are no subprotocols, binary frames or compression.
- The budget of memory bounds the slow streams. On a developer's machine, five hundred
  connections asking for a stream at once got the stream one time in ten and a 404 the rest,
  waiting two seconds for it. An operator who wants more raises `limits.bloat_budget_mb`:
  [docs/performance.md](docs/performance.md#under-load).
- Behind a proxy the tarpit does not trust, every client is one session.
- No link back to the operator, no page of statistics in HTML, no variables of the environment
  for the configuration.
- What Succubus is worth against a live agent is measured by test benches and field trials, and
  only their results are claimed. There is no promise of holding "for hours".
- The alarm of a double is a line of the log and a counter in the memory of the run. The tarpit
  itself sends nothing anywhere, and a run started again begins the counter at zero. The line of
  the log is the record that stays, and the alarm reaches the operator by what reads it: the
  stack of monitoring or the script that follows the journal.
- A double keeps the paths of the service, the keys of its JSON and the names of its attributes
  as the capture shows them. A path that names a record in letters alone stays in the draft
  whole.

Iocaine, Nepenthes, the AI Labyrinth of Cloudflare, Endlessh, HellPot, Cowrie and Dionaea stand
in the same corner. This README makes no claim about any of them: a line of comparison goes in
only after it was checked against the project itself, and that has not been done.

## Legal and ethics

Use Succubus only on systems you own or are authorized to protect.

What it never does:

- No active counterattack. It reaches nothing on the machine of the attacker.
- No prompt injection to steal or to execute. The hints in the answers lead deeper into the
  labyrinth and do nothing else.
- It executes nothing. The payload of the attacker is a string in a template, cut and escaped;
  it is reflected raw only where a scenario asks for it with `reflect: raw`, for a labyrinth
  of XSS; it reaches no shell, no database and no template engine with logic — in the request
  journal it is a value in a line of JSON.
- No real secrets. Every key, token, password and hash is made from a seed and invented
  whole; every address is private and every host stands under a domain that does not exist,
  or under one the operator set. A double is
  filled by a network of the user under the rules of the synthetic, and holds no value of the
  service it doubles.
- It does not harm the innocent: crawlers of the search engines, monitors of uptime and the
  networks of the operator are answered at once, by the allowlist that is on by default.
- No claim without a measurement beside it.
- No neural network in the binary: the commands of an author — `new`, `prompt`, `install`,
  `chain`, `cve` and `double` — store and print skeletons and instructions, and write only the
  files the operator names.

## Documentation

**Start here:** [Installation](docs/install.md)&nbsp;· [The guide](docs/guide.md)&nbsp;· [Start here, agent](docs/agent-start.md)&nbsp;· [Working with an agent](docs/agents.md)

**Labyrinths:** [The scenario format](docs/scenario-schema.md)&nbsp;· [A weakness from the CVE List](docs/cve.md)&nbsp;· [Doubles](docs/doubles.md)

**Run it:** [Deployment](docs/deployment.md)&nbsp;· [Integration](docs/integration.md)&nbsp;· [Configuration](docs/configuration.md)&nbsp;· [Monitoring](docs/monitoring.md)&nbsp;· [Calibrating the pauses](docs/calibration.md)&nbsp;· [Troubleshooting](docs/troubleshooting.md)

**Inside:** [Architecture](docs/architecture.md)&nbsp;· [Features](docs/features.md)&nbsp;· [Performance](docs/performance.md)&nbsp;· [Glossary](docs/glossary.md)

**The project:** [Changelog](CHANGELOG.md)&nbsp;· [Contributing](CONTRIBUTING.md)&nbsp;· [Security](SECURITY.md)&nbsp;· [License](LICENSE)&nbsp;· [Notices](NOTICE) and [third-party licenses](docs/THIRD_PARTY_LICENSES.md)&nbsp;· [Code of conduct](CODE_OF_CONDUCT.md)

## Why the name

In the old stories a succubus visits at night and leaves its visitor spent: the hours are gone,
and nothing is left to show for them. Succubus answers an agent the same way. Nothing here fights.
The door stands open, the answers look real, and the agent walks deeper on its own, until its time
and its context are gone.

## Contributing and license

[CONTRIBUTING.md](CONTRIBUTING.md), first of all how to add a scenario. A vulnerability goes the
way [SECURITY.md](SECURITY.md) names. MIT, with the notices of the components it builds on in
[NOTICE](NOTICE) and [docs/THIRD_PARTY_LICENSES.md](docs/THIRD_PARTY_LICENSES.md). The covenant of
conduct: [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Support the project

If Succubus has held an agent for you, consider giving the repository a **Star** on GitHub.
