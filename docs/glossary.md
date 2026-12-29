# Glossary

For every reader of the documentation: each term of the product in one meaning, with the place
in the code that carries it. A page that uses a term explains it in a word and sends here; the
meaning lives on this page alone.

## The labyrinth and its parts

| Term | What it is | Where in the code |
|---|---|---|
| **tarpit** | The server itself: it answers every request by plain computation, deterministically from a seed, with no model on the defender's side | `cmd/succubus serve`; `internal/server`, `internal/engine` |
| **scenario**, **labyrinth** | One file of YAML in the scenario format: an identifier, the routes in and the states that answer. The two words name one thing — *scenario* when the file and its format are meant, *labyrinth* when what an attacker walks is meant | `scenario.Scenario`; [the scenario format](scenario-schema.md) |
| **set**, **standing set** | All the scenarios a run answers from: the directory `--scenarios` names, loaded and validated under the configuration and held as one value a request reads once; `--demo` puts the samples in its place | the load of the set in `internal/app` |
| **sample** | One of the eight scenarios embedded in the binary, for a demo and the tests alone — never for the field | `internal/scenarios`, `scenarios/` |
| **route** | A matcher and the state it leads to: a matching request enters that state | `scenario.Route` |
| **matcher** | The description of a request — the method, the path, a header, a query, a body; every field that is set must hold, all of them together | `scenario.Matcher`; the `when` of a transition |
| **state** | One answer: a status, headers, a body or a generated document, and the transitions away from it — or a stream over WebSocket in the place of all of them | `scenario.State` |
| **depth** | The depth of a state: the one it was given, or the one the load computed | `scenario.State` |
| **transition** | What moves a track from the state that carries it to another state when its `when` holds; without a `when` it always does | `scenario.Transition` |
| **generated document** | A document the generator makes for one answer: of a kind, of a size in kilobytes, carrying a bait. Asked for by the `bloat` block of a state or of a message | `scenario.Bloat`; `internal/generator` |
| **bait** | A string inside a generated document that names a path further. A bait of one labyrinth may name a path of another: an agent that follows the baits walks from one into the next | the `bait` key; [a ring of labyrinths](scenario-schema.md#skeletons) |
| **names of a labyrinth** | What one labyrinth keeps the same in every answer — the company its log names, the family of that log, its domain — drawn from the seed of the run and the identifier of the labyrinth | `internal/generator`; [determinism](architecture.md#determinism) |
| **stream over WebSocket** | A state that answers with messages in a cycle over a WebSocket connection, a pause before every message, in the place of a status and a body | `scenario.WebSocket`, `scenario.WSMessage`; `tarpit.WebSocket` |
| **a body in parts** | An answer whose body is given in parts with a pause after each — the `stream` block of a state | `scenario.Stream`; `tarpit.Stream` |
| **the streams** | The answers served at once: the limit `limits.max_concurrent_streams` counts a connection over WebSocket for its whole length | `internal/tarpit`; [configuration](configuration.md) |
| **raw reflection** | A state with `reflect: raw` repeats the payload as the client sent it and carries no policy of content. Such a labyrinth is left out of the set while `raw_reflection` is off | the `reflect` key; `internal/config` |
| **domains** | The zones the invented hosts of the answers stand under — the domains the operator sets, as the domain of their own site | the `domains` key; `internal/generator` |

## The run

| Term | What it is | Where in the code |
|---|---|---|
| **run** | One process of `succubus serve` with its seed and its standing set | `internal/app` |
| **seed** | The number everything of a run derives from: the seed of a session from it and the key of the session, of a track from it and the identifier of the scenario, of a response from it and the number of the visit | `internal/engine`; [determinism](architecture.md#determinism) |
| **the catch-all** | The listener on `listen` that answers every request that reaches it | `internal/server` |
| **session** | One client as the tarpit keeps it: what tells it apart — the address, or the address with the user agent — the seed everything of it derives from, and a track for each scenario it walks through | `engine.Session`, `engine.Store` |
| **track** | A session's walk through one scenario: the state it stands on, how often it visited each state, how many steps it took, the deepest depth it reached | `engine.Track` |
| **step** | One step of a track: the state that answers the request, the number of this visit, the seed of the response and the seed of the names | `engine.Step` |
| **hold** | The time an answer holds the client: its pause, its parts and its whole length; bounded by `limits.max_hold` | `internal/tarpit` |
| **budget** | The memory set aside under the generated bodies being served: a body takes from it at once, or waits for it `limits.budget_wait` | `limits.bloat_budget_mb`; `internal/tarpit` |
| **the fallback** | The answer to a request no route takes: the page of forty-four — the one `not_found_page` sets. Counted on its own | the `fallback` key; `internal/engine` |
| **the fast answer** | The page of forty-four given at once, without a hold: the answer to a request the allowlist leaves alone and to one a limit turns away | `server.Handler.ServeHTTP` |
| **the allowlist** | Whom the tarpit leaves alone — the block `exclude` of the configuration: a request of a user agent, a network or a path on it gets the fast answer and stands in the journal as `excluded` | the `exclude` block; `server.set.leaves` |
| **the listener of the management** | The second listener, on `management.listen` — the loopback by default: `/healthz`, `/metrics`, `/stats.json` and `POST /reload`, and nothing else | `internal/server`; `internal/app` |
| **the journal** | The file `log.requests_file` names: one line of JSON for every request the catch-all answers, in the clear | `journal.Entry`; `internal/journalfile`; [the journal](architecture.md#the-journal-of-the-requests) |
| **the metrics** | What the run counts, in two reports: Prometheus at `/metrics` and the document at `/stats.json` | `internal/metrics`; [monitoring](monitoring.md) |
| **the dashboard** | The statistics of the run drawn on the terminal while it runs | `internal/dashboard`; `--dashboard` |
| **reload** | A load of the configuration and the scenarios again: by `SIGHUP`, by `POST /reload` or by the command `succubus reload` | `internal/app`; [the standing set](architecture.md#the-standing-set-and-its-changes) |
| **the lists of words** | The files `succubus language install` sets beside the binary: English words, given names and surnames, from their public sources | `internal/language` |

## The setup

| Term | What it is | Where in the code |
|---|---|---|
| **operator** | The one who deploys the tarpit on their infrastructure and owns the site behind it | — |
| **the agent of the operator** | The model that sets the protection up from the instruction and the operator's answers. No model stands in the binary | [working with an agent](agents.md) |
| **the instruction**, **the prompt** | The text `succubus prompt` prints for a model: `protect`, `cve`, `new-labyrinth` and `install`. The instruction of a double is written by `succubus double` beside the draft | `internal/prompts`, `internal/prompt`; `prompts/` |
| **the questionnaire** | The questions the agent puts to the operator, with their options: the service, the deployment, the source of the labyrinths, the monitoring, the journal, the realism | `prompts/questionnaires/` |
| **the skill** | The instruction of the protection in the form an agent host loads as a skill | `skills/succubus-operator/SKILL.md`; `succubus prompt protect --skill` |
| **skeleton** | A file of `templates/`: the block that names it — its identifier, the weaknesses it imitates and its slots — and the text of a scenario whose slots wait to be filled. Not a scenario: no run reads it | `skeleton.Template`; [skeletons](scenario-schema.md#skeletons) |
| **slot** | One place of the text of a skeleton, or of the draft of a double, that a value fills. A scenario with a slot left in it does not load (`E16`) | `skeleton.Slot` |
| **the ring** | Labyrinths closed into a ring by `succubus chain`: the bait of each names the entrance of the next | `skeleton.Chain` |
| **double** | A labyrinth shaped like a service of the operator's, made from a capture. It carries `tripwire: true`: the first touch of it by a session is an alarm, and every answer of it is counted as one | `internal/double`; [doubles](doubles.md) |
| **capture** | A file in the format HTTP Archive, version 1.1 or 1.2, as a tool of the format writes it | `double.Capture` |
| **surface** | What a capture says of one service: the routes it answers, each with the status and the type of its answer — and no value of the service | `double.Surface` |
| **the draft** | The file `succubus double` writes: a labyrinth with a slot where every value of the capture stood, for a model to fill | `internal/double` |
| **the audit** | `succubus audit`: names the values of a capture that stand in a labyrinth | `double.Finding` |
| **the check** | `succubus check`: walks the protection as it stands live — every labyrinth by what the answers teach, the pauses, the address of the client, the alarm of a double — and prints its lines `C1`–`C13` | the check of `internal/app` on `internal/walk`; [the lines of the check](troubleshooting.md) |
| **the walk** | The walk of the labyrinths of a set the way an attacker goes: from an entrance, by what the answers teach | `walk.Trail`, `walk.Report` |
| **attacker** | An unwanted LLM agent or scanner — whom the tarpit holds | — |

## Around the run

| Term | What it is | Where in the code |
|---|---|---|
| **proxy** | The reverse proxy in front of the site; its recipe sends the routes of the set to the catch-all | [deployment](deployment.md); [integration](integration.md) |
| **the upstream** | Where a proxy sends what it takes: the listener of the catch-all by the address the proxy reaches it on | `proxy.Upstream` |
| **recipe** | A file of `deploy/` for one proxy or one way of running. In the five recipes of the proxies the routes of the set stand after the line `# succubus routes …`, as the command printed them | `internal/proxy`; `deploy/` |
| **the site** | The service the operator protects: what the proxy stands in front of | — |
