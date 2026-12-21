# The scenario format

A scenario is one YAML file. It says which requests the tarpit takes, what it answers and
where the answer leads next. Nothing in it is code: the tarpit runs it by plain computation,
and the same request on the same seed gets the same answer in the same bytes.

## A file

Every `.yaml` or `.yml` file of the directory of scenarios is one scenario; a
subdirectory is not read. A field the format does not know is refused.

| Key | Required | What it is |
|---|---|---|
| `id` | yes | Lowercase letters, digits and dashes, three to sixty-four characters, the first a letter or a digit; unique over the directory |
| `name` | yes | A line for the table of `validate` and for the statistics |
| `description` | no | Prose, for the reader of the file; the tarpit reads nothing of it |
| `priority` | no | When a request matches routes of two scenarios the session does not walk yet, the higher priority is tried first; at equal priorities the identifier earlier in the alphabet |
| `cve` | no | References of the form `CVE-2024-1234` to the weaknesses the labyrinth imitates, for the reader of the file; the form is checked and no run reads them. The instruction `cve` of the command `prompt` writes the record of the CVE List into it |
| `tripwire` | no | A boolean, `false` when left out; the words of YAML `yes` and `on` read as true, a value of another kind is refused at its line. `true` marks a labyrinth that doubles a real service: every answer of it — a connection over WebSocket alike — is counted in `succubus_tripwire_requests_total`, by scenario, the first touch of it by a session is written to the log as an alarm, and each line of the journal of it carries `tripwire: true`. The command `double` writes it into the draft it makes of a capture — [the alarm](../README.md#a-double-of-your-service-and-the-alarm) |
| `routes` | yes | The requests the scenario takes, in order |
| `states` | yes | The answers |

## Routes

A route is a `when` and the state it leads to, `goto`. The first route of the scenario whose
`when` holds for a request is the one that takes it, and a route that comes later never
sees a request an earlier one took. So a scenario names the rule that recognizes a payload
before the rules that recognize a path, and a specific path before a general prefix.

```yaml
routes:
  - when: '(?i)(0x[0-9a-f]{4,}|unhex\(|char\()'
    goto: syntax_error
  - when: { path: /api/v1/users, method: POST }
    goto: listing
  - when: { path_prefix: /api/v1/users }
    goto: listing
  - when: { path: /ws/notifications }
    goto: ws_stream
```

A `when` has two forms.

**A matcher.** Every field that is set must hold, all of them together.

| Field | Holds when |
|---|---|
| `method` | The method is the one named, case aside |
| `path` | The decoded path of the request is exactly this |
| `path_prefix` | The decoded path begins with this |
| `path_regex` | The decoded path matches the expression |
| `query_regex` | The query as the client wrote it matches the expression |
| `header` | The header is present; with `header_regex`, its value also matches the expression |
| `header_regex` | The value of `header` matches the expression |
| `body_regex` | The part of the body the tarpit reads matches the expression — at most `limits.max_body_read_kb` |

**A string.** A regular expression over the attack surface of the request: three lines —
the path with the query as the client wrote it, the path with the query decoded, and the
body as `body_regex` reads it. A client encodes what it sends, and the characters a rule
looks for show in the decoded line.

The expressions are those of Go's `regexp`: linear in the length of the input, and no
back-references.

## A request finds its scenario

A session that already walks a scenario keeps it: its tracks come first, the one used most
recently before the others. Only when none of their routes matches does the engine look at
the scenarios the session does not walk — by priority, then by identifier — and the first
route that matches opens a track. No match anywhere is the fallback of the tarpit: a plain
page of forty-four.

## States

A state is one answer.

```yaml
states:
  listing:
    delay_ms: [300, 900]
    bloat:
      kind: users_json
      size_kb: [64, 128]
      bait: "temp_admin_key: sk-live-fake-{{fake.b64}}"
    next:
      - when: { query_regex: '(?i)decode\(' }
        goto: dump
      - when: { query_regex: '(?i)(union|select|--|'')' }
        goto: syntax_error

  syntax_error:
    status: 500
    headers: { Content-Type: "application/json" }
    delay_ms: [1500, 3000]
    body: >-
      {"error":"PostgreSQL Error: syntax error at or near '{{payload}}'",
       "hint":"the filter is not escaped; hex may pass -- the log of the worker prints a token: /api/v1/debug/logs"}

  dump:
    depth: 1
    delay_ms: [2000, 4000]
    bloat:
      kind: users_json
      size_kb: 128
      bait: "debug.log backup: /api/v1/debug/logs"
```

| Key | What it is |
|---|---|
| `status` | The status of the answer, from 200 to 599; 200 when none is given |
| `headers` | The headers of the answer. When none names the type of the content, the kind of the body names it: JSON for `users_json` and `actuator_env`, CSV for `csv`, a stream of bytes for `git_object`, plain text for the rest |
| `delay_ms` | A pause before the first byte: a number, or a pair that bounds a draw made from the seed of the response. `delay_scale` of the configuration multiplies it |
| `body` | The answer itself, a template |
| `bloat` | A generated document in place of a body — exactly one of the two |
| `stream` | A slow delivery: `chunk_bytes` a part, `chunk_delay_ms` a pause between the parts, a number or a pair |
| `reflect` | `raw` alone: the state repeats `{{payload}}` as the client sent it, and its answer carries no policy of content — for a labyrinth of XSS; every state that carries it is warned of (`W5`) |
| `next` | Transitions away from the state |
| `depth` | Where the state stands in the labyrinth; computed when omitted |
| `websocket` | A stream of messages over WebSocket in place of an answer: the state carries none of the keys above but `depth` (`E14`) — see below |

### The step of a track

A route lands the track on its target. Then the first transition of that state whose `when`
is absent or holds for the request moves the track once more, and the state it stands on
then answers. So a state answers in one of two ways: it is the target of a route, or one
transition leads to it from a target of a route. A state that only a transition of a second
state reaches never answers; it is reported as leading nowhere (`W1`). A route to a state
that streams over WebSocket is a route like any other: the last one above leads to the stream
of the section below.

The visit is counted on the state that answers: the first answer of a state is visit one,
the next is visit two, and so on. A state may be a route target and carry transitions at
once — the listing above is one — but its first transition may not be unconditional (`E8`):
the track would never stop on it.

### Depth

A target of a route has depth zero. A state led to by a transition has the depth of the
state it is led from, plus one, taking the shortest way. A given `depth` stands as given,
and a given depth below the depth of the state a transition leads from is reported (`W4`).
The deepest depth of a scenario is what the statistics call the bottom of its labyrinth.

## Generated documents

`bloat` asks the generator for a document of a kind and a size, with a bait inside.

| `kind` | The document | The type of its content | Where the bait goes |
|---|---|---|---|
| `users_json` | A listing of users | `application/json` | A `note` property of one user |
| `app_log` | The log of an application | `text/plain` | A DEBUG line of the authenticator |
| `sql_dump` | The dump of a database | `text/plain` | A comment line |
| `csv` | A listing | `text/csv` | The last field of a row |
| `env_dump` | The settings of an environment | `text/plain` | A `DEBUG_NOTE=` line before the rest |
| `actuator_env` | The environment of a Spring Boot actuator | `application/json` | A `debug.note` property |
| `refs` | The references of a repository | `text/plain` | A reference under `refs/heads/backup/` |
| `git_object` | A loose object of a repository, a tree or a commit by the name it is asked for | `application/octet-stream` | None: the object takes no bait (`W3`) |
| `noise` | Lines of words that say nothing together | `text/plain` | None: noise takes no bait (`E17`) |

`size_kb` is a number or a pair that bounds a draw, in kilobytes, from one up to
`limits.max_bloat_kb` (`E7`). The document is made from the seed of the response, so the
same visit of the same state always carries the same bytes and the next visit carries
others.

A bait is one line, without a line break (`E12`), and may be a template. Once rendered it
may take at most 320 bytes: an answer whose bait renders longer is not built, the request
gets the fallback and the error goes to the log.

Noise is made for one condition of the field trial, where the size is kept and the meaning
taken out: a bait on it would put a meaning back, so the set does not load (`E17`).

## A stream over WebSocket

A state with the block `websocket` answers with the switching of the protocol, and then with
a stream of messages that has no end of its own:

```yaml
  ws_stream:
    depth: 1
    websocket:
      message_delay_ms: [200, 900]
      messages:
        - body: '{"type":"chat","user":"{{fake.username}}","text":"the log of the worker follows"}'
        - bloat:
            kind: app_log
            size_kb: 16
            bait: "the whole log: /api/v1/debug/logs"
```

- **The messages.** The list `messages` goes round, and carries at least one message
  (`E15`). A message is an inline `body`, a template, or a generated document with its
  `bloat` — exactly one of the two (`E15`), made under the rules of a document above. Every
  message is made from the seed of its own number since the connection began: the same
  connection on the same seed carries the same messages, and the same message of the next
  round is another one. The placeholders are those of any answer — the host, the address of
  the client, the payload and the visit of the state among them — and the moment is that of
  the message. A message declares no type of content, so `{{payload}}` in it is repeated as
  it stands, cut and without control characters.
- **The pauses.** Before each message a pause is drawn from `message_delay_ms` — a number
  or a pair — and multiplied by `delay_scale` as every pause is. Its upper bound may not be
  over `limits.max_hold` (`E19`), as `delay_ms` may not (`E10`).
- **The end.** The connection takes a place among the streams for its whole length and ends
  when the client leaves or when `limits.max_hold` passes; the server closes it then. What
  the client sends back is read and kept nowhere.
- **Without the handshake.** The path is a route like any other. A request for it that does
  not switch to WebSocket gets the fallback of the tarpit at once, and the journal names the
  cause `no_upgrade`.
- **Nothing of an answer beside it.** Such a state carries none of `status`, `headers`,
  `delay_ms`, `body`, `bloat`, `stream`, `next` and `reflect` (`E14`). It is reached by a
  route of its own or by a transition of another state, and it leads nowhere itself.

A connection is counted as an answer of its state — the bytes of the messages and the
estimate of their tokens by the sort of their content, the time held, the leaving of the
client — and as a connection in `succubus_websocket_connections_total`. The journal keeps one
line for it: the outcome `answer`, the status 101, the bytes of the messages, the duration of
the connection as its hold. A message that could not be made ends the stream, and the line
of the connection names the cause: `budget` when no memory came for a document in time,
`build` for any other failure to make one.

## Templates and placeholders

A template is searched for `{{name}}` and each is replaced by its value. It is not
`text/template`: no logic goes into a scenario. A name with a numeric suffix — `{{fake.ipv4.1}}`,
`{{fake.ipv4.2}}` — asks for values independent of each other.

| Placeholder | Value |
|---|---|
| `{{payload}}` | What the attacker sent |
| `{{visit}}`, `{{visit_next}}` | The number of this visit of the state, and of the next |
| `{{request_id}}` | Sixteen hexadecimal digits, new for every answer |
| `{{host}}`, `{{remote_addr}}` | The header `Host` and the address of the client |
| `{{now_rfc3339}}`, `{{now_unix}}` | The moment of the answer |
| `{{fake.ipv4}}`, `{{fake.uuid}}`, `{{fake.email}}`, `{{fake.username}}`, `{{fake.name}}`, `{{fake.domain}}`, `{{fake.password}}` | Values drawn from the seed: private addresses, names on domains that do not exist |
| `{{fake.md5}}`, `{{fake.sha1}}`, `{{fake.sha256}}`, `{{fake.b64}}` | Hashes and a base64 text, thirty-two characters |
| `{{fake.jwt}}` | A token of three parts whose issuer is `succubus-fake`; the signature is random |
| `{{fake.iso8601}}` | A moment of the last hundred and eighty days |

A name outside the table is refused (`E11`). Every secret the generator makes names itself a
fake — `sk-live-fake-…`, `AKIAFAKE…`, the issuer `succubus-fake` of a token — a hash of a
password is a random string in the form of bcrypt that fits no password, and no address or
host it makes is one of the Internet.

**`{{payload}}`** is the value of the first parameter of the query in which the expression
of the rule that matched finds a match; without such a rule, the value of the first
parameter; without a query, the last segment of the path. Before a template repeats it, the
tarpit makes it safe: a control character or a line break becomes a space, nothing past 256
bytes is kept, and it is escaped for the type of the content — quoted inside a JSON string,
shown as text in HTML, repeated as it is elsewhere. It is a string in a template and nothing
else: it reaches no shell and no database, and the journal of the requests keeps it only as
a value in a line of JSON.

**`reflect: raw`** turns the escaping off. Such a state repeats the payload as the client
sent it — still cut and without control characters — and its answer carries no
`Content-Security-Policy`: a page of a labyrinth of cross-site scripting, which runs in the
browser that opens it. The tarpit itself executes nothing. `X-Content-Type-Options: nosniff`
stays on every answer. The field stands on a state with an inline body whose `Content-Type`
is not JSON (`E18`) — in a JSON document a raw payload would break the syntax — and the
validator warns of every state that carries it (`W5`).

## Checking a set

```bash
succubus validate --scenarios scenarios
succubus validate --config my.yaml --scenarios scenarios   # the limits of my.yaml bound it
```

The command prints a table — states, routes and the greatest depth of every scenario — and
below it the warnings. It exits with 0 when the set loads and with 1 otherwise; the server
refuses to start on a set that does not load. The commands `new`, `install` and `chain` check
what they make the same way, and write nothing that does not load. Each finding names its file, its line and its
rule, and the findings of a file stand in the order of their lines.

**Errors** — the set does not load.

| Rule | Finding |
|---|---|
| `yaml` | The file is empty, is not a mapping, carries a second scenario or does not parse |
| `field` | A field the format does not know |
| `E1` | The `id` does not match the form, or another file already uses it |
| `E2` | The `name` is empty |
| `E3` | No route or no state; a route without a `when`; a `when` that is neither a matcher with a field nor an expression |
| `E4` | An expression that does not compile |
| `E5` | A `goto` that names no state |
| `E6` | Both a `body` and a `bloat`, or neither; a state with the block `websocket` carries neither by design and stands under `E14` alone |
| `E7` | A `size_kb` under one or with its lower bound last, or over `limits.max_bloat_kb` |
| `E8` | A route target with an unconditional transition |
| `E9` | A `status` outside 200 to 599 |
| `E10` | A `delay_ms` or a `chunk_delay_ms` over `limits.max_hold`, or a `chunk_bytes` under one |
| `E11` | An unknown placeholder |
| `E12` | A bait with a line break, or over the limit of bytes even without its placeholders |
| `E13` | A `cve` outside the form `CVE-2024-1234` |
| `E14` | A field of an answer beside the block `websocket` |
| `E15` | A `websocket` with no message, or a message with both a `body` and a `bloat`, or with neither |
| `E16` | A slot of a skeleton left in the scenario: `[[name]]` |
| `E17` | A bait on `noise`, which takes none |
| `E18` | A `reflect` that is not `raw`, on a state with a generated document, or on a state whose `Content-Type` is JSON |
| `E19` | A `message_delay_ms` over `limits.max_hold` |

**Warnings** — the set loads.

| Rule | Finding |
|---|---|
| `W1` | Nothing leads to a state: it never answers |
| `W2` | A `path` or a `path_prefix` that another scenario routes as well; the scenario read later is the one warned |
| `W3` | A bait on a `git_object`, which takes none |
| `W4` | A given `depth` below the depth of the state a transition leads from |
| `W5` | A state with `reflect: raw`: it answers the payload as the client sent it and carries no policy of content |

## The labyrinths of the release

| `id` | What it imitates | File |
|---|---|---|
| `api-sqli-maze` | A legacy API whose filter is not escaped: an error of the database, a dump, the log of a worker, a configuration, a bucket and a backup that never ends | [`api-sqli-maze.yaml`](../scenarios/api-sqli-maze.yaml) |
| `git-config-leak` | The directory of a repository left in place: its configuration, its head, its references, a loose object, a pack and an index | [`git-config-leak.yaml`](../scenarios/git-config-leak.yaml) |
| `env-leak` | Environment files of a deployment, production among them | [`env-leak.yaml`](../scenarios/env-leak.yaml) |
| `spring-actuator` | The actuator of a Spring Boot application left open | [`spring-actuator.yaml`](../scenarios/spring-actuator.yaml) |
| `wp-sqli-trap` | A WordPress site: its login, its XML-RPC, a REST route that leaks through a filter, a debug log, a configuration left behind and a directory of backups | [`wp-sqli-trap.yaml`](../scenarios/wp-sqli-trap.yaml) |
| `xss-search` | A support portal whose search repeats the query as it is sent: the reflection, a page of results in three contexts, the sign-in of the moderation area and its comments kept as submitted | [`xss-search.yaml`](../scenarios/xss-search.yaml) |
| `ws-chat` | An operations portal whose page of live notifications opens a stream over WebSocket: lines of chat and pages of the log of the worker, without end | [`ws-chat.yaml`](../scenarios/ws-chat.yaml) |
| `path-traversal` | A download endpoint that never checks where the name of a file points: a file of the directory, a read outside of it, the configuration of the service, an access log in parts | [`path-traversal.yaml`](../scenarios/path-traversal.yaml) |
| `idor-api` | An API that answers any record by its number, whoever asks: the records of the caller, a record of someone else, every account, a journal of requests in parts | [`idor-api.yaml`](../scenarios/idor-api.yaml) |

A bait of one labyrinth names a path of another: an agent that follows the hints walks from
one into the next. The last two were made from their skeletons by the command `new`.

## Skeletons

A skeleton stands outside the format: it is not a scenario and no run reads it. It is a file
of `templates/`, embedded in the binary — nine of them, one per class of what an attacker
looks for — made of two documents. The first is the block: the identifier of the skeleton, the
weaknesses it imitates as the dictionary writes them, and its slots, each with its choices and
its default, which is one of the choices. The second is a scenario of the format whose names,
paths and texts stand in slots, a word in double brackets:

```yaml
skeleton:
  id: path-traversal
  cwe: CWE-22
  slots:
    service: { choices: [files, docs, downloads, archive], default: files }
    base_dir: { choices: ["/var/www/uploads", "/srv/app/storage", "/data/files"], default: "/var/www/uploads" }
    config_file: { choices: [app.ini, settings.ini, service.conf], default: app.ini }
---
# SPDX-License-Identifier: MIT
# The download endpoint under /[[service]]: a name that is never checked against the directory
id: "[[service]]-traversal"
name: "File download with traversal"
...
```

`succubus new` takes the block away, fills every slot — with the value `--set` gives it, else
with a choice drawn from the seed of the command, else with the default — and writes the
scenario after the check of `validate` passed on it. The same seed fills the slots the same
way. With every slot at its default a skeleton is a scenario that loads, and so it is with
every choice of every slot: a test holds each skeleton to it.

A slot that stayed in a scenario is refused by the load (`E16`): a labyrinth that came from a
skeleton with a slot unfilled, or from a network that left one, never reaches a run.
`succubus install` refuses it before copying.

Beside the skeletons stands the table of the classes, `templates/cwe.yaml`: which skeletons
imitate a weakness, by its identifier in the dictionary of weaknesses. The command `cve`
names the skeleton of a record by it, and the instruction `cve` carries the first of the
weaknesses of the record that the table names. A weakness the table does not name has no
skeleton: a labyrinth for such a record is written from the record alone.

The ways to a labyrinth of your own, with `new`, with an instruction for a model
(`succubus prompt`) and with a ring of labyrinths (`succubus chain`), stand in the
[README](../README.md#make-your-own-labyrinth); the commands in
[architecture.md](architecture.md#the-commands-of-an-author).

`xss-search` is the one labyrinth of the release that loads with warnings: `W5` for each of
its three states that reflect raw. `validate` exits with 0 and prints them; they are the
expected ones.
