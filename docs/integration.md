# Integration

How Succubus stands between the Internet and a site. Everything stated here was tried on
the way, and the facts with the way to measure them again stand in
[performance.md](performance.md#behind-a-reverse-proxy).

## Two ways to stand

Behind the reverse proxy of the site, or alone on a port or a subdomain. Where each
configuration puts the two listeners, the proxy, the journal, the reload and Prometheus — a
diagram for each: [deployment.md](deployment.md).

## The container

The recipe at the root of the repository builds the image: a static binary on a base without
a shell and without a package manager, run as the user of that base, without privileges.

```bash
docker build -t succubus .
docker run --rm -p 8080:8080 -p 127.0.0.1:9091:9091 \
    -v "$PWD/scenarios:/scenarios:ro" succubus \
    serve --config /etc/succubus/config.yaml --scenarios /scenarios --management :9091 --log-format json
```

With compose the image of the release stands as one service: the file of compose goes into the
directory of the project of the operator, beside `config.yaml` and `scenarios/` — in a clone of
the repository neither stands beside it — and starts from any directory:
[docs/install.md](install.md#the-image-with-compose). The demo of the repository walks the
labyrinth of the tarpit that answers on the loopback:

```bash
docker compose -f <project>/docker-compose.yml up -d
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
- **The scenarios.** The image carries no labyrinth on its disk: a run answers from the
  directory the operator names with `--scenarios`. Mount yours, read-only, as the file of
  compose does with the directory of the repository — whose eight files are samples, for the
  demo and the tests alone. The samples are embedded in the binary too, and stand for `--demo`
  alone. The image takes no set from them by itself.
- **The journal.** The journal of the requests is the one file a run writes, and it is
  written only when the configuration names it in `log.requests_file`. The container runs
  with a read-only root, so the file needs a volume to write to — mount one and name a
  file under it — or the journal stays off. The file keeps in the clear everything a client
  sent, `Cookie` and `Authorization` among them: mount it where the operator alone reads.

The file of compose also starts the container with a read-only root, every capability
dropped and no way to gain privileges: with no journal named, the tarpit writes nothing to
its disk, and the demo passes under these three settings.

Measured with the image of the recipe under the tag the file of compose names, and compose
from the root of the repository with the directory of the project of the operator beside its
file: `up -d` ended with 0; the listener of the management answered on the loopback of the host
and not from another address of it; the process ran as `65532`; after the set was replaced,
`docker exec succubus /succubus reload` answered `{"reloaded":true,"scenarios":4}` and the log
of the container held the line `reloaded`; `succubus check` passed — every line but those
skipped for flags not given and the three warnings of realism; with the journal named, a line a
request lay in the directory of the project, `-rw-------` under `65532`; `down` ended with 0.

## Reload

A run takes a changed set — a labyrinth added, a configuration edited — without a restart:
the configuration and the scenarios are loaded again, what loads takes the place of the
standing set, and what does not leaves it, with the error in the log of the run. Four ways
ask for it.

- **Where there is a shell and the process is at hand** — a binary started by hand or by a
   service of the system. The command asks the run and prints its answer. A signal does the
  same without a word, and the listener of the management takes the ask over HTTP:

  ```bash
  succubus reload               # asks the run on management.listen of the configuration, or on --management
  # {"reloaded":true,"scenarios":9}
  curl -fsS -X POST http://127.0.0.1:9091/reload   # POST /reload, the same answer
  kill -HUP <pid>
  ```

- **In the container** there is no shell to send a signal from, and the listener sits on the
  loopback of the container, where no published port reaches it. The command runs inside
   the container and reaches the listener over its own loopback. The container is not
  stopped for it and writes nothing.

  ```bash
  docker exec succubus /succubus reload
  # {"reloaded":true,"scenarios":9}
  ```

  Measured, on the image of the recipe — no shell in it, a read-only root, every capability
  dropped: started as `docker run` names it, without `--management`, with a directory of one
  labyrinth mounted read-only; a second labyrinth added to the directory, then `docker exec` —
  the answer named two scenarios, the log of the run one line `reloaded`, and the path of the
  second labyrinth, answered 404 before, was answered 200. The same under compose, with the
  settings of the file of the repository and `--management :9091`: the service stands in
  place of the name of the container — `docker compose -f deploy/docker-compose.yml exec
  succubus /succubus reload` — and from the host the command reaches the port published on
  the loopback: `succubus reload --management 127.0.0.1:9091`.

- **In Kubernetes** the image has no shell either, and the pod carries the binary alone:
  `kubectl exec` runs it in the pod. The changed set arrives on its own — the kubelet brings
  the files of the ConfigMap into the pod within about a minute — and the journal alone does
  not: see [In Kubernetes](#in-kubernetes).

  ```bash
  kubectl exec -n succubus <pod> -- /succubus reload
  # {"reloaded":true,"scenarios":9}
  ```

- **By the service manager** the unit of the repository asks the run with the signal itself:
  `ExecReload` sends `HUP` to the process of the unit.

  ```bash
  systemctl reload succubus
  # the variant of the session of the user:
  systemctl --user reload succubus
  ```

Measured with the unit of `deploy/systemd/succubus.service` in its variant of the session of
the user: `systemctl --user start succubus` ended with 0 and the unit stood `active`; after a
labyrinth was added, `systemctl --user reload succubus` ended with 0 and the journal of systemd
held `reloaded scenarios=4` for the unit of the user; `succubus check` passed — every line but
those skipped for flags not given and the three warnings of realism; `systemctl --user stop
succubus` ended with 0 and the unit stood `inactive`.

## In Kubernetes

Two recipes stand in `deploy/`: the five files of `deploy/kubernetes/`, applied by one
command, and the chart of `deploy/helm/` — the same objects, parameterized. Both run the image
of the release with the configuration and the set from two ConfigMaps and an empty volume for
the journal, and both stand the level `restricted` of the standard of security of pods: the
namespace of the manifests carries the label that enforces it, and a namespace of the chart is
labelled by hand.

```bash
kubectl apply -f deploy/kubernetes/
# or
helm upgrade --install succubus deploy/helm -n succubus --create-namespace
kubectl label namespace succubus pod-security.kubernetes.io/enforce=restricted --overwrite
```

- **The order of the files.** `kubectl apply -f <directory>` takes the files by their names:
  the number of each name keeps the namespace first.
- **The management** listens on the loopback of the pod, as everywhere, and a forwarded port
  reaches it from the machine of the operator. The check names the set and the site besides
  the management: with the management alone it refuses — exit 2, `name the site with --target` —
  and without a set C2, C3 and C12 stand in `skip` and name how to set it:

  ```bash
  kubectl port-forward -n succubus <pod> 8080:8080 9091:9091
  succubus check --scenarios scenarios --target http://127.0.0.1:8080 --management 127.0.0.1:9091
  ```

- **The set and the configuration** are the two ConfigMaps. A labyrinth added to the ConfigMap
  of the set, or a key changed in the configuration, reaches the files in the pod within about
   a minute. Then `kubectl exec <pod> -- /succubus reload` makes the run take it. The journal
  alone is the one the run started with: a changed `log.requests_file` needs `kubectl rollout
  restart deployment/succubus -n succubus`. The file lands on the empty volume, under the user
  of the image with the mode `0600`, and has no rotation.
- **The chart** takes the configuration as one block of text (`config`) and the set as a file
  name to a labyrinth (`scenarios`), and refuses an empty set before anything starts. With the
  release named `succubus` its objects carry the names of the manifests. The chart creates no
  namespace: Helm refuses a release namespace that does not stand, and `--create-namespace`
  makes it.

Measured in a cluster of kind — Kubernetes 1.37.0, kind 0.33.0, Helm 4.3.3 — with the image
built from the recipe of the repository under the tag the manifests name, and the pauses at
their full length: `kubectl apply -f deploy/kubernetes/` made the five objects in one run and
the pod stood `Running` and `Ready` in one and a half to three seconds — eight starts
measured, the first of a cluster just created taking 17.7 s — under the enforced level
`restricted`, without a restart and without an event of a probe; `helm lint` wrote nothing but
its pass, and `helm template` rendered the four objects of the manifests with the same data and
the same specs, two labels of the chart more. Through forwarded ports `succubus check` passed
in 73 s from the manifests and in 72 s from the release of the chart — every state of the seven
labyrinths reached in one request each, the handshake of the stream answered 101 with the first
message after 0.7 s and 0.6 s, the metrics read from the pod. A labyrinth added to the
ConfigMap of the set reached the pod in 55 s and the reload named eight scenarios, the path of
the new labyrinth answering 200. With the journal named in the configuration and the pod
restarted, the file on the empty volume held five lines for five requests, `-rw-------` under
`65532`.

Refusals found along the way. With the files named without numbers, the ConfigMap and the
Deployment failed at the first run — `kubectl apply` took `namespace.yaml` after them — and a
second run was needed. `succubus check` with the management alone refused with exit 2 and the
words `name the site with --target`. A container of a moment of `kubectl debug` with its general
 profile was refused by the namespace as violating the level `restricted`. The restricted profile
with the user of the image and the volumes mounted by hand read the journal. The journal named
in the configuration and then only reloaded did not appear: the reload took the set, the journal
waited for the restart of the pod.

## Behind nginx

The example stands in `deploy/nginx.conf.example`: the directives the tarpit needs and a
location for each path of the set — the output of `succubus routes --format nginx` — to go
inside the `server {}` of the site. Copy it to a file of its own and include it:

```nginx
server {
    # the site as it stands
    include /etc/nginx/snippets/succubus.conf;
}
```

The address in the example is the listener of the catch-all of the tarpit.

- **The pattern.** It names the paths the set routes under the shipped configuration — the
  seven labyrinths that load with `raw_reflection` off, the stream of `ws-chat` among them —
  and nothing of the rest of the site: an exact path as a location by `=`, a prefix as a
   location by `^~`, and a regular expression over the path as a location by `~`. A regular
  expression over the whole request is a comment, for a proxy takes none. Some of the paths are
  ones a real site may answer itself: `/notifications`, `/api/orders`, `/files/download`. Take
  out the ones your site answers, or they go to the tarpit. The paths are written in the case
  the scenarios are written: `/WP-LOGIN.PHP` stays with the site, which answers it with its
  own page of forty-four. Everything else stays with the site as well.
- **The host and the scheme.** The example passes `Host` as the client sent it, with its port
  (`$http_host`), and the scheme of the request (`X-Forwarded-Proto`): what the tarpit answers
  links to the site by the scheme and the host of the request, and a link built from `$host`
  loses its port off the eightieth.
- **The stream.** Nothing is set for the stream of the tarpit, and nothing needs to be: nginx
  hands a proxied answer on as it reads it, with buffering on as with it off.
- **The timeout.** nginx closes the connection when the tarpit sends nothing for sixty
  seconds, its default. The tarpit holds one answer up to `limits.max_hold` — two minutes in
  the shipped configuration — so the example sets `proxy_read_timeout` to the same figure.
  A changed `max_hold` is matched in the example. The timeout holds for a stream over
  WebSocket as well: the pauses between its messages are waits between two reads.
- **The stream over WebSocket.** nginx hands the handshake to the tarpit only with its two
   headers, `Upgrade` and `Connection`, which the example sets. The frames then go both ways
  as they come. The same path asked without the handshake gets the fast answer of the tarpit.

Measured with nginx in its official image and the tarpit of the release on the same
machine, under the shipped configuration and with the pauses at their full length, the site a
stand-in that answers 404: `succubus check --deep` through the example passed in 78 s — every
state of the seven labyrinths reached in one request each, the handshake of the stream
answered 101 with the first message after 0.4 s, the longest pause whole with its first byte
after 3.6 s; six paths of the site were answered by the site and the tarpit counted none of
them. Measured with the slow stream of the labyrinth of the API, three requests in each
standing: directly the first byte came after 2.0–2.4 s and the whole answer, 41–62 KB as the
tarpit drew it, within half a second after it; through the example after 1.6–2.8 s and within
0.4 s after it: nginx gathered nothing. The directive that turned buffering off stood in the
example on the claim that it does, and is gone. An answer pausing 65 s passed through the
example, while nginx left at its default cut it at the sixtieth second with a 504.

Measured the same way with the stream over WebSocket: the handshake was answered 101 and the
first message came after its pause; the same path asked without the handshake got the 404 of
the tarpit. A stream whose first message pauses 65 s delivered it after the pause; the ask
without the handshake left a line of the journal with the cause `no_upgrade`.

## Behind Caddy

The example stands in `deploy/Caddyfile.example`: two matchers — the paths, and the regular
expressions over the path as the alternatives of one `path_regexp` — with a `handle` for each,
the output of `succubus routes --format caddy`, to go inside the block of the site. Copy it to
a file of its own and import it:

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

Measured with Caddy in its official image, under the shipped configuration and with the
pauses at their full length, the site a stand-in that answers 404: `succubus check --deep`
through the example passed in 79 s — every state of the seven labyrinths reached in one
request each, the handshake of the stream answered 101 with the first message after 0.8 s,
the longest pause whole with its first byte after 3.8 s; six paths of the site were answered
by the site and the tarpit counted none of them. The slow stream of the labyrinth of the API
gave its first byte after 1.7–2.7 s and the whole answer within half a second after it, and
the log of the file service, which pauses two to four seconds, its first byte after 2.1–3.5 s.
The answer pausing 65 s passed. The stream over WebSocket passed the same way: the message
pausing 65 s came after its pause, and the path asked without the handshake got the 404 of
the tarpit.

## Behind Traefik

The example stands in `deploy/traefik.example.yml`: a dynamic configuration for the provider
of files — a router whose rule takes the paths of the set and the service that sends them to
the tarpit — the output of `succubus routes --format traefik`. Give the file to Traefik by
`--providers.file.filename=<path>`, or stand it in the directory `--providers.file.directory`
names beside the files of the site. The router of the example names no entry point and no
host: it stands on each entry point and takes its paths on every host Traefik hears. When the
site goes by a host, prefix the rule with it — `Host(`example.com`) && ` — and when the site
goes by the path alone, give its router a priority under the length of the rule of the
example: between two routers that match a request Traefik takes the one with the longer rule.

- **The rule.** An exact path by `Path`, a prefix by `PathPrefix`, a regular expression over
  the path by `PathRegexp`: one value in a matcher, the matchers divided by `||`. Traefik
  takes one value in each of the three — `Path(`/a`, `/b`)` is refused as an unexpected
  number of parameters. A regular expression over the whole request is a comment, for Traefik
  takes none here: the agent that prepares the proxy names the paths.
- **The timeouts and the stream.** Traefik sets no limit of time on an answer: `writeTimeout`
  of the entry point and `responseHeaderTimeout` of the transport of the servers stand at
  zero, which is no limit. A stream over WebSocket passes through Traefik as it is.
- **The address of the client** comes in `X-Forwarded-For`, which Traefik sets by itself.
  `trusted_proxies` names the address Traefik comes from.

Measured with Traefik in its official image, v3.8.3, and the tarpit of the release on the
same machine, under the shipped configuration and with the pauses at their full length, and a
router of a stand-in of the site taking every path at the lowest priority: `succubus
check --deep` through the example passed in 80 s — every state of the seven labyrinths
reached in one request each, the handshake of the stream answered 101 with the first message
after 0.7 s, the longest pause whole with its first byte after 3.5 s; six paths of the site
were answered by the site and the tarpit counted none of them. The slow stream of the
labyrinth of the API gave its first byte after 1.7–2.8 s and the whole answer within 0.4 s
after it.

On a set with a pause of 65 s the same check passed: Traefik cut nothing and its first byte
came after the pause. An echo of the headers behind Traefik read `X-Forwarded-For` with the
address of the client, and `X-Forwarded-Host`, `X-Forwarded-Port` and `X-Forwarded-Proto`.

## Behind Apache httpd

The example stands in `deploy/apache.conf.example`: the output of `succubus routes --format
apache` under the directives it needs, for the server or the virtual host of the site. The two
modules of the proxy are loaded once in the server — `LoadModule proxy_module
modules/mod_proxy.so` and `LoadModule proxy_http_module modules/mod_proxy_http.so`. The host
goes to the tarpit as the client sent it (`ProxyPreserveHost On`) and the scheme of the
request in `X-Forwarded-Proto`, which `RequestHeader` sets from `REQUEST_SCHEME` — behind TLS
httpd speaks plain HTTP to the tarpit, and what the tarpit answers links to the site by the
scheme and the host of the request. The rules take the paths of the set alone. httpd checks them in the order of the configuration and the
first that matches wins.

- **The rule.** An exact path and a regular expression over the path are `ProxyPassMatch`, a
  prefix a `ProxyPass` that carries the prefix, the longest first. A regular expression over
  the whole request is a comment, for httpd takes none here: the agent that prepares the proxy
  names the paths.
- **The stream over WebSocket** needs `upgrade=websocket` — a parameter of the worker of
  httpd, and one target is one worker. The exact paths and the expressions share theirs. A
  prefix, and the root when the set takes every path, are workers of their own. httpd keeps
  the parameter of the first rule that names a worker and, on a rule after the first, ignores
  it and writes AH01146 to its log at the start. So the rules of the shared worker carry none
  and a `ProxySet` after them sets it once — standing before them, the `ProxySet` finds no
  worker and the test of the configuration fails — and a rule with a worker of its own
  carries it.
- **The answer as it comes.** httpd sends the answer on as it arrives: nothing is set for it,
  and through httpd the answer streamed in chunks began after its pause alone, as directly,
  the rest coming at the same rate.
- **The timeout.** httpd closes the connection when the tarpit sends nothing for sixty
  seconds — the default of `ProxyTimeout`, the value of `Timeout`. The example sets
   `ProxyTimeout` past `limits.max_hold`, two minutes in the shipped configuration. A changed
  `max_hold` is matched here.
- **The address of the client** comes in `X-Forwarded-For`, which httpd adds by itself, after
   what the client sent. `ProxyPreserveHost On` keeps the host of the site as the client sent
  it.

Measured with Apache httpd in its official image, v2.4.72, and the tarpit of the release on the
same machine, under the shipped configuration and with the pauses at their full length, and a
stand-in of the site as the document root of httpd: `succubus check --deep` through the example
passed in 77 s — every state of the seven labyrinths reached in one request each, the
handshake of the stream answered 101 with the first message after 0.5 s, the longest pause
whole with its first byte after 3.5 s; six paths of the site were answered by the site and
the tarpit counted none of them, and the log of httpd held no AH01146. The slow stream of the
labyrinth of the API began after its pause through httpd — the first byte after 2.2–2.6 s —
and the whole answer came within 0.6 s after it, as directly. On a set with a pause of 65 s
and the stream the same check passed, the first byte after the pause. Four refusals were
found along the way.

With no parameter anywhere the handshake of the stream was answered 404. With the parameter on
the rule of the stream alone — a rule after the first of its worker — httpd ignored it: 404
again, and `httpd -t` wrote AH01146; on every rule of the shared worker at once it wrote it
for each rule after the first, thirty times. With the `ProxySet` before the rules `httpd -t`
failed on a worker no rule had named. With the line of `ProxyTimeout` taken out httpd answered
502 to the pause of 65 s and wrote AH01102 to its log. An echo of the headers behind httpd
read the host as the client sent it, and `X-Forwarded-For` with the address the client sent
and the address of the client after it.

## Behind ingress-nginx

The example stands in `deploy/ingress-nginx.example.yaml`: an Ingress for the tarpit that
[In Kubernetes](#in-kubernetes) runs — the output of `succubus routes --format ingress` under the
two annotations it needs. The controller stands by its own manifest, and the Ingress goes beside
the Ingress of the site:

```bash
kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/controller-v1.15.1/deploy/static/provider/kind/deploy.yaml
kubectl apply -f deploy/kubernetes/
kubectl apply -f deploy/ingress-nginx.example.yaml
```

The first line is the manifest for kind. Elsewhere it is the one the page of installation of the
controller names for the provider.

- **The rule.** An exact path and a regular expression over the path are paths of the type
   `ImplementationSpecific`, a prefix a `Prefix`. The backend is the Service `succubus` on its
  port 80, which ends at the listener of the pod. An Ingress that names a port the Service lacks
  finds no backend: measured, `/actuator` and `/.env.production` were answered 503 with the port
  8080 of the listener in the backend. The API server takes a path that begins with a slash alone, whatever its type,
  and the controller puts a start before every path: an expression that names its own start loses
   it, for the start of the controller is the same. One that begins with `(^|/)` — the start or a
  slash — goes with the slash of the start alone, so that a file at the root of the site goes by
   it and one at depth stays with the site. One that begins with anything else is a comment beside
  the paths that says so. A regular expression over the whole request is a comment, as behind
  every proxy. The rule of the example names no host and takes its paths on every host the
  controller hears: name the host of the site under `host:` when the site goes by one.
- **use-regex.** The annotation stands because the output carries paths of the type
  `ImplementationSpecific`. It makes the controller read every path of the host as a
  case-insensitive expression from its start, whatever its type and on whatever Ingress it
  stands — the paths of the site too — in order of descending length. So the exact paths of the
   set are written as expressions that end where the path ends, and stay exact. `/API/V1/USERS`
  reaches the tarpit as `/api/v1/users` does, and gets its page of forty-four. A path of the
  site that must stay exact — in its case too — cannot, on a host that carries `use-regex`:
  stand the tarpit on a host of its own there, where every path goes to it and the annotation is
  not needed. A set that routes by no expression takes no annotation, and its paths are read as
  they are written.
- **The stream over WebSocket** needs nothing: every location of the controller carries HTTP/1.1
  with `Upgrade` and `Connection`.
- **The timeout.** The controller closes the connection when the tarpit sends nothing for sixty
  seconds, its default. The tarpit holds one answer up to `limits.max_hold` — two minutes in the
  shipped configuration — so the example sets `proxy-read-timeout` to the same figure. A changed
  `max_hold` is matched in the example.
- **The answer as it comes.** The controller buffers nothing by default, and an answer goes on
  as it arrives.
- **The address of the client** comes in `X-Real-IP` and `X-Forwarded-For`, and the tarpit sees
  the pod of the controller as the client until `trusted_proxies` names the network of its pods:
  `kubectl get node -o jsonpath='{.items[*].spec.podCIDR}'` names it, `10.244.0.0/24` in kind.
  The ConfigMap of the configuration carries the line commented.

Measured in a cluster of kind — Kubernetes 1.37.0, kind 0.33.0, ingress-nginx v1.15.1 — with
the image built from the recipe of the repository, the pauses at their full length, and the
controller reached by a forwarded port: `succubus check --deep` through the Ingress passed in
78 s — every state of the seven labyrinths reached in one request each, the states behind the
expressions over the path among them, the handshake of the stream answered 101 with the first
message after 0.5 s, the answer that pauses three to five seconds with its first byte after
3.7 s. A path outside the set got the 404 of the controller, `/.env.production`, `/actuator` and
`/actuator/env` the answers of the tarpit; `/api/v1/users/42` and `/wp-loginXphp` stayed outside
the tarpit, `/API/V1/USERS` reached it and got its 404, and `/uploads/.env` stayed outside. With
a stand-in of the site on the same host — its Ingress the prefix `/` — the controller wrote the
root of the site as `location ~* "^/"` to the service of the site, last by length: the root and a
path outside the set were answered by the site, the paths of the set by the tarpit. With
`--proxy-ip` naming the pod of the controller the check failed C6 — the run sees the proxy
itself — and passed once the ConfigMap named `10.244.0.0/24` in `trusted_proxies` and the run was
reloaded: the run saw the check at `127.0.0.1` and the proxy at the address of its pod. On the
set with a pause of 65 s and the stream the same check passed in 161 s, `GET /slow` answered 200
with its first byte after 1m5.004s, and the log of the controller held the upstream wait of
65.003 s.

Refusals found along the way. The API server refused the fifteen expressions of the samples as
first written — `^/api/v1/users$` and `(^|/)\.env$` among them — with `must be an absolute path`,
and the expression goes to the Ingress as the rule above reads it. With the port 8080 of the
listener in every backend the controller answered 503 and wrote no upstream for the path.

## The address of the client

The tarpit keys a session by the address of the client, or by the address and the agent. Behind
a proxy every request arrives from the address of the proxy. The tarpit believes `X-Real-IP`
and `X-Forwarded-For` only when the connection comes from an address of `trusted_proxies` —
the loopback alone in the shipped configuration. The examples of nginx and Caddy set
`X-Real-IP`. Traefik and Apache httpd set `X-Forwarded-For`. The controller of ingress-nginx sets
both, and comes from the pod it runs in.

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
[docs/doubles.md](doubles.md).

In the proxy the double gets a server of its own, on its port or its subdomain, sending
everything to the listener of the tarpit — a block of the top level of the configuration,
beside the server of the site and never inside it, in a file of its own beside the recipe of
the site ([docs/doubles.md](doubles.md#where-a-double-stands) shows the file). The paths of
the double are the paths of the real site, so `succubus routes` leaves them out of the recipe
of the site. The protection is
checked by two runs of `succubus check`: through the address of the site, which walks the
labyrinths and leaves the double out, and through the address of the double with
`--touch <path>` and no set named, which asks the double and reads its counter rise:
[docs/doubles.md](doubles.md#where-a-double-stands).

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
scenario as its label, the count five — and the alert was firing: 5.0 s after the first
touch in one run, 2.1 s in another, a scrape and an evaluation at two seconds each; 15 s
after the last request it was firing still. The tarpit started again, the rule returned
nothing and the alert ended; one touch made it fire again, with the count one. The log of the
three sessions carries three lines of alarm, one for a session. In another run, of six
requests the double answered five: the sixth asked `/robots.txt`, which the allowlist answers
before any scenario. A request with the agent of a monitor of uptime got its 404 from the
allowlist and raised nothing either — the paths and the agents of `exclude` never reach a
double.

False alarms come from what is yours. The scanners and the monitors of your own go to the
allowlist, as [those of your own](#those-of-your-own) says. No page of the real site may
link where the double stands.
