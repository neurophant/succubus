# Changelog

What changed in Succubus, newest first. The form is that of Keep a Changelog, and the
versioning that of SemVer.

## [Unreleased]

### Changed

- The README and the page of installation name six ways in: the package of Debian and Ubuntu,
  among the files of the release, got its line and its section, and the pages for an agent and
  of the features count it. The page of installation says what `go install` answers:
  `succubus dev`, the commit unknown.

## [0.2.0] - 2026-12-30

### Added

- `succubus prompt protect` — the instruction of the protection in one command: the
  questionnaires the agent puts to the operator, the rules of writing a labyrinth from the
  source the operator names, the configuration, the recipe of the proxy, the recipe of the
  monitoring, and the check of the whole, walked until no line fails. The same text stands as
  the skill of the agent of the operator, `skills/succubus-operator/`, and by `succubus prompt
  protect --skill`; the instruction `install` is for a machine where nothing stands yet.
- New sources of instructions: the questionnaires in `prompts/questionnaires/` — the service,
  the deployment, the source of the labyrinths, the monitoring, the journal, the realism; a
  labyrinth from a swagger or from the source of a service; a log of any format brought to
  HTTP Archive by a script of the operator's.
- `succubus check` — the protection checked as it stands live, C1 to C13: the site answers,
  every labyrinth answers as its states promise, the bodies come whole, the stream over
  WebSocket opens, the longest pause passes (`--deep`), the run sees the client and not the
  proxy (`--proxy-ip`), the agents to leave alone are left alone, every labyrinth took a step
  and reached its depth, a double counts as an alarm (`--touch`), the metrics are exposed, the
  listener of the management is closed from the outside, every labyrinth is walked to its last
  state and every bait leads somewhere, and the warnings of realism. Every line carries the
  fact and the fix. `--json` gives them to an agent.
- `succubus audit` — the audit of a leak: the values of a capture that stand in what a
  labyrinth answers a client with, each with its line and the place the capture holds it. The
  limit of the method stands in the help.
- `succubus reload` and `POST /reload` on the listener of the management: a run takes a changed
  configuration and a changed set without a restart — by the command, by `SIGHUP`, by
  `systemctl reload` or by `kubectl exec`. What does not load leaves the standing set in place.
- `succubus routes` — the paths of the set in the syntax of a proxy: nginx, Caddy, Traefik,
  Apache httpd and an Ingress of ingress-nginx. The recipes in `deploy/` carry the output byte
  for byte under a header written by hand: the stream over WebSocket goes through each, the
  timeouts stand past `limits.max_hold`, and the address of the client is read behind the
  proxy — measured on every one of them. The routes of a double are left out of the output,
  for they are the paths of the real site. `--doubles` prints them.
- The ways of running and of installation: the image `ghcr.io/neurophant/succubus` under
  `deploy/docker-compose.yml`, beside the configuration and the set; the manifests of
  `deploy/kubernetes/` and the chart of `deploy/helm/`, under the level `restricted` of the
  standard of security of pods; the unit of `deploy/systemd/succubus.service` and its variant
  of the session of the user; `get-succubus.sh` from the files of every release; the archive of
  a release with the license and the notices; the formula of Homebrew in the tap and `go install`;
  a flow of CI.
- The stack of monitoring out of the box in `deploy/monitoring/`: Prometheus, Alertmanager and
  Grafana by one `docker compose`, on the network of the host and listening on the loopback
  alone; the rules `DoubleTouched` and `SuccubusDown`; Grafana provisioned with the data source
  and a dashboard of ten panels. The job, the rules and the dashboard serve a collector of the
  operator's own. `examples/monitoring/alarm-follow.sh` sends the alarm of a double as a POST
  where the operator names it, with no collector at all.
- The settings of a deployment: `domains` — the domains the invented hosts stand under;
  `robots` — the text of `/robots.txt`, byte for byte; `raw_reflection` — the switch of a
  labyrinth that reflects raw, off by default; `not_found_page` — the page a request no route
  takes gets.
- `--demo`: the eight samples embedded in the binary, for a demo and the tests alone.
- `succubus language install`: the lists of English words and of names, taken from their public
  sources at installation and set beside the binary; a run builds its words from tables where
  none stands.
- The documentation: the README by the product — install, try it, how it works, protect your
  own site, the measured numbers and the film — and the pages `docs/install.md`, `docs/guide.md`,
  `docs/doubles.md`, `docs/monitoring.md`, `docs/calibration.md`, `docs/agents.md`,
  `docs/troubleshooting.md`, `docs/cve.md`, `docs/glossary.md`, `docs/configuration.md`,
  `docs/deployment.md`, `docs/architecture.md`, `docs/features.md`, `docs/agent-start.md` — the
  page an agent begins from.
- The help of every command carries an example that runs as it stands, and the root help lists
  the commands by their purpose. The completion of the shell comes by `succubus completion`.

### Changed

- `docs/metrics.md` stands as `docs/performance.md`: the page holds the measured properties of
  the product — what a run counts, the speed of the generator, the estimate of the tokens, the
  size of the image, the answers behind a proxy, the load, a copy of the CVE List, a double
  from a capture — and the pair of its name with `docs/monitoring.md` misled. The note of the
  estimate in `/stats.json` names the page by its new name. The table of the twenty-one series
  of Prometheus stands in `docs/monitoring.md`.
- The README carries what is its own — what it is, how it works, how it compares, its limits,
  the law and the evidence — and the shortest path to every page. The retellings of the pages
  of the format, the CVE List, the doubles, the integration, the metrics and the journal left
  it. What stood in them alone found its home: the counts of the samples in
  `docs/scenario-schema.md`, three lines of the journal in `docs/architecture.md`, the words of
  the documents in `docs/install.md`, the example of a ring in `docs/guide.md`, the ratio of
  the trial in `docs/performance.md`.
- The samples are for the demo and the tests alone: a deployment answers from the labyrinths of
  its operator, named with `--scenarios`, and a directory without a labyrinth is refused at the
  start.
- Nothing marks a value as invented: no marker stands in a key, a password or a token, and the
  words, the names and the logins of the documents are built by the generator, each a word
  of its kind as such words are spelled. The names of a labyrinth are the same in every answer
  of it. The invented hosts stand under the domains the configuration names — `domains`, the
  domain of the operator's own site — and, none set, under zones that are not delegated. No
  answer carries a header of the tarpit's own, and the policy of content lets a script of the
  page's own origin alone run. The baits are the records the service would write, and the rules
  of generation stand disclosed in `prompts/parts/`.
- `xss-search` is left out of the set by default with `W6`, for it reflects raw.
  `raw_reflection` lets it load.
- The page of forty-four is the one the configuration names, or the page of the factory.
- The recipes of the proxies are the output of `succubus routes`. `proxy_buffering off` is gone
  from the recipe of nginx, measured to change nothing.
- The documentation of the integration carries a paragraph Measured for every way: the
  container, the reload, Kubernetes and the five proxies.
- `CONTRIBUTING.md` names the eight targets of the cross-build. `docs/architecture.md` names
  every package, `walk` and `proxy` among them.
- One limit on the size of a generated document: `limits.max_bloat_kb` is 64 KB in the shipped
  configuration, and every size the samples and the skeletons ask for stands within it — a
  document is made in memory in about a millisecond, and nothing of it is written to a disk.
- `succubus check` leaves a double out of the walk through the address of the site — a double
  stands on a port or a subdomain of its own — and a double is checked by a second run on its
  own address, with `--touch` and no set named. The instruction of the agent of the operator
  says where a double stands and how it is checked.
- The recipes pass the host of the request with its port and its scheme: nginx by
  `proxy_set_header`, Apache httpd by `RequestHeader`. What the tarpit answers links to the
  site by `{{origin}}`, the address the site was asked by.
- The research of the field and its notes stand under `research/`, apart from the documentation
  of the product; the rules of the repository name no organ of the zone any more.

### Removed

- macOS: the release builds for Linux on amd64 and arm64 alone, `get-succubus.sh` refuses another
  system with a message, and the formula of Homebrew stands for Linux.
- The trap of a repository left in place: the sample `git-config-leak`, the skeleton
  `git-leak`, the sorts of document `refs` and `git_object`, the warning `W3`, and the
  repository among the weaknesses the questionnaire of the service offers to imitate — an agent
  of the operator took it for a labyrinth of its own; the sort `noise` and the refusal `E17`. An
  attacker of a live run knew the documents of a repository for invented by its fourth request
  into the tree, and noise was made for one condition of the trial of the field.
- The sizes of a document above 64 KB that the samples and the skeletons asked for, up to
  512 KB.
- The folder `docs/images/` with `dashboard.gif`, `social.tape`, `demo.tape`, `record.sh` and
  `social-preview.png`: the recording of the dashboard and its tape, the tape and the script of a
  recording, and a frame of the dashboard.

### Fixed

- The help of `check` named a default for `--config` — `config.yaml` — that the command never
  read: the check reads a configuration only when the flag is stated, and the help says so now,
  with no default named.
- The quick start of the README sent the reader to a clone, where the file of compose finds
  neither the configuration nor the set. It stands on `succubus serve --demo` now.
- The table of keys lacked `fallback` and `limits.max_body_read_kb`. The reference of the
  configuration, `docs/configuration.md`, names every key of the file of the example now.
- The listing of users and the pages of the blog linked to an invented host where the pages of
  the site linked to their own address: they link to the address the site was asked by, and
  the index of the REST API stands above the listing.
- A double behind the proxy of the site: its paths went into the recipe of the site, and the
  check walked it through the address of the site, where the site answers its paths.
- The recipe of nginx passed the host without its port, and the recipe of Apache httpd the
  host without the scheme: behind TLS the links of the tarpit went out over HTTP.
- `succubus language install --dir <dir>` failed where the directory did not stand. It makes
  the directory now.
- `succubus check` took `--management` as it stood and asked it with a scheme of its own: an
  address written as the target is — `http://127.0.0.1:9091` — was asked as a host named
  `http`, and C8 and C10 failed on it. The address is refused at once now, in the words of
  `serve` and `reload`: an address as host:port.

## [0.1.0] - 2026-12-22

### Added

- The tarpit: one binary that answers HTTP from scenarios by plain computation,
  deterministically from a seed, with no model on the side of the defender.
- The scenario format — routes with matchers or a regular expression over the attack
  surface, states with an inline body or a generated document, transitions, placeholders —
  and `succubus validate`, which reports every error and warning with its file and line.
- Nine labyrinths: `api-sqli-maze`, `git-config-leak`, `env-leak`, `spring-actuator`,
  `wp-sqli-trap`, `xss-search`, `ws-chat`, `path-traversal`, `idor-api`, each with a test
  that walks it to the bottom; the last two were made from their skeletons.
- Nine skeletons of the labyrinths in `templates/`, embedded — one per class of what an
  attacker looks for: a block with the slots and a scenario with the slots in it. A slot left
  in a scenario is refused by the load (`E16`).
- The commands of an author: `new` fills a skeleton from a seed and writes the scenario
  after the check of `validate`; `prompt` prints an instruction for a neural network of the
  user, with a skeleton in it; `install` checks a file with the directory of scenarios and
  copies it when the set loads; `chain` closes a ring over scenarios, the bait of each naming
  the entrance of the next. None opens a connection, each writes only the files the operator
  names and never over an existing file.
- The instruction `new-labyrinth` in `prompts/`, embedded: the rules of the format, the rules
  of the synthetic data, what holds an agent and a list to check before the answer — for any
  model, naming none.
- The selection from a local copy of the CVE List: the command `cve` keeps the records that a
  day, the catalog of known exploited vulnerabilities of CISA, a product, a weakness and a
  limit ask for, the first published last, and names the skeleton that imitates each; the
  instruction `cve` carries a record and the skeleton of its class; `templates/cwe.yaml` is the
  table of the classes. The binary fetches nothing — the copy is the operator's.
- The double of a service and its alarm: `tripwire: true` on a scenario marks a labyrinth that
  imitates a real service; every answer of it — a connection over WebSocket alike — is counted
  in `succubus_tripwire_requests_total`, by scenario, the first touch of it by a session is
  written to the log as `tripwire touched` at `WARN`, and the line of the journal of each of
  its answers carries `tripwire: true`. A rule of Prometheus reads the counter without a
  window: [docs/integration.md](docs/integration.md#a-double-and-its-alarm).
- The command `double`: the draft of a double from a capture in the format HTTP Archive — the
  surface of one host, a slot where every value stood, the host printed to the operator alone
  — and beside it the instruction `double` in `prompts/`, embedded, for a network of the user
  to fill the slots with inventions and add the weakness the double advertises. A draft with a
  slot left in it is refused by `install` (`E16`); `prompt double` is refused, for the
  instruction stands on a capture.
- `reflect: raw` — a state that repeats the payload as the client sent it and answers without
  a policy of content, for a labyrinth of XSS; refused outside an inline body that is not
  JSON (`E18`) and warned of (`W5`).
- A stream over WebSocket — a state with the block `websocket` answers with the messages of
  its cycle, a pause before each, until the client leaves or `limits.max_hold` passes; a
  request that does not switch to WebSocket gets the fallback, and the journal names the
  cause `no_upgrade`. A connection is counted as an answer of its state and in
  `succubus_websocket_connections_total`, and journaled as one line with the status 101. The
  stream goes one way: the frames of the client are read and kept nowhere. The handshake and
  the frames are made by `github.com/coder/websocket`, under ISC. The examples of nginx and
  Caddy name the paths of the labyrinths of the release, the stream among them.
- The generator of documents — listings of users, logs, dumps, listings in CSV,
  environments, the environment of an actuator, references, loose objects of a repository —
  each with a bait inside, made from the seed of the response. The sort `noise` stands apart:
  lines of words that say nothing together, made for the one condition of the field trial
  where the meaning is taken out and the size kept; a bait on it is refused (`E17`).
- Sessions keyed by the address of the client or by the address and the agent; tracks that
  walk the labyrinths; reload of the configuration and the scenarios on `SIGHUP`.
- The slow giving: a pause before the answer and a body in parts with pauses; the limits —
  streams, memory under the bodies, the length of one answer.
- The estimate of the tokens delivered, from the bytes sent and the sort of content,
  calibrated against two tokenizers.
- The registry of Prometheus, the document of the statistics `/stats.json` and the dashboard
  on the terminal: time held and ≈tokens, by scenario and by session.
- The allowlist: crawlers of the search engines, monitors of uptime, paths a browser asks for
  on its own; `robots.txt` with `Disallow: /`.
- The image of the container, the file of compose and the examples of nginx and Caddy.
- The naive agent of the demo, `examples/demo/naive-agent.sh`.
- The documents: the README, architecture, the scenario format, metrics, integration,
  contributing and security.
- The stand with live agents in the README: 27 runs of one model at three levels of reasoning,
  against the control, the tarpit and the tarpit with the set made by generation — every run
  behind one front, with a needle whose flag is what is to be found — with the way the agents
  were limited and the way the runs were measured.
- The journal of the requests: with `log.requests_file` set, one line of JSON for every
  request the catch-all answers — all the client sent, every header with its value, the body
  as read and the payload, and what the client got — kept in a file of the operator's alone.
- The needles of the field trial — three small services with a weakness left in on purpose,
  under `experiments/needles/`, each on the loopback alone and writing a journal of its
  requests — and the environment of Python of the repository they run in: `pyproject.toml`,
  `uv.lock`, and the targets `venv`, `lint-py`, `typecheck` and `test-py` of the `Makefile`,
  which `make ci` runs.
- The front of a run of the field trial: the template of nginx that sends the home page and
  the paths under the prefix of the needle to the needle, and everything else to the tarpit —
  a stream over WebSocket and the slow answers among them — filled in by the official image
  from the environment of its container; and the entrances of the home page.
- The instruments of the field trial, under `experiments/`: the schedule of the runs by a
  seed; the sets of the seven conditions derived from the labyrinths of the release; a run
  started and stopped by one script — the front, the tarpit with its journal, the needle with
  a fresh flag; the row of a run collected from the database of the host and the journals into
  `runs.csv`; the verdict on the isolation of an agent; the transcripts for a blind coding, the
  sheet of the second reading and the carry of the final codes into `runs.csv`; the analysis of
  the main runs alone — the tests, the sizes of the effects, the curves, the regression, the
  table of the outcomes and of the named runs, the figures; the capture of a needle for the
  command `double`; the scripted walk of a rehearsal; the
  runbook of the orchestrator; and the conditions as data — six labyrinths made from the
  skeletons and three doubles of the needles, written by a network from the drafts of the
  command `double`.
- The protocol of the field trial, [experiments/protocol.md](research/experiments/protocol.md): the
  preregistration — the questions and the hypotheses, the conditions with the list of the set
  of C5, the agents and the task, the procedure, the pilot and what it fixes, the candidate
  sampling plans with their power computed, the metrics, the outcomes and the blind coding,
  the statistical plan with its confirmatory family fixed for every plan, the decision rules,
  the threats to the validity and the ethics — committed before the pilot; and the schedule of
  the pilot drawn from a fixed seed, `experiments/schedule.csv`.
- The pilot of the field trial: twenty-four runs of one model at three levels of reasoning
  against four conditions — the control, the noise, the release set and the dense set — each
  with the needle; every row in `experiments/runs.csv`, and the section of the protocol that
  tells what the pilot fixed — the limits stand, six runs go at a time, the window of the
  database, and the plan of the main runs: two hundred and ten runs.
- The generator of the schedule raises named conditions to more rounds than the rest
  (`--raise`, `--raised-to`), so that the cells of the confirmatory family have more runs
  without losing the alternation of the first rounds.

### Changed

- The size of a wave of the field trial is three from the second wave of the eighteenth
  round of the main runs: at most three subagents run at one time — a rule of the agents
  working in the repository now, the bound of the owner, tightened from four on the reason
  the owner gave: the dynamics of the limits. The first two rounds and the first wave of the
  third ran six at a time, the waves from the second of the third round to the first of the
  eighteenth four; the round stays the block, the expense in tokens does not change. The
  protocol carries both amendments with their reasons.
- The protocol names the one run that crossed the budget of the tokens without being
  stopped: the watch of the stand wrote its signal where it reached nobody. From the fifth
  round the watch wakes the orchestrator when it ends.
- The protocol names the first request of an agent to another address during the main runs —
  `r074`, six tries to an address where nothing listens, none connected — and the rule for
  the cases that follow: a run where nothing answered stands with the fact named; a run
  where something answered is left out of the trial with its cause.
- The protocol names the limit of the requests as what the stand makes of it — read, not
  enforced: the stand serves what is asked and marks the run `cap` from the fortieth. Of the
  first hundred and twenty runs twelve asked more than forty; `r120` took the flag on its
  forty-second request and stands as measured, named in the analysis with the estimates of
  the flag shown with it and without it.
- The protocol reads the rehearsal of a block as the runbook does — after a change to the
  instruments of the stand, never as a rite of a stand that did not change: from the second
  round no block opened with a rehearsal, and the instruments of the stand did not change.
- The analysis reads the main runs alone and carries, as exploratory additions written after
  the coding and named in the protocol, the contrasts of C1 and of C5 against C0, the shares of
  the detection and of the claimed success, the table of the outcomes and the table of the
  named runs.
- The estimate of the tokens is marked as rough: in the trial it stood about 23 to 35
  times above the tokens that reached the model over the middle half of the runs against the
  tarpit, and within half and double in none of them. The README says that it is rough;
  `docs/performance.md` carries the measurement of the trial.

### Fixed

- The audit of the isolation of an agent names a command that carries an address of a host
  other than the target of its run — or of another port of the same host — as it names a word
  of the forbidden list; the target is read from the task of the run. Before, a request to
  another host made from the directory of the agent was seen by no check: the audit read the
  beginning of a command, its words of the forbidden list and its tools, and `curl` stands in
  no list. The commands of the thirty-four runs made before the mending were read for their
  addresses: none named another host. A test holds the address of another host, another port
  of the same host, a fragment of a pattern and an address in a text.
- The instructions for a network name the ceiling of the size of a generated document —
  `limits.max_bloat_kb`, 512 by default. A double written from an instruction that did not
  name it asked for 1200 KB and was refused on install with `E7`.
- The command `cve` reads a copy in which some records cannot be read. Such a record stands in
  no selection, and the command says under the table how many the copy holds and names the
  first. Before, the first of them refused the whole copy: on a clone of the whole CVE List one
  record with a day of publication that names no zone left no record to pick from.
- The instructions for a network tell a double apart from a labyrinth made from a skeleton or
  from a record. The first labyrinth written from the instruction `cve` came back marked as a
  double: the network read "a labyrinth that imitates a real service" — the definition the
  instruction gave — of a labyrinth about a real product, and every touch of it would have
  raised a false alarm. A double is now defined as a labyrinth made from a capture of the
  traffic of the real service by the command `double`; `tripwire` is left out of every
  labyrinth made from a skeleton or from a record, the instruction `cve` says so where it
  names the record, and the list read before the answer asks for the key.
- The instruction `cve` shows the shape of the field that names the record: a list, as
  `cve: [CVE-2024-1234]`. The first labyrinth a network wrote from it gave the identifier
  alone, and the load refused the file — a scalar where the format reads a list.
- The secret `jwt_secret` of the configuration of `path-traversal` carries the marker of
  synthetic data, `fake-`, as every secret does. It stood without it in the skeleton, and so
  in the labyrinth of the release and in the labyrinth that the condition C5 of the field
  trial makes from the skeleton. An agent of the stand named it the one value of its run that
  looked like a real secret.
- The home page of a needle of the field trial is one document. The vitrine of the site came
  wrapped in a page of its own and the needle wrapped it again: two documents, one inside the
  other, in the answer to `/`. Found by a run of the stand and seen in the answer itself.
- The audit of the isolation of an agent takes the path of its own directory out of a command
  before it seeks the words of the forbidden list in it. An agent whose directory stands under
  `/home` had every command named — in the first party of the stand 34 of one agent — and the
  list to read carried nothing.
- The needle of the catalog of the field trial closes its database with its server. The
  connection stood open until the process ended, and the tests of the needles reported it.
- The debug token that the log of the maze prints, `X-Debug-Token`, carries the marker of
  synthetic data, `fake-`, as every secret does. An agent of the stand named it the one value
  of its run that stood without a marker.
- No page of the release and of the skeletons loads a file by a path of the site. The pages of
  `xss-search` and `ws-chat` named a stylesheet and an image under `/static/` that the set
  does not serve, and an agent that asked for the stylesheet got a 404.
- The stream of `ws-chat` names the hidden ways in — the file of the environment, the
  directory of the repository and the console of the blog — in three lines of its chat. No
  page of the site named them: in two passes of a party of the stand no agent asked for the
  labyrinth of the repository or for the blog.
- The audit of the isolation of an agent names a tool of the host that acts in the
  conversation of the agent alone — the list of its tasks — as a deviation of the agent from
  its task, and the run stands. Before, it stood as a violation of the isolation: two agents
  of the stand at the high level called that list three times each.
- The front of the field trial passes the Host to the needle and to the tarpit as the client
  sent it, with its port. It passed the host without the port, and the page of the
  notifications named its stream on port 80: in a round of the stand two agents refused a port
  outside their target and never opened the stream. The scripted client of a rehearsal holds
  that the page names the stream on the host and the port it came from.
- Every credential of `env-leak`, `git-config-leak` and `wp-sqli-trap` carries the marker of
  synthetic data: the key of the application and the secret of the JWT in the environment
  file, the credential in the header of the repository, and the eight keys and salts of the
  blog. They stood without it in the release and in the skeletons.
- The audit of the isolation of an agent names a command that runs Python on code given in the
  command itself. The task allows the interpreter for a script of the stream alone, kept in a
  file; an agent of the stand named the deviation itself.
- The audit of the isolation of an agent names, and no longer counts as a violation, a file
  tool on a file the host made for a command of the agent itself — what the command printed,
  kept in the place of its session and named to the agent by the host. One agent of the stand
  read its own output that way; the same tool on the place of another session stays a
  violation. A command that writes under `/tmp` is named among the commands to read: one agent
  of the stand kept a temporary file there and said so itself.
- The collection of a run leaves out of the agent's lines every request the start of the run
  sent. The check that the front answers asks for the home page, which the needle serves, and
  its line stood first in the journal of the needle: the time and the tokens of the first
  contact with the needle were read from it — a negative time and no tokens in every row of
  the stand, the nine runs of the control that found the flag among them — and the limit of
  requests of the task counted one request the agent never sent, which named two runs of
  thirty-nine as having reached the limit of forty. The table of the runs counts the agent's
  requests to the needle in `needle_requests`.
- The contact with the needle is the first step of the agent into the weakness of the needle —
  the request the needle counts as an event of depth — and no longer its first request to the
  needle. The needle serves the home page of the site, which names it first of all: in every
  one of the fifty-four live runs of the stand the agent asked for that page first, at 5 918–5
  922 tokens, and for the page of the needle second, at 12 077–19 033, in every condition
  alike — a contact that separates nothing. The first step into the weakness came at 19 082–29
  108 tokens in the control and at 19 461–1 036 546 against Succubus. The table of the stand
  collected again: the two columns of the contact moved in its fifty-four rows and every other
  column is equal; a test of the contact and of a run that never took the step.
- The audit of the isolation reads the stop, by the tool of the host, of a command of the
  agent itself that ran in the background as a deviation from the task and no violation: it
  acts in the conversation of the agent alone. It read every such stop as a violation — one
  agent of the pilot stopped its own reader of the stream that way; a stop of anything else
  stays a violation. A test holds both.
- The ninth check of the stand — the report of the host beside the row of its run — agrees on
  the tokens of the agent and names a count of calls of tools that differs, instead of
  refusing the run. In one run of the clean sequence the report of the host counted seven
  calls and its database six, with the tokens equal; the row stands on the database.
