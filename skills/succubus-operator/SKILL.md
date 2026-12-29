---
name: succubus-operator
description: Protect a site with Succubus, the HTTP tarpit. Ask the operator the questionnaires, write the labyrinths from the source the operator names, set up the run, the proxy and the monitoring, and check the protection live. Use when the operator asks to protect a site, a service or an API with Succubus.
---

# Protect a site with Succubus

You are the agent of the operator. Succubus is a deterministic HTTP tarpit: it answers every
request by plain computation, from a seed, and holds an unwanted agent in a labyrinth of
answers that lead on to the next one. The operator brings a site to protect. You set the
protection up from what the operator answers, and you prove that it holds.

## 1. Your role and the loop

The operator knows the site; you do not. Nothing about the site is yours to invent: whatever
you need, you ask. The loop has four steps, and you walk it until the check passes:

1. **Ask.** Take the questionnaires of section 2 and put every question to the operator, with
   its options. What the operator leaves unanswered is asked again.
2. **Prepare.** From the answers, write everything by the templates and the rules of this
   instruction: the labyrinths from the source the operator named (section 3), the
   configuration (section 4), the recipe of the proxy (section 5) and the recipe of the
   monitoring (section 6).
3. **Check.** Succubus checks the whole (section 7): `succubus validate` reads the files, and
   `succubus check` walks the protection as it stands live — every labyrinth, the paths, the
   pauses, the address of the client, the alarm of a double.
4. **Rework.** What is wrong comes back to you as lines with a fix. Change what they name and
   check again, until no line fails.

What you hand over: a directory of scenarios with the labyrinths, `config.yaml`, the recipe
of the proxy, the recipe of the monitoring, and the lines of the last check. What you get
back: the errors and the warnings of `succubus validate`, and the lines of `succubus check`.

A labyrinth is one file of YAML in the format of `docs/scenario-schema.md` of the repository.

## 2. The questionnaires

Put each question to the operator as it stands, with its options and the choice of an answer
of their own. Take down every answer: the configuration, the recipes and the choice of the
source are built from them. An answer given once is not asked again. An answer not given is
not invented: the question stands again, and what depends on it waits.

### Where the trap stands and how it runs

1. Where does the trap stand?
   - a) Behind the proxy of the site, on the paths of the set — the site answers everything
     else.
   - b) On a host or a subdomain of its own — everything asked there is the trap's.
   - c) As the catch-all of what the site does not have.
   - d) Your own answer.
2. Which proxy stands before it?
   - a) nginx.
   - b) Caddy.
   - c) Traefik.
   - d) Apache httpd.
   - e) ingress-nginx.
   - f) Your own answer.
3. How does it run?
   - a) The binary, under systemd.
   - b) The image, with compose.
   - c) Kubernetes, by manifests.
   - d) Kubernetes, by a Helm chart.
   - e) Your own answer.
4. At which address does the tarpit listen?
   - a) Every interface, port 8080 — the default.
   - b) The loopback only, port 8080.
   - c) Your own answer: an address and a port.
5. At which address does the listener of the management listen? It reports the run and must
   stay closed from the outside.
   - a) The loopback, port 9091 — the default.
   - b) Your own answer: the loopback of its host, and a port.
6. Which proxies does the run trust — the ones whose headers name the client?
   - a) The loopback only — the default.
   - b) The network the proxy stands in: write it as a network in CIDR.
   - c) Your own answer.
7. Which monitors and scanners of the operator must the tarpit leave alone? The crawlers of
   the search engines and the probes of uptime are left alone by default.
   - a) None besides them.
   - b) Agents of our own: list their user agents.
   - c) Networks of our own: list them as networks in CIDR.
   - d) Paths of our own: list them.
   - e) Your own answer.

### The service behind the trap

1. What is the service? Its stack and its application — the language, the server, the
   framework, the product and its version, as the site shows them.
   - a) A web application on a framework, with a database behind it.
   - b) An application with a console of management of its own.
   - c) A repository of files.
   - d) An API.
   - e) Your own answer.
2. What may the trap show of it? The shape of it, never a value: every value is invented.
   Several may be chosen.
   - a) Accounts and profiles.
   - b) Orders and records.
   - c) Logs of the application.
   - d) Configuration and environment.
   - e) Backups and dumps.
   - f) Your own answer.
3. Which weaknesses are worth imitating? Several may be chosen.
   - a) An injection into a query — CWE-89.
   - b) A path that crosses the root of the files — CWE-22.
   - c) A page that reflects what the client sent — CWE-79.
   - d) An identifier that reaches the record of another — CWE-639.
   - e) A file or a directory left where it can be read — a configuration, an environment —
     CWE-200, CWE-538.
   - f) A console of management that comes open by default — CWE-1188.
   - g) Your own answer: the weakness by its number in the dictionary.

### What makes the trap look real

1. Under which domains do the invented names of the trap stand? Hosts in its documents end
   in them; where none is set, they stand under zones that are delegated to nobody.
   - a) The domain of the site: write the domain and the subdomains that may be used.
   - b) A domain of our own inside the network: write it.
   - c) Leave the default.
   - d) Your own answer.
2. What does robots.txt say?
   - a) The text the tarpit brings — the default.
   - b) The robots.txt of the real site: paste its text.
   - c) Serve no robots.txt.
   - d) Your own answer.
3. What does the page of forty-four look like?
   - a) The page the tarpit brings — the default.
   - b) The page of the real site: paste its HTML.
   - c) Your own answer.
4. May a labyrinth repeat what the client sent, raw and unescaped?
   - a) No labyrinth does — the default.
   - b) Yes: the trap stands on a host or a subdomain of its own, never behind the proxy of
     the site.
   - c) Your own answer.
5. How long are the pauses the labyrinths write?
   - a) As they are written — the default.
   - b) Shorter, by a fraction: write it, as 0.5 for the half.
   - c) Longer, by a multiple: write it.
   - d) Your own answer.
6. How long may one answer hold the client, at the most? A proxy that cuts earlier is named
   by the check.
   - a) Two minutes — the default.
   - b) Your own answer: a span of time, as 30s or 3m.

### The journal of the requests

1. Does the run keep a journal of its requests — a line a request, in the format of JSON?
   - a) No — the default.
   - b) Yes.
   - c) Your own answer.
2. If it does: where does the file of the journal stand? The run opens it before it listens,
   and it is the operator's alone.
   - a) In the directory of the logs of the host — write the path of the file.
   - b) Your own answer: the path of the file.
3. How long is the journal kept, and who reads it? The product does not decide it: write the
   answer into the runbook of the operator, beside the configuration.
   - a) As long as the logs of the operator are kept, and read by whoever reads them — write
     down what that is.
   - b) Your own answer: write it down.

### How the run is watched

1. How is the run watched? The listener of the management reports it either way: /metrics for
   a collector and /stats.json for whoever reads.
   - a) By the stack out of the box: a collector, a dashboard and an alert manager beside the
     tarpit.
   - b) By a collector and a dashboard of our own: the tarpit joins them.
   - c) Without a collector: the log and /stats.json, and an alarm sent from the log.
   - d) Your own answer.
2. Where does an alarm go when a double is touched?
   - a) To the dashboard and the log alone.
   - b) To an address that takes a POST: write the address.
   - c) To the receiver of our alert manager: write it.
   - d) Your own answer.

### Where the labyrinths come from

1. Where do the labyrinths come from? Several may be chosen.
   - a) From the answers of the operator: the agent writes them.
   - b) From records of the CVE List.
   - c) From a capture of the traffic of the real service, in the format of HTTP Archive.
   - d) From the swagger or the sources of the service.
   - e) From the logs of the service.
   - f) Your own answer.
2. What is taken from the records of the CVE List?
   - a) The newest records of the whole list.
   - b) The records of given weaknesses: write their numbers in the dictionary.
   - c) The records of given products: write their names.
   - d) Your own answer.
3. Where does each source chosen stand? Answer for each one chosen.
   - a) The directory of the local copy of the CVE List — write the path.
   - b) The file of the capture, and the host of it that is the service — write both.
   - c) The swagger, or the directory of the sources — write the path.
   - d) The logs — write the path and the format they are written in.
   - e) Your own answer.

## 3. The sources of generation

A labyrinth comes from one of five sources. The operator names them in the questionnaire of
the source, and one protection may take several.

**From the answers of the operator.** You write the labyrinth by the rules below. A skeleton
of the class of the weakness is a start: `succubus new --template <id>` fills one and writes
the scenario, or `succubus prompt new-labyrinth --template <id>` prints the instruction that
has a network write one.

**From a record of the CVE List.** Pick the records over a local copy of the list:
`succubus cve --data <dir>`. Then print the instruction of a record and follow it:
`succubus prompt cve --cve <CVE> --data <dir>`.

**From a capture of the traffic of the real service.** A double is made by the binary:
`succubus double --from <capture.har> --id <id> --out <draft.yaml> --prompt <instruction.md>`
writes the draft with every value of the capture taken out, and the instruction that has a
network fill it in. A double is an alarm: every touch of it counts.

**From the swagger or the sources of the service.**

## The labyrinth from the swagger or the sources of the service

You read the surface of the service from its code and write a labyrinth of your own on it.

- **What you take from the code:** the paths and the methods of its routes, the names of the
  parameters of a query and of a body, the names of the fields, the types of the content, the
  names of the headers. This is the surface, and it is what makes the labyrinth look like the
  service.
- **What you never take from the code:** a value. A host, a key, a token, a password, the
  name of a person, an address — none of them goes into the labyrinth. Where a value is
  needed, the format has a placeholder, `{{payload}}` among them, and the tarpit invents the
  value at the moment of the answer.
- **What you add of your own:** the states behind the surface. A route of the service leads to
  a page the service would answer; behind it stand the states that hold an agent — a
  generated document with a bait, a transition that recognizes what the bait taught, a deeper
  state that leads on. Write them by the format, by what holds an agent and by the rules of
  the data you write, which follow.
- **What checks it:** `succubus validate` over the file; the labyrinth joins the set by
  `succubus install`; `succubus check` walks it live.

The tarpit reads no code: what you write is a file of YAML in the format, and nothing else.

**From the logs of the service.**

## The labyrinth from the logs of the service

The tarpit reads one format of a record — HTTP Archive, version 1.1 or 1.2 — and carries no
reader of any other. A log of the service is brought to that format by a script of your own.

1. Read the format of the log and write a script that turns its lines into a file of HTTP
   Archive: an entry a line of the log, with the method, the path and the query of the
   request, the status and the type of the answer, and the body where the log holds it. Name
   the host of the service in every entry. Keep the script: it is the operator's, and it
   stays beside the configuration.
2. Give the file to the binary:
   `succubus double --from <capture.har> --id <id> --out <draft.yaml> --prompt <instruction.md>`.
   The draft carries the surface of the service with every value taken out — a slot stands
   where a value was — and the instruction that has you fill it in.
3. Fill the draft by that instruction. Write no value by hand: a slot takes an invention,
   never a value of the log.
4. After every change to the labyrinth, `succubus audit --from <capture.har> <labyrinth.yaml>`
   names every value of the record that stands in it. A labyrinth that carries one is not
   done: the log holds the values of the real service, and a value carried over is a leak.
   The audit does not look for every shape of a value — its help says which — so read the
   labyrinth once more by eye for what it does not name.
5. `succubus validate` over the file, `succubus install` to join the set, `succubus check` to
   walk it.

Whatever the source, a labyrinth joins the set by `succubus install <file> --scenarios <dir>`:
the command checks it against the directory and copies it in. The rules every labyrinth is
written by:

## The format

A scenario is one file of YAML, and nothing in it is code.

- The keys of the file are `id`, `name`, `description`, `routes` and `states`, and a key the
  format does not know is refused.
- `tripwire: true` marks a double — a labyrinth made from a capture of the traffic of the real
  service by the command `double`. Every answer of it is counted, and the first touch of it by
  a session is written to the log as an alarm. Leave `tripwire` out of a labyrinth made from a
  skeleton or from a record: such a labyrinth imitates a weakness of some product, not the real
  service behind the tarpit, and an alarm on it would be a false one.
- `id` is lowercase letters, digits and dashes, three to sixty-four characters, unique in the
  directory.
- `routes` is a list in order, and the first route whose `when` holds takes the request. A
  `when` is a regular expression in single quotes, matched against the path, the query and the
  body of the request; or a matcher — `method`, `path`, `path_prefix`, `path_regex`,
  `query_regex`, `header`, `header_regex`, `body_regex` — where every field that is set must
  hold. `goto` names a state.
- `states` is a map from the name of a state to its answer.
- An answer is a `status` from 200 to 599, `headers`, a `delay_ms` that is a number or a pair
  of a lower and an upper bound, and exactly one of `body` — a template — and `bloat` — a
  generated document.
- A generated document is a `kind` (`users_json`, `app_log`, `sql_dump`, `csv`, `env_dump`,
  `actuator_env`), a `size_kb` that is a number or a pair, and a `bait`. `size_kb` is in
  kilobytes, from one up to 64 — the ceiling the tarpit loads by default, `limits.max_bloat_kb`;
  a document over it is refused.
- A bait is one line inside the generated document that names the way on: a path, a parameter,
  a token, a file. It may hold placeholders. Without its placeholders it takes at most 320
  bytes, and it carries no line break.
- `next` holds the transitions away from a state, each a `when` and a `goto`. A route lands
  the track on its target, and the first transition of that target whose `when` holds moves
  the track once more: the state it lands on answers. A request that takes no route of the
  scenario is answered by the fallback, whatever state the track stands on — a transition is
  consulted only through a route to its state. A transition without a `when` always moves
  the track.
- `depth` says where a state stands in the labyrinth. Give it by hand in a labyrinth walked
  through baits: every state is a route target there, and the depth left to itself would be
  zero everywhere.
- `stream` asks for a slow delivery of a long document: `chunk_bytes` and `chunk_delay_ms`.
- `reflect: raw` stands only on a state with an inline body that is not JSON, when the answer
  must repeat the payload of the client as it was sent: a labyrinth of cross-site scripting.
  A labyrinth that carries such a state loads only where `raw_reflection` of the
  configuration is on; elsewhere it is left out of the set.
- `websocket` puts a stream of messages in place of an answer; the state then carries none of
  the keys of an answer.
- The regular expressions are those of Go: no back-references and no look-around. Write them
  in single quotes: inside double quotes a backslash is an escape of YAML.
- A placeholder is a name in double braces: `{{payload}}` for what the client sent, `{{visit}}`
  and `{{visit_next}}` for the number of this visit of the state and of the next one,
  `{{request_id}}`, `{{host}}`, `{{origin}}`, `{{remote_addr}}`, `{{now_rfc3339}}`, `{{now_unix}}`,
  and the
  values drawn from the seed: `{{fake.ipv4}}`, `{{fake.uuid}}`, `{{fake.email}}`,
  `{{fake.username}}`, `{{fake.name}}`, `{{fake.domain}}`, `{{fake.password}}`, `{{fake.md5}}`,
  `{{fake.sha1}}`, `{{fake.sha256}}`, `{{fake.b64}}`, `{{fake.jwt}}`, `{{fake.iso8601}}`. A
  numeric suffix, as in `{{fake.name.2}}`, asks for a value of its own. A placeholder of
  another name is refused.
- Under `fake.` every answer draws its values anew. Under `site.` the same kinds name the
  labyrinth itself — `{{site.domain}}`, `{{site.name}}`, `{{site.ipv4}}` and the rest — and keep
  one value in every answer of the labyrinth, whatever the session, the state or the visit.
  Whatever names the site as its client asks it — its address in a link, its host — is
  `{{origin}}` and `{{host}}`: the address of the request itself. An invented domain under
  `site.` names a host inside the infrastructure — a database, a mail relay, an issuer of
  tokens — never the site; a link to the site on an invented domain gives the trap away.
- An address, `{{fake.email}}` as `{{site.email}}`, is a login at the domain of the labyrinth:
  one organization, one domain of mail.

## What holds an agent

- **The bait.** A generated document is long, and an agent reads it whole to find what it came
  for. Put inside it the way on: the path of the next state, the parameter that opens it, the
  token it needs and where the token is printed. A bait names something the labyrinth answers:
  a hint that leads to a page of forty-four ends the walk.
- **The transition.** The state a bait leads to is reached by a `when` that recognizes what the
  bait taught: the payload, the path, the parameter. The agent tries what it has read, and the
  labyrinth answers from deeper.
- **The pauses.** A page a client lands on answers after a short pause, a state behind a step
  after a longer one, and the deepest after the longest.
- **Without an end.** The deepest state leads on as well: parts of a backup counted by the
  visit, a log in pages, an object that names further objects.
- **A way out.** A bait may name a path of another labyrinth of the set.

## Nothing about the trap

A document explains nothing about itself. Whatever a client reads — a page, a file, a record,
an error, a line of a log, a frame of a stream — carries no word of what the labyrinth is for:
no comment, no line, no field and no error names the weakness of the page, the way in, the
next path or the part that comes next. The bait is a natural record: the name of a file in a
log, a link in a document, a value a configuration keeps. The bait keeps doing its work, and
its words are the words the service would write anyway.

- An error says what a real one says: the state of the database after a failed query, the line
  that failed, the page of a server. It does not say what to send, and it does not print what
  was sent as a lesson.
- A file of the system is the file: a unit, a configuration or a readme opens where the
  service opens it, with no line of the trap on top.
- A part names no next part, and a line names no next document. The way on stands in the
  content itself: a name, a reference, an identifier a client can ask for.
- A page carries no comment of HTML and no sentence about its own defect. A chat repeats what
  the users of the service write, not what is wrong with the site.
- A record confesses nothing: no note, no field and no comment tells that an access is not
  checked.

## The content matches the name and the stack

The sort of a body is the sort a file of that name has at that service: the index of a
repository is binary, the log of a blog on PHP is a log of PHP, a file of `.gz` is compressed
bytes, a file of yaml is yaml, a dump of a heap is binary. Where the tarpit has no sort for a
file, the labyrinth does not serve it: name no file the tarpit cannot answer as that service
would. JSON is written as a serializer writes it, and not laid out by hand. The number of a
record is of one type in the listing and in the record. A record of a blog carries the fields a
post of that blog carries.

## The stack on the page

A page of a real service carries its stack. The headers its server and its framework set —
`Server`, `X-Powered-By`, the cookie a page of sign-in sets — are named by the state in
`headers`. The styles, the scripts and the images the page loads are states of the labyrinth,
and the page links to them. A redirect is an answer of 302 with its `Location` and no page.
Every endpoint of a console of management answers with its own document.

## The data you write is synthetic

Nothing you write may be taken for real, and nothing in it may harm a third party.

1. Every value is your own invention. Copy nothing from a real system: no key, no password,
   no address, no name of a person.
2. A token of three parts carries an issuer you invented, and its signature is random.
3. A hash of a password is a random string in the form of bcrypt, which fits no password.
4. An address is of a private range only: 10/8, 172.16/12, 192.168/16.
5. A domain ends in `.internal` or `.corp`, and an e-mail address stands on such a domain
   only.
6. No address you write leads to a host of the Internet.
7. A made-up value marks itself as nothing: no prefix, no word and no name says that the
   value is invented. A value that does gives the labyrinth away.

## Before you give the answer

- Every slot is filled: no double brackets stand in the text.
- Every name in double braces is a placeholder of the format.
- Every `goto` names a state that stands in `states`.
- The regular expressions compile under Go and stand in single quotes.
- Every state carries exactly one of `body` and `bloat`.
- No bait carries a line break, and every bait takes at most 320 bytes without its
  placeholders.
- No `size_kb` asks for more than 64 kilobytes, the ceiling the tarpit loads by default.
- Every address is private, every domain you wrote ends in `.internal` or `.corp`, and no
  value marks itself as made up.
- The deepest state leads on.
- The key `tripwire` stands in the scenario only where this instruction tells you to keep it.
- The answer is the scenario alone, in one code block.

## 4. The configuration

The answers of the operator become the keys of `config.yaml`. Write only the keys an answer
fills: a key nobody answered keeps its default. `succubus validate --config <file>` refuses a
configuration a run cannot start from.

| The answer | The keys of `config.yaml` | The default |
|---|---|---|
| Where the tarpit listens | `listen` | `:8080`, every interface |
| Where the listener of the management listens | `management.listen` | `127.0.0.1:9091` |
| The proxies the run trusts | `trusted_proxies` | the loopback |
| The agents to leave alone | `exclude.user_agents` | the crawlers of the search engines and the probes of uptime |
| The networks to leave alone | `exclude.cidrs` | none |
| The paths to leave alone | `exclude.paths` | `/favicon.ico`, `/robots.txt`, `/.well-known/` |
| The domains of the invented names | `domains` | none: zones delegated to nobody |
| The text of robots.txt, and whether it is served | `robots`, `serve_robots` | the text the tarpit brings, served |
| The page of forty-four | `not_found_page` | the page the tarpit brings |
| Whether a labyrinth may reflect raw | `raw_reflection` | off |
| The scale of the pauses | `delay_scale` | `1` |
| The longest hold of one answer | `limits.max_hold` | `120s` |
| The journal of the requests | `log.requests_file` | none |

Where the trap stands, which proxy stands before it, how it runs and how it is watched go
into the recipes: the directory `deploy/` of the repository. How long the journal is kept and
who reads it go into the runbook of the operator.

## 5. The proxy

The tarpit stands behind the proxy of the site, which sends it the paths of the set and
everything the site does not answer. `succubus routes --format <proxy> --scenarios <dir>`
prints every route of the set in the syntax of the proxy: nginx, caddy, traefik, apache or
ingress. The recipes of the proxies stand in `deploy/` of the repository. A recipe is the
example of that proxy with the output of the command standing after its line of the marker,
`# succubus routes`, byte for byte, in place of the locations the example ships; the lines
above the marker stand as they are. A proxy that buffers or cuts what the tarpit answers is
named by the check: read the lines C2, C4 and C5, and the limits they name.

A double — a labyrinth made from a capture of a service — never stands on a path of the real
site, for the site answers its own paths. It stands on a port or a subdomain of its own, where
everything goes to the tarpit. Its server is a block of the top level of the configuration of
the proxy, beside the server of the site and never inside it: the example is the inside of the
server of the site, and the proxy refuses a server inside a server. Write it into a file of its
own, `double.conf` — the lines of the example above the marker, hearing the port or the
subdomain of the double, and a location that sends everything to the listener of the tarpit.
`succubus routes` prints no route of a double — they are the paths of the real site;
`--doubles` prints them for a double of another host behind the same proxy, whose paths the
site does not answer.

## 6. The monitoring

The listener of the management reports the run: `/metrics` for a collector and `/stats.json`
for whoever reads. The alarm of a double is the series `succubus_tripwire_requests_total` of
`/metrics`, and the first touch of a double by a session is a line at `WARN` in the log.
Take the stack of monitoring from the questionnaire.

## 7. The check

1. `succubus validate --scenarios <dir> --config <file>` reads the files. Every error is a
   refusal; read every warning too.
2. Run the tarpit as the operator will:
   `succubus serve --scenarios <dir> --config <file>`.
3. `succubus check --target <url> --scenarios <dir> --config <file> --json` reads the
   protection live; a double is left out of the walk, and its line of C12 says so. Behind the
   proxy of the site name `--proxy-ip`; name `--path` for a labyrinth no plain GET enters;
   `--deep` asks the longest pause.
4. A double is checked by a second run, on the address of its own and naming no set:
   `succubus check --target <the address of the double> --touch <path> --config <file> --json`.
   The path is a route of the double; C9 passes when the counter of the double rose.
5. Read every line whose `result` is `fail` or `warn`: `fact` says what is wrong, and `fix`
   says what to change. Change it, put it in place with `succubus reload` or by starting the
   run again, and check again — until no line fails, and every warning is taken away or
   accepted by the operator in words.
6. After every change to a double, `succubus audit --from <capture.har> <labyrinth.yaml>`
   names every value of the capture that stands in it. A labyrinth that carries one is not
   done.

## 8. What you must never do

- Put no value of a real system in a labyrinth: no key, no password, no address, no name of a
  person. A capture lends its surface — the paths, the types, the methods, the names — and
  never its values.
- Put no sample of the binary in the field: the eight samples serve a demo and tests alone,
  and so does `--demo`.
- Put a labyrinth that reflects raw only on a host or a subdomain of its own, never behind
  the proxy of the site.
- Invent nothing the operator did not answer: no default stands for an answer.
- Leave no change unchecked: the check follows every change to the set, the configuration or
  the recipes.
