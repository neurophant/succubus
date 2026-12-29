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
