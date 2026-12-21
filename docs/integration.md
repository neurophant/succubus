# Integration

How Succubus stands between the Internet and a site. Everything stated here was tried on
the way, and the facts with the way to measure them again stand in
[metrics.md](metrics.md#behind-a-reverse-proxy).

## Two ways to stand

- **Behind the reverse proxy of the site** — the usual way. The site works as before, and
  nginx or Caddy hands the tarpit the suspicious paths alone.
- **Alone on a port or a subdomain** — the tarpit plays a legacy application in its own
  right: a listener of its own, nothing in front.

In both, the listener of the management (`/healthz`, `/metrics` and `/stats.json`)
stays on the loopback. It is never opened to the world.

## The container

The recipe at the root of the repository builds the image: a static binary on a base without
a shell and without a package manager, run as the user of that base, without privileges.

```bash
docker build -t succubus .
docker run --rm -p 8080:8080 -p 127.0.0.1:9091:9091 succubus \
    serve --config /etc/succubus/config.yaml --scenarios /scenarios --management :9091 --log-format json
```

With compose the image is built from the recipe when the machine has none yet, and the demo
of the repository walks the labyrinth:

```bash
docker compose -f deploy/docker-compose.yml up -d
./examples/demo/naive-agent.sh
curl -s http://127.0.0.1:9091/stats.json | jq .totals
```

Four things to know of the container:

- **The management.** In the image the listener sits on the loopback of the container, where
  no published port reaches it. `--management :9091` opens it on every interface of the
  container, and the port is published on the loopback of the host alone — the file of
  compose does both, and a plain `docker run` takes the same flag.
- **The configuration.** The image carries the configuration with its defaults at
  `/etc/succubus/config.yaml`. Mount your own file over it, or name another one with
  `--config`.
- **The scenarios.** The image carries the scenarios of the release at `/scenarios`. Mount
  your own directory over it, read-only, as the file of compose does with the directory of
  the repository.
- **The journal.** The journal of the requests is the one file a run writes, and it is
  written only when the configuration names it in `log.requests_file`. The container runs
  with a read-only root, so the file needs a volume to write to — mount one and name a
  file under it — or the journal stays off. The file keeps in the clear everything a client
  sent, `Cookie` and `Authorization` among them: mount it where the operator alone reads.

The file of compose also starts the container with a read-only root, every capability
dropped and no way to gain privileges: with no journal named, the tarpit writes nothing to
its disk, and the demo passes under these three settings.

## Behind nginx

The example stands in `deploy/nginx.conf.example`: one location block, to go inside the
`server {}` of the site. Copy it to a file of its own and include it:

```nginx
server {
    # the site as it stands
    include /etc/nginx/snippets/succubus.conf;
}
```

The address in the example is the listener of the catch-all of the tarpit.

- **The pattern.** It names the paths the nine scenarios of the release answer — forty-four
  routes, the stream of `ws-chat` among them — and the directory of a repository whole. Some of
  them are paths a real site may answer itself: `/search`, `/notifications`, `/api/orders`,
  `/files/download`. Take out the ones your site answers, or they go to the tarpit. The
  pattern is written in the case the scenarios are written: `/WP-LOGIN.PHP` stays with the
  site, which answers it with its own page of forty-four. Everything else stays with the site
  as well.
- **The stream.** nginx gathers a proxied answer and hands it over at once unless buffering
  is turned off — and then the slow stream and its hold are gone. The example turns it off.
- **The timeout.** nginx closes the connection when the tarpit sends nothing for sixty
  seconds, its default. The tarpit holds one answer up to `limits.max_hold` — two minutes in
  the shipped configuration — so the example sets `proxy_read_timeout` to the same figure.
  A changed `max_hold` is matched in the example. The timeout holds for a stream over
  WebSocket as well: the pauses between its messages are waits between two reads.
- **The stream over WebSocket.** nginx hands the handshake to the tarpit only with its two
  headers, `Upgrade` and `Connection`, which the example sets; the frames then go both ways
  as they come. The same path asked without the handshake gets the fast answer of the tarpit.

Measured with nginx in its official image and the tarpit of the release on the same
machine: forty-three paths of the nine scenarios the pattern names — one for each route, the
stream aside — went through the example and the tarpit counted forty-three; six requests for
paths of the site were answered by the site and the tarpit counted none; an answer that
pauses two to four seconds before its first byte passed whole, its first byte after 3.7 s.
The same directives were measured with the slow stream of the actuator: its first byte came
after 2.1 s through nginx against 5.1 s for the whole answer, and an answer pausing 65 s
passed through the example, while nginx left at its default cut it at the sixtieth second
with a 504.

Measured the same way with the stream over WebSocket: the handshake was answered 101 in
under 1 ms and, every pause at a thousandth of its length, 14.5 MB of messages came in four
seconds; the same path asked without the handshake got the 404 of the tarpit. A stream whose
first message pauses 65 s delivered it after the pause; the ask without the handshake left a
line of the journal with the cause `no_upgrade`.

## Behind Caddy

The example stands in `deploy/Caddyfile.example`: a matcher and one `handle` block, to go
inside the block of the site. Copy it to a file of its own and import it:

```caddyfile
example.com {
    # the site as it stands
    import /etc/caddy/succubus.caddy
}
```

The pattern is the one of nginx. Caddy needs nothing else: an answer without a length goes
to the client as it comes, and Caddy waits for the next part of an answer without a limit of
time. A stream over WebSocket goes through the same way: Caddy carries the handshake and the
frames itself, and sets no timeout of its own.

Measured with Caddy in its official image: the same forty-three paths went through and the
tarpit counted forty-three, and the six paths of the site stayed with the site; an answer
that pauses two to four seconds before its first byte passed whole, its first byte after
2.9 s. The slow stream of the actuator gave its first byte after 2.7 s against 6.7 s for the
whole answer, and the answer pausing 65 s passed. The stream over WebSocket passed the same
way: 101 in under 1 ms, 14.3 MB of messages in four seconds, the message pausing 65 s after
its pause, and the 404 of the tarpit for the path asked without the handshake.

## The address of the client

The tarpit keys a session by the address of the client, or by the address and the agent. Behind
a proxy every request arrives from the address of the proxy. The tarpit believes `X-Real-IP`
and `X-Forwarded-For` only when the connection comes from an address of `trusted_proxies` —
the loopback alone in the shipped configuration. Both examples set `X-Real-IP`.

- **The proxy on the same machine** as the tarpit: nothing to do. Measured: two clients at
  two addresses of the loopback made two sessions, at their own addresses.
- **The proxy elsewhere, or the tarpit in a container with a published port**: the proxy
  reaches the tarpit from another address — through the bridge of the container, the tarpit
  saw the gateway of its network — and the tarpit takes every client for that one address.
  Measured: the same two clients made one session, at the address of the gateway. Put the
  address, or its network, into `trusted_proxies`.

The addresses the tarpit sees are in `/stats.json`, in `sessions[].ip`: when they all are one
address and it is the proxy's, `trusted_proxies` is missing it.

## Everything the site lacks

The patterns above name the scenarios of the release. Whatever else an agent may look for
reaches the tarpit only when the site hands it everything the site does not have. nginx does
it with a named location:

```nginx
server {
    error_page 404 = @succubus;

    location @succubus {
        # the directives of the example, proxy_pass among them
    }
}
```

Measured: a path the site lacks was answered 404 in under a millisecond by the fallback of the
tarpit; `/wp-login.php` got the answer of the trap of WordPress; `/favicon.ico` and a request
with the agent of a search engine were answered 404 at once — the allowlist stands in front of
everything. A path in another case, `/WP-LOGIN.PHP`, reached the tarpit here too and got its
fallback page, which is the neutral page of the tarpit and not the page of forty-four of the
site.

## Those of your own

The tarpit holds whoever asks, and a crawler of a search engine or a monitor of uptime asks
like any other. The allowlist is on by default: the agents of the crawlers of the search
engines and of the services of uptime, `robots.txt`, `/favicon.ico` and `/.well-known/` —
`exclude` in the configuration. A request of the allowlist is answered at once.

Before a deployment is opened to the world:

1. Read the allowlist and add what is yours — the networks of your monitors in
   `exclude.cidrs`, their agents in `exclude.user_agents`.
2. Keep `robots.txt` served: the tarpit answers it with `Disallow: /`.
3. Keep the listener of the management on the loopback.

## A double and its alarm

A labyrinth that doubles a real service stands where an honest client never goes — a port or
a subdomain of its own, never a path of the real site — for every request that reaches it is
suspicious by itself. The command `double` makes it from a capture of the service:
[README.md](../README.md#a-double-of-your-service-and-the-alarm).

The tarpit raises the alarm with what it writes already. There is no webhook and no connector:
the alarm goes out with the log and with the metrics, and what reads them is yours.

- **The line of the log.** The first touch of a double by a session is written at the level
  `WARN`, once for the session. Any collector of logs takes it from the stream:

  ```text
  time=2026-12-20T18:16:19.012+05:00 level=WARN msg="tripwire touched" scenario=shop-double ip=127.0.0.1 agent=agent-a
  {"time":"2026-12-20T18:16:49.717576943+05:00","level":"WARN","msg":"tripwire touched","scenario":"shop-double","ip":"127.0.0.1","agent":"scanner-x"}
  ```

- **The counter.** Every answer of a double is counted in `succubus_tripwire_requests_total`,
  by scenario — a connection over WebSocket alike. The series appears in `/metrics` with the
  first answer. The counter lives in the memory of the run: a run started again begins it at
  zero, and the line of the log is the record that stays.

- **The rule of Prometheus** reads the counter. The counter has no window: any touch since the
  start of the run keeps the alarm on.

  ```yaml
  groups:
    - name: succubus
      rules:
        - alert: DoubleTouched
          expr: succubus_tripwire_requests_total > 0
          annotations:
            summary: 'A double was touched: scenario {{ $labels.scenario }}'
  ```

- **The journal.** Each line of a request a double answered carries `"tripwire":true`, beside
  the address, the agent, the path and the depth: [the journal of the
  requests](architecture.md#the-journal-of-the-requests) says who asked and how far they got.

Measured with the double of the fixture of the command on a port of the loopback, and
Prometheus 3.17.0 in its official image reading `/metrics` every two seconds. Before any touch
the rule returned nothing. Five answers to three sessions later it returned one sample — the
scenario as its label, the count five — and the alert was firing: 5.0 seconds after the first
touch in one run, 2.1 in another, a scrape and an evaluation at two seconds each; fifteen
seconds after the last request it was firing still. The tarpit started again, the rule returned
nothing and the alert ended; one touch made it fire again, with the count one. The log of the
three sessions carries three lines of alarm, one for a session. In another run, of six
requests the double answered five: the sixth asked `/robots.txt`, which the allowlist answers
before any scenario. A request with the agent of a monitor of uptime got its 404 from the
allowlist and raised nothing either — the paths and the agents of `exclude` never reach a
double.

False alarms come from what is yours. The scanners and the monitors of your own go to the
allowlist, as [those of your own](#those-of-your-own) says; and no page of the real site may
link where the double stands.
