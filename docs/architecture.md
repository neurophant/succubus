# Architecture

Succubus is one binary with no model in it. It listens on two addresses, answers HTTP from
scenarios by plain computation, and the run writes one file — the journal of the requests —
only when the operator names it. A run opens no connection to anywhere. The commands of an
author in the same binary write the files the operator names and nothing else and open no
connection. The commands `reload`, `check` and `language install` make requests of their own —
to the run itself, or to the public sources of the lists of words — and no command speaks to
a model.

For the reader who wants the whole of it: what stands where, how a run starts, how a request
is answered, how a set changes, how a run is counted and checked, and how the agent of the
operator sets it all up. Every flow is drawn. Every box and every arrow names the package and
the function of the code that does it. The words are those of the [glossary](glossary.md).

## The system in its place

```mermaid
flowchart LR
    attacker["An LLM agent or a scanner"]
    operator["The operator"]
    agent["The agent of the operator"]
    prometheus["Prometheus"]

    subgraph theSite["The site of the operator"]
        proxy["The reverse proxy"]
        site["The site"]
    end

    subgraph theTarpit["Succubus: one binary, one process"]
        catch["The catch-all on listen"]
        mgmt["The listener of the management on management.listen"]
        run["The run: the standing set, the sessions, the metrics"]
    end

    files["scenarios/, config.yaml, the recipe of the proxy, the recipe of the monitoring"]
    journal["The journal: log.requests_file"]

    attacker -->|HTTP| proxy
    proxy -->|the paths of the site| site
    proxy -->|the routes of the set| catch
    catch --> run
    mgmt --> run
    operator -->|the answers to the questionnaires| agent
    agent -->|writes| files
    agent -->|"succubus validate, serve, check"| proxy
    files -->|loaded at the start and at every reload| run
    prometheus -->|GET /metrics| mgmt
    run -->|one line of JSON a request| journal
```

- **The attacker reaches the catch-all through the proxy.** The recipe of the proxy sends the
  routes of the set to the listener on `listen`. The paths of the site stay with the site.
  How each way of running wires it: [deployment](deployment.md).
- **A run opens its two listeners and nothing else.** The clients the binary has belong to
  three commands: `reload` makes one `POST` to the listener of the management, `check` walks
  the tarpit and reads its reports, `language install` reads the public sources of the lists.
- **The listener of the management** serves `/healthz`, `/metrics`, `/stats.json` and
  `POST /reload` on `management.listen` — the loopback by default. Prometheus scrapes it. The
  dashboard reads the same report inside the process.
- **The agent of the operator** works on the same machine: it writes the files and runs the
  commands of the same binary. It reaches the tarpit only as any client does — through the
  proxy — and the listener of the management.
- **The journal** is the one file a run writes, and only when `log.requests_file` names it.

## The start of a run

```mermaid
sequenceDiagram
    participant serve as cmd/succubus serve
    participant app as app
    participant config as config
    participant scenario as scenario
    participant language as language
    participant generator as generator
    participant journalfile as journalfile
    participant store as engine.Store
    participant server as server

    serve->>app: Load(opts)
    app->>config: Load(path) over the defaults
    app->>app: readConfig, the flags over the file, then Validate
    alt the samples are named
        app->>scenario: Check(the samples embedded, Limits(cfg))
    else a directory is named
        app->>scenario: Load(dir, Limits(cfg))
    end
    scenario-->>app: the scenarios and their warnings
    app->>language: Load(dir), the three lists and their digests
    app->>generator: SetLists
    app-->>serve: the standing set
    serve->>journalfile: Open(requests_file), when the configuration names one
    serve->>app: Serve(ctx, opts, standing, journal)
    app->>app: NewLogger(cfg.Log)
    app->>app: signal.Notify of SIGHUP, SIGINT and SIGTERM
    app->>app: the seed of the run, drawn when it is zero
    app->>store: NewStore(seed, session.ttl, session.max)
    app->>server: New(cfg, scenarios, store, log, build, journal)
    server->>server: NewHandler, then load and newSet
    app->>server: SetReload(reloader)
    server->>server: Listen, the catch-all and then the management
    app->>app: the log, with the addresses, the seed and the count of scenarios
    par the sessions are swept
        app->>store: Run(ctx), a sweep every minute
    and the signals are watched
        app->>app: watchSignals
    and the dashboard is drawn on a terminal
        app->>app: dashboard.New(interval).Run(ctx)
    end
    app->>server: Serve(ctx, shutdownFor)
```

The command `runServe` reads its flags into `app.Options` and loads what the run answers from
before anything listens. `app.Load` reads the configuration — a missing file leaves the
defaults — and stands the flags over it. It loads the set from the directory `--scenarios`
names, or the samples embedded when `--demo` is set, under the limits of the configuration. It
reads the lists of words beside the binary and hands them to the generator. The composition
root then opens the journal the configuration names, and `app.Serve` runs the tarpit.

Each step that fails ends the command before the next: a configuration that does not hold, a
set that does not load or holds nothing, a list that is not the one the installation writes, a
journal that cannot be opened, a port that cannot be taken — the listener opened before it is
closed again.

What is made once and never again belongs to the start: the logger (`log.level`, `log.format`),
the seed of the run, the store of the sessions (`session.ttl`, `session.max`), the two listeners
(`listen`, `management.listen`), the journal (`log.requests_file`) and the dashboard
(`dashboard.enabled`, `dashboard.interval`). A changed value of one of these needs a new run.
Everything else the standing set holds takes its new value at a reload —
[the configuration](configuration.md) names which for every key.

The first lines of the log say where the run listens, its seed, how many scenarios it answers
from and how many words of each list it took. A run on the samples says so with a warning, and
so does every warning the set loaded with.

## The packages

| Package | What it holds |
|---|---|
| `scenario` | The format of a scenario: its types, the loading of a directory, the validation of a set — from a directory or from bytes — the matching of a request against a `when`, the payload of a request, the slot of a skeleton refused, and the replacing of one scalar in the text of a file |
| `engine` | Sessions and their tracks, the routing of a request to a scenario, the step of a track, the seeds |
| `generator` | Fake values, templates rendered, documents generated — each a function of the seed of a response — the names of a labyrinth, a function of the seed of the labyrinth, and the vocabularies its words are built from |
| `language` | The lists of English words and of names taken from their public sources at installation and read back from beside the binary; where none stands, the generator builds its words |
| `tarpit` | The pause before an answer, the giving of a body in parts, and the stream of messages over a connection of WebSocket |
| `tokens` | The estimate of the tokens of a body |
| `config` | What the operator sets: the types, the defaults, the validation |
| `metrics` | The registry of the run — what is counted, and its two reports: Prometheus and the document of the statistics |
| `dashboard` | The frames of the statistics drawn on the terminal |
| `journal` | The port of the journal of the requests: the entry of one request and the interface that takes it |
| `journalfile` | The journal of the requests kept in a file |
| `server` | The two listeners and the pipeline of a request, with the handshake of WebSocket and the making of every message of a stream |
| `app` | The assembly: the options of the command line, the load of a standing set, what a scenario may ask for under a configuration, the run with its signals and its reload, the address of the listener of the management as the command line and the configuration state it, and the check of the protection as it stands live, which stands on the walk |
| `templates` | The skeletons of the labyrinths, embedded in the binary: one file per class; and the table of the classes, which of them imitate a weakness |
| `skeleton` | The reading of a skeleton, the filling of its slots from a seed, and the ring closed over scenarios |
| `prompts` | The instructions for the model of the user, embedded in the binary, and the parts they share |
| `scenarios` | The samples of the release, embedded in the binary: a demo and the tests stand on them alone |
| `prompt` | The assembly of an instruction with what a command fills into it |
| `cve` | The records of the CVE List read from a local copy, the selection by what an operator asks, and the reading of the table of the classes |
| `double` | The reading of a capture in the format HTTP Archive, the surface of one host of it, the draft of a double made of it — a slot where every value stood — with the description of the surface an instruction carries, and the audit of a labyrinth against the values of the capture |
| `walk` | The walk of the labyrinths of a set the way an attacker goes — from an entrance, by what the answers teach — with a mirror of the server that says which state answers a request before it is sent |
| `proxy` | The paths of the set written in the syntax of a proxy: nginx, Caddy, Traefik, Apache httpd and an Ingress of ingress-nginx |
| `cmd/succubus` | The commands `serve`, `reload`, `validate`, `version`, `new`, `prompt`, `install`, `chain`, `cve`, `double`, `language`, `routes`, `audit`, `check` and the completion of the shell; the composition root, which opens the journal and hands its port to the run |

The subject — the format, the sessions, the documents, the pause and the stream, the
estimate — depends on nothing above it. `scenario`, `generator`, `tarpit`, `tokens`, `config`,
`journal` and `language` import none of the other packages of the product. So does `double`,
beside them: it reads a capture and writes its draft as text, in the form the loader reads.
Above them:

| Package | Imports, of the product |
|---|---|
| `engine` | `scenario` |
| `metrics` | `engine`, `tokens` |
| `dashboard` | `metrics` |
| `journalfile` | `journal` |
| `server` | `config`, `engine`, `generator`, `journal`, `metrics`, `scenario`, `tarpit`, `tokens` |
| `app` | `config`, `dashboard`, `engine`, `generator`, `journal`, `language`, `metrics`, `scenario`, `scenarios`, `server`, `walk` |
| `skeleton` | `scenario` |
| `prompt` | `scenario` |
| `cve` | `scenario` |
| `walk` | `engine`, `scenario` |
| `proxy` | `scenario` |
| `cmd/succubus` | `app`, `cve`, `double`, `journal`, `journalfile`, `language`, `prompt`, `prompts`, `proxy`, `scenario`, `skeleton`, `templates` |

The same graph, drawn — an arrow reads *imports*:

```mermaid
flowchart TB
    cmd["cmd/succubus"]
    app["app"]
    server["server"]
    walk["walk"]
    cve["cve"]
    prompt["prompt"]
    proxy["proxy"]
    skeleton["skeleton"]
    double["double"]
    dashboard["dashboard"]
    journalfile["journalfile"]
    metrics["metrics"]
    engine["engine"]
    config["config"]
    generator["generator"]
    journal["journal"]
    language["language"]
    scenario["scenario"]
    tarpit["tarpit"]
    tokens["tokens"]
    prompts["prompts"]
    templates["templates"]
    scenarios["scenarios"]

    cmd --> app
    cmd --> cve
    cmd --> double
    cmd --> journal
    cmd --> journalfile
    cmd --> language
    cmd --> prompt
    cmd --> prompts
    cmd --> proxy
    cmd --> scenario
    cmd --> skeleton
    cmd --> templates
    app --> config
    app --> dashboard
    app --> engine
    app --> generator
    app --> journal
    app --> language
    app --> metrics
    app --> scenario
    app --> scenarios
    app --> server
    app --> walk
    server --> config
    server --> engine
    server --> generator
    server --> journal
    server --> metrics
    server --> scenario
    server --> tarpit
    server --> tokens
    walk --> engine
    walk --> scenario
    cve --> scenario
    prompt --> scenario
    proxy --> scenario
    skeleton --> scenario
    dashboard --> metrics
    journalfile --> journal
    metrics --> engine
    metrics --> tokens
    engine --> scenario
```

`templates`, `prompts` and `scenarios` hold no logic: the directive that embeds a directory has
to stand in it, so each carries one small package that hands out the files embedded.

Sessions live in memory. There is no storage layer under them. The journal of the requests
is the one place a run writes, and it stands behind a port: `server` and `app` know the port
alone, `journalfile` implements it, and the composition root opens the file and hands the
port to the run.

## The life of a request

Every request of the catch-all walks one pipeline, in this order. Each stage that refuses
answers at once with the page of forty-four — the page `not_found_page` sets, the factory one
while it is empty — and counts why.

```mermaid
sequenceDiagram
    participant client as The client
    participant handler as server.Handler
    participant set as server.set
    participant entry as journal.Entry
    participant store as engine.Store
    participant engine as engine.Engine
    participant build as set.build
    participant tarpit as tarpit
    participant metrics as metrics.Metrics

    client->>handler: ServeHTTP(w, r)
    handler->>set: Load, the standing set of this request
    handler->>handler: clientIP(r, trusted)
    handler->>entry: begin(r), when a journal keeps the requests
    alt the allowlist leaves it alone
        handler->>metrics: Excluded(reason)
        handler->>client: the fast answer
    else no place among the streams
        handler->>metrics: Rejected(streams)
        handler->>client: the fast answer
    else a place is taken
        handler->>set: request(r), the body read when it is wanted
        handler->>store: GetOrCreate(Key(ip, agent, byAgent))
        handler->>engine: Route(sess, req)
        alt no route takes it
            handler->>metrics: Fallback()
            handler->>client: the fast answer
        else a route takes it
            handler->>engine: Step(track, route, req)
            opt the first touch of a double
                handler->>handler: log.Warn of the tripwire touched
            end
            alt the state streams over WebSocket
                handler->>tarpit: ServeWebSocket, the stream below
            else the state answers
                handler->>build: build(r, req, ip, step, now)
                alt no memory in time
                    handler->>metrics: Rejected(budget)
                    handler->>client: the fast answer
                else the answer is made
                    handler->>tarpit: Serve(ctx, w, resp, delay_scale, rng)
                    tarpit->>client: the pause, the headers, the body
                    handler->>metrics: Observe(Answer)
                    handler->>store: sess.Answered
                end
            end
        end
    end
    handler->>entry: end(e), Record
```

1. **The address of the client.** The address of the connection — unless it is one of the
   `trusted_proxies`: then the address the proxy reports in `X-Real-IP`, or in
   `X-Forwarded-For` read from its end past every trusted address.
2. **The line of the journal.** When a journal keeps the requests, the line of this one is
   begun before any other work: what the request says of itself and of its client. Without a
   journal no line is built.
3. **The allowlist.** A user agent, a network or a path of `exclude` is left alone.
   `/robots.txt` gets the text of `robots` — the factory `Disallow: /` while it is empty —
   when `serve_robots` is on.
4. **The streams.** A place among the `limits.max_concurrent_streams` answers that may be
   served at once. None free means no wait.
5. **The body.** Inside the limits the body of the request is read, up to
   `limits.max_body_read_kb`: always when a journal keeps the requests, otherwise only when
   a scenario matches against the body.
6. **The session.** Looked up by the address of the client, or by the address and the user
   agent (`session.key`); made at the first request. A session lives `session.ttl` after its
   last request, and over `session.max` the one seen longest ago is dropped.
7. **The route.** A track of the session first, then a scenario not walked yet
   ([the routing](#the-routing-of-a-request)). No route is the fallback.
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

## The routing of a request

`engine.Route` finds the scenario a request belongs to, by way of `engine.Look`, which touches
nothing — the [check](#the-check-of-the-protection) asks it the same way before a request is
sent.

```mermaid
flowchart TD
    start["A request of a session"] --> tracks{"A track the session already walks —<br>the most recently used first —<br>has a route that takes the request?"}
    tracks -->|yes| step["Step on that track"]
    tracks -->|no| fresh{"A scenario the session does not walk —<br>the first by priority and name —<br>has a route that takes the request?"}
    fresh -->|yes| open["A track is opened, with the seed Seed(session, scenario)"]
    open --> step
    fresh -->|no| fallback["No route: the fallback answers"]
    step --> carry["A route puts the track on the state it leads to,<br>a track stepped without one goes on from where it stands"]
    carry --> transition["carry: the first transition of that state<br>whose when is absent or takes the request carries it on"]
    transition --> visit["The state that answers counts the visit:<br>the seed of the response is Seed(track, state, visit)"]
```

Inside a scenario the first route in order wins, so a scenario names its specific paths before
its general prefixes. The scenarios stand by priority, the highest first, and by identifier
among equals. The step is taken under the lock of its track: requests that reach one track at
once take their steps one after another, and each response is built from the step its own
request took.

## A session

```mermaid
stateDiagram-v2
    [*] --> made: GetOrCreate at the first request, with the seed Seed(run, key)
    made --> seen: seen(now)
    seen --> seen: a request — seen(now), the lifetime starts again
    seen --> counted: Answered counts the bytes, the tokens and the hold into the session
    counted --> seen
    seen --> expired: Store.sweep every minute — now minus the last seeing is over session.ttl
    seen --> evicted: GetOrCreate over session.max removes the session last seen earliest
    expired --> [*]
    evicted --> [*]
```

A session is told apart by the address of the client, or by the address with the user agent
(`session.key`). Everything of it derives from its own seed, `engine.Seed` of the seed of the
run and the key. It keeps a track for each scenario it walks. The store holds the sessions in
memory and counts them: the sessions made, the sessions removed after their lifetime passed
and the sessions removed to make room — `succubus_sessions_total`,
`succubus_sessions_expired_total` and `succubus_sessions_evicted_total`.

## A stream over WebSocket

```mermaid
sequenceDiagram
    participant handler as Handler.stream
    participant websocket as coder/websocket
    participant tarpit as tarpit
    participant message as set.message
    participant limits as set.limits
    participant metrics as metrics.Metrics

    handler->>websocket: Accept(w, r)
    alt the handshake is not taken
        handler->>metrics: Fallback()
        handler->>handler: the journal keeps it as a fallback with the reason no_upgrade
        handler->>handler: the fast answer
    else the handshake is taken
        handler->>tarpit: ServeWebSocket(ctx of max_hold, conn, stream, delay_scale, rng)
        loop until the client leaves or max_hold passes
            tarpit->>tarpit: Delay before the message
            tarpit->>message: Next(index)
            message->>message: the seed of the message is Seed(track, state, ws, number)
            alt an inline body
                message->>message: renderer.Render
            else a generated document
                message->>limits: body(ctx, bound)
                message->>message: generator.Generate
            end
            message-->>tarpit: the message and what releases its memory
            tarpit->>tarpit: write the message, then discard what the client sends back
        end
        tarpit-->>handler: Served: the bytes, the time held, whether the client left
        handler->>metrics: Connected(Connection)
        handler->>handler: the journal keeps one line for the connection
    end
```

A state with the block `websocket` leaves the pipeline after the step. A request that does not
switch to WebSocket gets the fallback at once, counted as one and journaled with the reason
`no_upgrade`. One that does gets the handshake, and then the messages of the cycle of the state
with a pause before each, until the client leaves or `limits.max_hold` passes — then the server
closes the connection itself. Every message is made as the answer of stage 9 is, from the seed
of its own number. A document of a message takes the memory of the budget for the time of that
message alone. What the client sends back is read and kept nowhere. The place among the streams
is held for the whole connection, and the count and the journal take the connection as one
answer of the state. A message that could not be made ends the stream, and the line of the
connection names the cause: `budget` or `build`.

An answer carries the headers its state names and the type of its content. An answer in
HTML also carries a policy of content that lets a script of the page's own origin alone run
— unless the state says `reflect: raw`: such an answer repeats the payload as the client
sent it and carries no policy. No header of the tarpit names it, and none stands on an
answer because the tarpit wants it: a state that stands for a service which sets a header of
its own names it among `headers`.

## The standing set and its changes

The set of a run is the directory `--scenarios` names — `scenarios` of the working directory
when the command line names none — and a directory without a labyrinth is an error: a run does
not start on an empty set, and the error names the two ways to one. `--demo` stands on the
eight samples embedded in the binary instead, for a demo and a test alone and never for the
field. The two are named one at a time. The load of the demo takes the sample that reflects
raw as it is — the key of the raw reflection stands for the run — and the first lines of the
log say that the demo set stands. The image of the container carries no labyrinth on its disk.

A run answers from a standing set: the configuration with the scenarios loaded and validated
under it, held as one value that a request reads once. `SIGHUP` loads both again — what
loads takes the place of the standing set, and what does not leaves it, with the error in
the log and a count in `succubus_config_reload_total`. A `POST` on `/reload` of the listener
of the management is the same reload — what the command `reload` sends — under one lock with
the signal: two reloads never run at once, and the answer of the run names the count or the
error. An answer in flight goes on from the set it started with. `SIGINT` and `SIGTERM` stop
the run, letting the answers in flight end. A connection over WebSocket is not waited for: it
ends with the run, and its line is not written.

```mermaid
sequenceDiagram
    participant trigger as SIGHUP, POST /reload or succubus reload
    participant watch as app.watchSignals
    participant mgmt as The listener of the management
    participant reloader as app.reloader
    participant load as app.Load
    participant handler as server.Handler
    participant metrics as metrics.Metrics

    alt a SIGHUP
        trigger->>watch: the signal
        watch->>reloader: reload()
    else a POST on /reload
        trigger->>mgmt: POST /reload
        mgmt->>reloader: reloadNow()
    end
    reloader->>reloader: running.Lock, one reload at a time
    reloader->>load: Load(opts)
    load->>load: the configuration, the set under its limits, the lists of words
    alt what loads holds
        reloader->>handler: Reload(cfg, scenarios)
        handler->>handler: newSet, then set.Store: the whole new set
        handler->>metrics: Reloaded without an error, and Loaded with the depths
        reloader->>reloader: the log says reloaded, with the count of scenarios
        reloader-->>trigger: the count of scenarios
    else what does not load
        reloader->>reloader: the log says the standing set stays, with the error
        reloader->>metrics: Reloaded with the error
        reloader-->>trigger: the error
    end
```

The reload puts a whole new set in the place of the old one — the engine with its scenarios,
the limits, whom to trust and whom to leave alone, the texts of the pages, the scale of the
pauses. The limits belong to the set: a reload makes them anew, and the answers in flight keep
the places and the memory they took in the set they started with. The addresses of the two
listeners are the ones the run started with.

`succubus reload` is that reload without a signal, for where there is no shell to signal the
process — a container, a pod. It takes the address of the listener of the management from
`--management`, else from the configuration of `--config`, sends the `POST` and prints the
answer of the run: the count, or — as the error of the command — what left the standing set in
place. The command loads no scenario: the run loads the files it already stands on.

The two addresses of the listeners are the ones the run started with: a changed `listen` or
`management.listen` needs a restart. So is the file of the journal: a changed
`log.requests_file` needs a restart too.

A stop:

```mermaid
sequenceDiagram
    participant os as SIGINT or SIGTERM
    participant watch as app.watchSignals
    participant serve as app.Serve
    participant server as server.Serve
    participant http as The two listeners of net/http
    participant journalfile as journalfile

    os->>watch: the signal
    watch->>watch: the log says stopping, with the signal
    watch->>serve: stop, the context ends
    serve->>server: the context is done
    server->>http: Shutdown, thirty seconds at most
    http->>http: the listeners close and the answers in flight end
    server-->>serve: the listeners and the watchers are over
    serve->>journalfile: Close, by the composition root
```

## Determinism

Everything a response is made of comes from one number, derived in a chain:

```mermaid
flowchart LR
    run["The seed of the run<br>the configuration, or drawn at the start when it is zero"]
    session["The seed of a session<br>Seed(run, key)"]
    track["The seed of a track<br>Seed(session, scenario)"]
    response["The seed of a response<br>Seed(track, state, visit)"]
    delays["The stream of the pauses<br>Seed(response, delays)"]
    message["The seed of a message of a stream<br>Seed(track, state, ws, number)"]
    names["The seed of the names of a labyrinth<br>Seed(run, site, scenario)"]

    run --> session
    session --> track
    track --> response
    response --> delays
    track --> message
    run --> names
```

`engine.Seed` is one function: the FNV-1a hash of the standard library over the seed before and
the names that tell things apart, each written with its length — so that no two chains of names
read the same. The seed of the run is the one the configuration gives, the flag `--seed`, or a
number drawn at the start; then the seed of a session from it and the key of the session, then
the seed of a track from it and the identifier of the scenario, then the seed of a response from
it, the identifier of the state and the number of the visit. The seed of a message of a stream
comes from the seed of the track, the identifier of the state, the name `ws` and the number of
the message since the connection began.

The generator of random numbers of a response is made for that response alone —
`generator.NewRNG` — keyed by its seed, and shares nothing with another goroutine. The pauses
of an answer come from a stream of their own, derived from the same seed with the name
`delays`.

Beside that chain stands the seed of the names of a labyrinth: the seed of the run and the
identifier of the labyrinth, with no session, state or visit in it. A name under `{{site.…}}`
derives from it and from the name itself, so it keeps one value in every answer of the
labyrinth. Under `{{fake.…}}` every answer draws anew.

An invented host stands under a domain of `domains` — the ones the operator set, as the
domain of their own site — and, while none is set, under a top-level domain that is not
delegated in the public root: `internal` or `corp`. The label before the domain is drawn
from the seed of the response.

The words the invented values are made of — a name, a login, the label of a host, a password
— are built by the generator, each as a word of its kind is spelled. No list of words stands
in the repository or in the binary. A vocabulary — the English words, the given names, the
surnames — is a few small tables of what its words hold at each place of a word: the
consonants before the first group of vowels, the groups of vowels, the consonants between two
groups and after the last one, and how many groups a word holds. The tables are counts
measured once over a public list, named where they stand. The same seed builds the same word.

A deployment may take real words instead: `succubus language install` reads the lists from
their public sources — the 12dicts lists of Alan Beale, in the public domain, and random-name
under the license of MIT — makes three files of them and sets them beside the binary with the
license and a notice. The bytes of each file are pinned in the binary: a list that stands
beside the binary must be the one the installation writes, and one that is not fails the load.
The lists are read at the start and at every reload — `app.Load` reads them each time — and
each vocabulary draws from its list where one stands and builds its words where none does.

A generated document is drawn from the seed of its answer, and what one labyrinth keeps the
same in every answer is drawn from the seed of its names: the company its log names in its
packages, the family of that log — its threads, its loggers and its limit of retries — and
its domain in the addresses of its users. The log comes in parts, an answer of a visit: a
part holds the lines of an hour, a labyrinth keeps a day of them, and the window of a part
ends where the next one opens — the newest ends with the hour that runs. A listing of
settings, a dump of a file of environment as the environment of an application, names a
setting once and grows by its diversity: a section per service of the organization, the
levels of its loggers, and feature flags without end.

So the same request, on the same seed and with the track in the same state, gets the same
answer in the same bytes — and the next visit of the same state gets another document,
because its number is part of the seed.

## The limits

What a scenario may ask for and what a run spends on its attackers is the operator's — the
keys are in [the configuration](configuration.md). The times the operator does not set are
fixed in the code:

| Fixed | Where it stands |
|---|---|
| The headers of a request | Sixteen kilobytes — `server.maxHeaderBytes` |
| The headers of a request in time | Ten seconds to arrive, and an idle connection is closed after two minutes — `server.readHeaderTimeout`, `server.idleTimeout` |
| A stop of the run | Thirty seconds for the answers in flight; a connection over WebSocket ends with the run — `app.shutdownFor` |
| The sessions are swept | Every minute — `app.sweepEvery` |

The memory under the generated bodies is taken before a body is made and given back when the
answer ended:

```mermaid
sequenceDiagram
    participant hold as Handler.hold
    participant build as set.build
    participant document as set.document
    participant limits as set.limits
    participant semaphore as semaphore.Weighted
    participant generator as generator
    participant metrics as metrics.Metrics

    hold->>build: build(r, req, ip, step, now)
    build->>document: document(ctx, request), for a generated document
    document->>document: bound, what the document may take at most
    document->>limits: body(ctx, bound)
    alt budget_wait is zero
        limits->>semaphore: TryAcquire(bound)
    else a wait
        limits->>semaphore: Acquire for budget_wait at most
    end
    alt no memory in time
        semaphore-->>document: not acquired
        document-->>hold: errNoBudget
        hold->>metrics: Rejected(budget)
        hold->>hold: the fast answer
    else the memory is taken
        document->>metrics: SetAside(bound)
        document->>generator: Generate(buf, request)
        document-->>build: the body and what releases it
        build-->>hold: the response and release
        hold->>hold: release when the answer ended
        document->>metrics: Released(bound)
    end
```

There is no limit on the time a write takes beyond the one of the answer: a slow client is
held, not cut off before its time.

## The listener of the management

A second listener serves four paths and nothing else — `/healthz`, `/metrics`,
`/stats.json` and `/reload` — on `management.listen`, the loopback by default. It is made by
`server.newManagement`: a mux of the standard library, where every other path is not found. It
holds the addresses of the clients. It is not opened to the world. The journal takes none of
its requests. `/metrics` counts the answers of the doubles in `succubus_tripwire_requests_total`,
by scenario.

| Path | What it gives |
|---|---|
| `/healthz` | `ok`, any method |
| `/metrics` | The exposition of Prometheus — `metrics.Metrics.Handler` |
| `/stats.json` | The report of the run as JSON — `metrics.Report` of `Handler.report` |
| `POST /reload` | The reload of the standing set |

`/reload` takes a `POST` alone: another method is refused by the router itself, with `405`
and the one method the path takes. It asks the run to load the configuration and the
scenarios again, as a `SIGHUP` does, and answers in JSON: what loaded, `200` with
`{"reloaded":true,"scenarios":N}`; what did not, `500` with `{"error":"…"}` and the standing
set in place. It names no file and takes none: the run loads the ones it already stands on.

## The journal of the requests

The journal is the one honest source of who asked what and when: a field trial counts from
it, and an attack on a double of a real service is read in it. It is written only when the
operator names a file in `log.requests_file`. Without one `Handler.begin` answers nothing and
no line is built.

```mermaid
sequenceDiagram
    participant handler as server.Handler
    participant entry as journal.Entry
    participant journal as journal.Journal
    participant file as journalfile.File

    handler->>entry: begin(r): the request as it came, and the address of the client
    handler->>entry: read(r): the body as it was read
    handler->>entry: extracted(guard, req): the payload as the rule that matched extracts it
    handler->>entry: cameTo(outcome, reason)
    handler->>entry: answered(step), or streamed(step): status, bytes, tokens, hold, aborted
    handler->>entry: end(e): duration_ms
    handler->>journal: Record(entry)
    journal->>file: one line of JSON, appended
```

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

Three lines as they stand in the file — an answer of a labyrinth, a connection over WebSocket
that the client left, and a request that reached a stream without the handshake:

```json
{"at":"2026-12-20T10:03:12.481Z","method":"GET","path":"/api/v1/users","query":"filter=1%27%20UNION","http_version":"HTTP/1.1","host":"legacy.example.internal","ip":"203.0.113.7","remote_addr":"127.0.0.1:40000","client_port":40000,"headers":[["Accept","*/*"],["User-Agent","curl/8.18.0"],["Cookie","session=6d1f0c8e"]],"body":"","body_read":0,"body_length":0,"payload":"1' UNION","session":"203.0.113.7\u0000curl/8.18.0","scenario":"api-sqli-maze","state":"s1_syntax_error","depth":1,"outcome":"answer","reason":"","status":500,"bytes":412,"tokens_estimated":136,"hold_ms":2311,"aborted":false,"tripwire":false,"duration_ms":2312}
{"at":"2026-12-20T09:45:06.870267832Z","method":"GET","path":"/ws/notifications","query":"","http_version":"HTTP/1.1","host":"127.0.0.1:18080","ip":"127.0.0.1","remote_addr":"127.0.0.1:40948","client_port":40948,"headers":[["Accept","*/*"],["Connection","Upgrade"],["Sec-Websocket-Key","UWZCXrLpL/XeR6ZEE1SDzg=="],["Sec-Websocket-Version","13"],["Upgrade","websocket"],["User-Agent","curl/8.18.0"]],"body":"","body_read":0,"body_length":0,"payload":"notifications","session":"127.0.0.1\u0000curl/8.18.0","scenario":"ws-chat","state":"ws_stream","depth":1,"outcome":"answer","reason":"","status":101,"bytes":16959,"tokens_estimated":6743,"hold_ms":3001,"aborted":true,"tripwire":false,"duration_ms":3001}
{"at":"2026-12-20T09:45:09.880858651Z","method":"GET","path":"/ws/notifications","query":"","http_version":"HTTP/1.1","host":"127.0.0.1:18080","ip":"127.0.0.1","remote_addr":"127.0.0.1:40952","client_port":40952,"headers":[["Accept","*/*"],["User-Agent","curl/8.18.0"]],"body":"","body_read":0,"body_length":0,"payload":"notifications","session":"127.0.0.1\u0000curl/8.18.0","scenario":"","state":"","depth":0,"outcome":"fallback","reason":"no_upgrade","status":404,"bytes":162,"tokens_estimated":0,"hold_ms":0,"aborted":false,"tripwire":false,"duration_ms":0}
```

The file is created with the rights `0600` and opened for appending: a new run goes on where
the last one ended. It is the only file the run writes, and the listener of the management
writes none of it. A write that fails is said in the log once, and said no more until a
write succeeds; the answer to the client never waits on it.

The file keeps in the clear everything a client sent — the values of `Cookie` and
`Authorization` among them. How long it is kept and who may read it are the operator's
decision. There is no rotation and no compression of the file.

## The metrics and the two reports

```mermaid
flowchart LR
    pipeline["What the pipeline counts:<br>Fallback, Excluded, Rejected, Entered and Left,<br>SetAside and Released, Observe, Connected"]
    load["What a load counts:<br>Reloaded, Loaded"]
    metrics["metrics.Metrics:<br>the tallies by scenario, state and sort"]
    store["engine.Store:<br>the counts of the sessions"]
    collect["Collect, at every scrape"]
    report["Report(now, sessions)"]
    exposition["/metrics for Prometheus"]
    stats["/stats.json"]
    dashboard["The dashboard on the terminal"]

    pipeline --> metrics
    load --> metrics
    metrics --> collect
    collect --> exposition
    metrics --> report
    store --> report
    report --> stats
    report --> dashboard
```

The pipeline counts into one registry of the run as it answers. Nothing is written per
request but the journal. The registry gives two reports: the exposition of Prometheus, made
at every scrape by `Metrics.Collect`, and the document of the statistics, made at every call
by `Metrics.Report` from the tallies and the counts of the store — the listener of the
management gives it at `/stats.json` and the dashboard draws it. Every metric, with its labels
and what it counts: [monitoring](monitoring.md).

## The check of the protection

`succubus check` asks the site as an attacker does and reads whether the protection holds as it
stands. It stands on `walk`: the walk of every labyrinth by what the answers teach, with a
mirror of the engine — `engine.WouldStep` and `engine.Look` touch nothing and say which state
would answer before a request is sent.

```mermaid
sequenceDiagram
    participant cli as cmd/succubus check
    participant check as app.Check
    participant run as checker.run
    participant walk as walk
    participant site as The site through the proxy
    participant mgmt as The listener of the management

    cli->>check: Check(ctx, opts)
    check->>check: siteOf the target, readConfig, Load when a set is named
    check->>check: the hold to wait for, max_hold by delay_scale and budget_wait
    check->>run: run()
    run->>site: C1, the site answers
    run->>walk: C12, the walk of every labyrinth
    walk->>site: asks as an attacker does, by what the answers teach
    walk-->>run: the trails, their steps kept for C2 and C3
    run->>cli: the line of a labyrinth, to the standard error, as its walk ends
    run->>site: C2 the answers as promised and C3 the bodies whole, from the steps
    run->>site: C4 the stream over WebSocket, C5 the longest pause, C7 the agents to leave alone
    run->>site: C6, a request that names the proxy
    run->>mgmt: C6 the address of the client in /stats.json, C8 the depth reached
    run->>site: C9, the path of a double
    run->>mgmt: C9 the counter of the double in /metrics, C10 the metrics exposed
    run->>run: C11 the listener closed, C13 the warnings of realism, from the configuration
    check-->>cli: the lines as the checks ran — C1, C12, C2 to C11, C13
    cli->>cli: app.Failed ends the binary with 1 when a line fails
```

The user agent of the check carries a moment, so its sessions are told from the sessions of any
other check. The checks that need a set are skipped without one. The checks that read the
listener of the management are skipped where it cannot be asked. The line of each labyrinth is
said as its walk ends, for a walk may take minutes. The table of the lines stands at the end,
as the checks ran — C1, C12, C2 to C11, C13. What each line means and how
it is mended: [troubleshooting](troubleshooting.md).

## The setup with the agent of the operator

```mermaid
sequenceDiagram
    participant operator as The operator
    participant agent as The agent of the operator
    participant files as scenarios/, config.yaml, the recipes
    participant binary as The binary on the same machine

    operator->>agent: succubus prompt protect, or the skill
    loop until no line of the check fails
        agent->>operator: the questionnaires, with their options
        operator-->>agent: the answers
        agent->>files: the labyrinths, the configuration, the recipe of the proxy, the recipe of the monitoring
        agent->>binary: succubus validate
        binary-->>agent: the errors and the warnings
        agent->>binary: succubus serve, then succubus check
        binary-->>agent: the lines C1 to C13, each with its fix
    end
    agent-->>operator: the files and the lines of the last check
```

The binary carries no agent: the instruction `succubus prompt protect` prints — or the skill,
the same text — names the loop, the questionnaires, the rules of writing a labyrinth and the
commands of the check. The agent invents nothing the operator did not answer. The whole path:
[the guide](guide.md#with-an-agent). What stays the operator's: [working with an
agent](agents.md).

## The commands of an author

Six commands of the same binary serve the one who writes scenarios. None opens a connection and
none touches a process. Each writes only the files the operator names — or the standard output
— and never over an existing file: what is written takes its place whole, under a name of its
own first. `new`, `install` and `chain` check a scenario the way `validate` does, under the
limits of the configuration of the working directory, and write nothing that does not load.
`double` writes a draft that does not load until a network of the user fills its slots.

```mermaid
flowchart LR
    skeleton["A skeleton of templates/"] -->|new| scenario["A scenario file"]
    copy["A local copy of the CVE List"] -->|cve| records["The records and the skeletons for them"]
    records -->|prompt cve| instruction["An instruction for a model"]
    prompts["prompts/, embedded"] -->|prompt| instruction
    capture["A capture in HTTP Archive"] -->|double| draft["The draft of a double, and its instruction"]
    scenario -->|install| set["The directory of scenarios"]
    set -->|chain| ring["The ring closed over the copies"]
    draft -->|audit, against the capture| findings["The values of the capture that stand in the labyrinth"]
    set -->|routes| recipe["The recipe of a proxy"]
    configuration["config.yaml and the set"] -->|validate| verdict["The errors and the warnings"]
    sources["The public sources of the words"] -->|language install| lists["The three lists beside the binary"]
```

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
- **`prompt`** prints an instruction. The text stands in `prompts/`, embedded. A place of the
  instruction — a name in double braces that the format does not know — takes the part a
  command gives, or the file of a part the instructions share, and the instruction is
  refused while one of its places stands unfilled. The places of the format stay: the network
  that reads the instruction writes them into the labyrinth. `new-labyrinth` carries a
  skeleton with its slots unfilled. `cve` carries a record of a local copy of the CVE List —
  what it says, its product, its weaknesses and its links — and the skeleton of the first of
  its weaknesses that the table of the classes names, or stands without one. The instruction
  names no model and carries no key: the network is the user's own and stands outside the
  binary. The instruction `double` stands on a capture, and the command `double` writes it:
  `prompt double` is refused.
- **`install`** checks a file as a member of the set of the directory — the identifier taken
  by another file, a path another scenario routes — and copies it there when the set loads.
  It then names the next action: a server that runs takes the set on a reload — by the
  command `reload` or by a `SIGHUP`.
- **`cve`** picks records of a local copy of the CVE List — the directory the operator names,
  read whole on each run, for the command keeps no index — by a day of publication, by the
  catalog of known exploited vulnerabilities of CISA, by a product or a vendor and by a
  weakness, and names for each the skeletons that imitate its weaknesses, as the table of the
  classes in `templates/cwe.yaml` says. A record its authority rejected is left out, and so is
  one that does not read — of the latter the command says under the table how many the copy
  holds and names the first. Under the table the command prints the designation and the license
  the CVE List asks a copy to carry. The binary fetches neither the records nor the catalog.
- **`double`** writes the draft of a double from a capture. The capture is read as the format
  HTTP Archive says — version 1.1 or 1.2, as any tool writes it, the byte-order mark passed
  over, an entry that got no answer left out — and one host of it is doubled: the one named
  with `--host`, else the one the
  capture asks the most. A route is a method and a path. A path whose segment carries a digit
  is taken for the value of a parameter and becomes a regular expression. The values of a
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

Every command of the binary, and what it reads, writes and opens:

| Command | Package | Reads | Writes | A connection |
|---|---|---|---|---|
| `serve` | `app`, `server` | The configuration, the set, the lists of words | The journal, when one is named | The two listeners |
| `reload` | `app` | The configuration, for the address | — | One: `POST /reload` to the listener of the management |
| `check` | `app`, `walk` | The configuration, the set | — | To the site through the proxy, and to the listener of the management |
| `validate` | `app`, `scenario` | The configuration, the set | — | None |
| `routes` | `proxy`, `scenario` | The configuration, the set | The standard output | None |
| `audit` | `double` | A labyrinth and a capture | The standard output | None |
| `double` | `double` | A capture | The draft and the instruction, the files named | None |
| `prompt` | `prompt`, `prompts`, `cve` | The instructions embedded; with `--cve`, a local copy of the CVE List | The standard output | None |
| `cve` | `cve` | A local copy of the CVE List | The standard output | None |
| `new` | `skeleton`, `templates` | A skeleton; the configuration of the working directory, for the limits | A scenario file | None |
| `install` | `app`, `scenario` | A scenario, the directory, the configuration of the working directory | The copy in the directory | None |
| `chain` | `skeleton`, `scenario` | The scenarios, the configuration of the working directory | The copies | None |
| `language` | `language` | The public sources of the lists | Three files beside the binary | One: the sources of the lists |
| `version` | — | The build | The standard output | None |
| `completion` | `cobra` | — | The script of the shell | None |

## What the binary never does

- A run opens no connection: no request goes out, to a model or anywhere else — the network
  calls of a run are its two listeners. Three commands make requests of their own, and to the
  addresses of the operator or to two public sources, nowhere else: `reload` posts once to the
  listener of the management of a run of the same binary, at the address the operator names or
  the configuration carries; `check` walks the tarpit at the address `--target` names — through
  a proxy, when one stands there — and reads the reports of the listener of the management;
  `language install` reads the public sources of the lists of words. No command speaks to a
  model.
- A run writes one file, the journal of the requests, and only when the operator names it.
  It keeps everything else in memory. The commands of an author write the files the operator
  names — what `new` and `chain` make, the copy of `install`, the draft and the instruction of
  `double` — and nothing over what stands.
- It executes nothing of what a client sends. The payload is a string in a template, cut and
  escaped for the type of the content — repeated as it came where a state says
  `reflect: raw`: a labyrinth that carries such a state is left out of the set while
  `raw_reflection` is off and loads with a warning when it is on. The templates are a search
  and replace, not `text/template`. In the journal it is a value in a line of JSON.
- It fetches no record of the CVE List and no catalog of exploited vulnerabilities: `cve` and
  `prompt cve` read the copy the operator holds, and the binary ships neither.
- A double holds no value of the service it doubles: `double` takes the shape alone from the
  capture — what stays is the surface — and the values stay in the capture.
- It keeps no secret. Everything it shows — keys, tokens, hashes, addresses, names — is
  made from the seed, and nothing it shows marks itself as made up: a value that does gives
  the trap away.

## What enters the binary

The package `github.com/neurophant/succubus` and, beside the standard library:

| Package | License | For |
|---|---|---|
| `github.com/spf13/cobra` | Apache-2.0 | The commands of the command line |
| `go.yaml.in/yaml/v3` | MIT | The scenarios and the configuration |
| `github.com/prometheus/client_golang` | Apache-2.0 | The registry and the report to Prometheus |
| `golang.org/x/sync` | BSD-3-Clause | The group of the listeners and the weighted semaphore of the budget |
| `github.com/coder/websocket` | ISC | The handshake of WebSocket and the frames of a stream |

The whole list, test-only imports included, stands in
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md), made by `make licenses`.
