# Security policy

Succubus stands where attackers reach. This page says which versions get fixes and how to
report a weakness. The threat model at the end says what the tarpit assumes about the requests
it takes.

## Supported versions

| Version | Fixes |
|---|---|
| `0.2.x` | The latest patch |

A fix lands on `main` and in the next patch release. `0.1.0` is a version of the research and gets no fix.

## Report a vulnerability

Email the maintainer at **hey@neurophant.tech**. Please do not open an issue for it.

Say what you found, the version or the commit it stands on, and how to reproduce it — a
request, a scenario, a configuration. Every report is read and answered.

What counts:

- The tarpit can be made to run code, to read a file of its host, to write any file but the
  journal of the requests the operator named and the files the commands of an author are
  told to write, or to open a connection anywhere.
- A request can reach the listener of the management from outside the host, or can make the
  tarpit trust an address of a client it must not trust.
- A request can take more of the host than the limits allow — memory, goroutines, time.
- An answer of the tarpit executes in the browser of the one who asked for it — outside a
  state that says `reflect: raw`, where it is the purpose of the labyrinth — or leaks a real
  secret or a real address of a third party.
- The allowlist can be bypassed in a way that makes the tarpit hold a search engine's
  crawler, a monitor or an ordinary visitor.

What does not: holding an agent longer than it meant to stay is the purpose of the tarpit,
and so is a page that repeats a payload as it was sent (`reflect: raw`). A scenario imitating
a weakness is an imitation: of its own, a page of the release carries into a browser nothing
but markup that sets a variable or prints a number — what else runs there is the payload the
client itself put into the link.

## The threat model

The tarpit takes whatever a client sends. What protects the tarpit itself:

| Threat | Protection |
|---|---|
| Many requests at once | `limits.max_concurrent_streams` bounds the answers served at once; a request over it is answered at once |
| Memory under generated bodies | `limits.bloat_budget_mb`: a body waits for its share at most `limits.budget_wait`, then the request is refused |
| A client slow to send its headers | The server closes the connection after ten seconds |
| Large headers, bodies and addresses | Sixteen kilobytes of headers; `limits.max_body_read_kb` of a body is read and no more |
| The journal of the requests | It keeps in the clear all a client sent, the values of `Cookie` and `Authorization` among them, in the one file the operator names; the file is created with the rights `0600`, and a client's line is one line of JSON, whatever it holds |
| An answer that never ends | Every answer has a deadline, `limits.max_hold` |
| A connection over WebSocket without end | The place among `limits.max_concurrent_streams` is held for the whole connection; the connection ends when the client leaves or when `limits.max_hold` passes, and the server closes it then. What the client sends back is read and kept nowhere — a frame of any size |
| Memory under a document of a message of a stream | Taken from `limits.bloat_budget_mb` for the time of that message alone; a document that gets none within `limits.budget_wait` ends the stream |
| A weakness in the library of WebSocket | Its version is pinned; `govulncheck` runs in `make ci`; its license is one of the allowed, as the report of `make licenses` says |
| A request that reaches a stream and does not switch to WebSocket | It gets the fallback at once; nothing of the library's answer to a refused handshake reaches the client |
| Sessions without end | `session.max` with eviction, and a lifetime after the last request, `session.ttl` |
| A forged `X-Forwarded-For` | The headers of a proxy are believed only from `trusted_proxies` |
| Regular expressions of a scenario | Go's `regexp` runs in linear time; what they match is bounded |
| A template that carries logic | There is no template engine with logic: placeholders are a search and replace from a closed list |
| A scenario handed to `install` | Checked as a member of the set of the directory before anything is copied; what does not load is refused and nothing is copied; an existing file is never written over |
| An instruction of `prompt` | A text embedded in the binary, with a skeleton or a record of a local copy of the CVE List in it: it names no model and carries no key, and the network that follows it is the user's own |
| A directory of records given to `cve` or to `prompt cve` | Read from the files the operator names and nowhere else: the binary fetches no record and no catalog. A file that is no record, a record cut or of another shape, is refused; the text of a record is printed into the instruction and executed nowhere |
| A capture given to `double` | Read from the file the operator names and nowhere else; a file that is not of the format HTTP Archive, or is of another major version, is refused. Of it only the surface of one host reaches the two files written — the paths of its routes among them, printed into the instruction and executed nowhere |
| Real data in a double | `succubus double` takes the shape alone from a capture: a string and a number of a JSON answer, a text and the value of an attribute of a document, the words of a line of a plain text become slots, and nothing of a request body, a cookie or a header is read into the draft; the host of the service is printed to the operator alone. The tests look for every value of a fixture capture in the draft and in the instruction. What stays is the surface — the paths of the routes, the names of the parameters, the status and the type of each answer, the keys of a JSON answer, the names of the attributes and the tags of a document; a path is taken for a value when a segment of it carries a digit, and a path that names a record in letters alone stands in the draft as the capture shows it |
| A false alarm of a double | A double is placed where an honest client never goes, and the scanners and monitors of your own go to the allowlist — `exclude` in the configuration; a request of the allowlist never reaches a scenario and raises nothing |
| Injection into the log | Structured logging; what comes from a client is cut |
| An answer reflected into a page | By default the payload is escaped for the type of the content, and an HTML answer carries a policy of content that lets a script of the page's own origin alone run. A state that says `reflect: raw` answers the payload as it came and without the policy, on purpose: it is a vector of XSS in the browser that opens such a link. The tarpit itself executes nothing; by default such a labyrinth is left out of the set, as `raw_reflection` is off, and `validate` names every such state (`W6`, or `W5` with it on); these labyrinths belong on a host that is a honeypot and nothing else |
| The listener of the management from outside | It listens on the loopback by default and serves four paths |
| A reload from the listener of the management | Any process of the host that reaches the loopback may ask for a reload: it loads again the configuration and the scenarios the run already stands on and does nothing else — the same a SIGHUP of the same account does; what does not load leaves the standing set in place |
| A panic | Caught per request; the server goes on, and the journal keeps the line of the request with the reason `panic` |
| The processor under the generator | A body is bounded by `limits.max_bloat_kb` and made in about one to three milliseconds at the largest size a scenario may ask for — [docs/performance.md](docs/performance.md#the-speed-of-the-content-noise-generator) |

## What the tarpit never does

A run opens no connection to anywhere. The command `reload` opens one — to the listener of
the management of a run of the same binary, at the address the operator names or the
configuration carries, and to nowhere else. A run writes one file, the journal of the requests,
and only when the operator names it in `log.requests_file`: one line of JSON for every request
the catch-all answers, with all the client sent — the values of `Cookie` and `Authorization`
among them — in the clear. The file is created with the rights `0600` and is readable by the
account of the run alone. How long it is kept and who may read it are the operator's decision,
and there is no rotation of it: [docs/architecture.md](docs/architecture.md#the-journal-of-the-requests).

The commands of an author — `new`, `prompt`, `install`, `chain`, `cve` and `double` — write only
the files the operator names, never over an existing file. `cve` reads a local copy of the CVE
List and `double` a capture of the operator's: the binary fetches nothing. No model stands in
the binary: a labyrinth that a network writes is written by the network of the user.

It executes nothing of what a client sends. A page that reflects a payload raw hands it to the
browser that opens the page, as the scenario asked. The tarpit itself runs no code of a
client. It holds nothing that is a real secret: everything it shows is made from a seed, and
nothing it shows is a value of any system. A double holds no value of the service it doubles:
the command takes the shape alone from the capture, and what fills the slots is the invention
of a network of the user.

## Use

Run Succubus only on systems you own or are authorized to protect. Before it is opened to
the world, read [docs/integration.md](docs/integration.md#those-of-your-own): the allowlist
keeps crawlers and monitors out, and the networks of your own have to be added to it.
