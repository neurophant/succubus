# Contributing

Succubus is a deterministic HTTP tarpit for autonomous LLM agents: it answers every request
by plain computation, with no model on the side of the defender. A contribution is a
scenario, a document, a mended defect or a feature the tarpit's definition asks for.

## Before anything else

The rules that touch a contribution most:

- A scenario is data. No endpoint, lure or payload pattern goes into the engine.
- No number without a justification: a measurement of this product, or a source outside it
  named where it is read. A figure nobody justified is not a law, and no work chases it.
- Nothing is built on a guess. Every claim comes as a proven fact or does not come.
- Comments and docstrings state the current intent and contract of the code — no dates, no
  history, no names of plans.
- All content is in English. The license is MIT. A dependency may carry MIT, BSD, ISC or
  Apache-2.0 and nothing else.
- The standard library and the standing dependencies come before anything hand-written.

## The tools

Go from the version `go.mod` names, `golangci-lint` of the second major version, and `make`.
The license tools and the header tool run through `make` at the versions pinned in the
`Makefile`. The project installs nothing on its own.

The research of the field trial stands under `research/`, apart from the product and as it was
made: its programs of Python — the needles and the instruments of the trial, under
`research/experiments/` — run under the environment `uv` makes from `research/pyproject.toml`
and `research/uv.lock`, from `research/`, as modules of the package: `.venv/bin/python -m
experiments.needles shop-idor`. The trial follows its preregistration,
[research/experiments/protocol.md](research/experiments/protocol.md), and its runbook,
[research/experiments/runbook.md](research/experiments/runbook.md).

```bash
make ci        # vet, lint, the tests with the race detector and the coverage table,
               # the scan for vulnerabilities, the check of the licenses, the check of the headers
make lint-py typecheck test-py   # the Python under research/: ruff, mypy and the tests of the instruments
make headers   # write the SPDX header where it is missing
```

A pull request stands on a green `make ci` on the machine that made it, and on the green run of
the workflow of the repository, [`.github/workflows/ci.yml`](.github/workflows/ci.yml): on every
push to a branch and on every pull request it runs `make ci`, cross-builds the binary for the
eight targets — linux on amd64, arm64, arm and 386; windows on amd64 and arm64; freebsd and
openbsd on amd64. The check of the Python under `research/` — `make lint-py typecheck test-py` —
runs by hand alone: its job in the workflow is off since 0.2.0.
The coverage of the statements is the last line of the table it prints — `total:` — a number to
read and not a bound: on the tree of the first release it stands at 91.4 per cent.

## Add a scenario

A scenario is one YAML file in `scenarios/`. The format is described in
[docs/scenario-schema.md](docs/scenario-schema.md). The eight scenarios of the release are
beside it to copy from.

Three ways lead to the file. Write it by hand, as below. Or take it from a skeleton —
`go run ./cmd/succubus new --template <id>`, one labyrinth of the class per seed — and walk
it as below. Or have a model of yours write it from the instruction that
`go run ./cmd/succubus prompt new-labyrinth --template <id>` prints, and read what it wrote
as the work of a stranger: `validate` checks the format, and whether the labyrinth holds an
agent is yours to walk. A weakness attackers look for now can name the subject:
`go run ./cmd/succubus cve --data <dir>` picks the records of a local copy of the CVE List, and
`go run ./cmd/succubus prompt cve --cve <CVE> --data <dir>` prints the instruction with the
record and the skeleton of its class.

**A skeleton of a new class.** A class of what an attacker looks for gets a skeleton before
it gets a scenario of the release: a file of two documents in `templates/`, the block and a
scenario with its slots — [the form of it](docs/scenario-schema.md#skeletons). Every skeleton
is held by `TestSkeletons_Valid` — at its defaults, at every choice of every slot and by what
four seeds draw — so a choice that breaks the scenario fails the build. The scenario of the
release is then made by `new` with every slot at its default, and the patterns of the two
examples of the proxies take its paths. Its weakness goes into the table of the classes,
`templates/cwe.yaml`, which `cve` reads to name the skeleton of a record — a test holds the table
to the skeletons.

**1. Know the walk before the file.** Write down the labyrinth as an agent would meet it:
the first request and what it looks like to a scanner, the answer that keeps it going, the
hint that leads on, and the bottom — the state where the agent stays the longest. Every hint
must be a path the scenario really answers.

**2. Write the file.** Give it an `id` of lowercase letters, digits and dashes, a `name`,
its `routes` and its `states`. A few things to keep to:

- Every secret is invented, and nothing marks it as made up: no prefix says that a value is
  not real. Every address is private, every host a domain that does not exist.
- The answer of a state is plausible for the stack it imitates: the text of the error of
  *that* database, the shape of *that* framework's page.
- A state is reached by being the target of a route, or by one transition from a target of
  a route. A chain is walked by routes. A state two steps from a target of a route needs a
  route of its own.
- A generated document carries its bait in one record, where a reader has to take the whole
  document to find it.

**3. Validate it.**

```bash
go run ./cmd/succubus validate --scenarios scenarios
```

No error, and no warning you have not read. A path another scenario routes as well is a
warning on purpose: decide which scenario takes it, and move the other's route.

**4. Walk it in a test.** A test of a chain stands in `internal/server/chains_test.go`. It
starts the server over the scenarios of the release, walks the labyrinth request by request
the way an agent would, and holds every answer — its status, its type, the hint it carries —
and the counters of the run against what was walked. `TestE2E_EnvLeak` is the shortest one
to start from. The walk must reach the bottom of the labyrinth.

```bash
go test -race ./internal/server/ -run 'TestE2E_'
```

**5. Try it on a real server.**

```bash
go run ./cmd/succubus serve --scenarios scenarios
curl -s "http://localhost:8080/<your first path>"
```

Watch the dashboard: the time held and the ≈tokens of your scenario must grow as you walk.

**6. Open the pull request** with the checklist of its template. If the scenario should be
one of the release, say so in the request: it then gets a line in the table of the
labyrinths of the README and of the document of the format.

## Change the code

- The subject — the format, the sessions, the documents, the pause and the stream — stays
  free of everything above it: it imports nothing of the server, of the metrics or of the
  configuration. The way the packages stand is in [docs/architecture.md](docs/architecture.md).
- Code is written to the goal first. A test is then written or rewritten against the
  behavior. When the two disagree, the goal decides.
- A number enters with its evidence in words where it is defined.
- Measured facts go in [docs/performance.md](docs/performance.md) with the way to measure
  them again. A document of the repository carries no claim that was not measured.
- The message of a commit names what it adds and what it leaves undone.

## Report a defect

Open an issue with the template of a bug report of this repository: the version, the
scenario or the request, what happened and what you expected. A vulnerability goes the way
[SECURITY.md](SECURITY.md) names, not into an issue.
