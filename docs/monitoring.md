# Monitoring

The tarpit tells two things: what it took from the attackers — time held, tokens and bytes —
and whether a double was touched. Both stand on the listener of the management, on the loopback
of its host: `/metrics` in the exposition of Prometheus, read by a collector as often as it
asks, and `/stats.json` as one document on a request. On a terminal the run draws the same
numbers itself, every `dashboard.interval`. Every series with its labels: [below](#the-metrics).
What the numbers stand on: [docs/performance.md](performance.md#what-is-counted).
Three ways to see it, by what the operator already has:

| The way | For whom | What stands in the repository |
|---|---|---|
| The stack out of the box | No collector yet | `deploy/monitoring/` — Prometheus, Alertmanager and Grafana by one command |
| Your own Prometheus | A collector of your own | The job, the rules and the dashboard of the stack, taken into yours |
| No collector at all | The alarm alone is wanted | `examples/monitoring/alarm-follow.sh` — the journal followed, the alarm sent as a POST |

```mermaid
flowchart LR
    run["The run of the tarpit"] -->|"counts"| metrics["/metrics on the listener of the management,<br>the loopback of the host"]
    run -->|"the same numbers"| stats["/stats.json"]
    run -->|"every dashboard.interval"| terminal["The dashboard on the terminal"]
    stats -->|"on a request"| reader["Whoever reads: curl, an agent"]
    metrics -->|"read every two seconds"| prometheus["Prometheus, 127.0.0.1:9090"]
    prometheus -->|"the rules of alerts.yml"| alertmanager["Alertmanager, 127.0.0.1:9093:<br>DoubleTouched, SuccubusDown"]
    alertmanager -->|"a POST of JSON"| receiver["The webhook of the operator"]
    prometheus --> grafana["Grafana, 127.0.0.1:3000:<br>the dashboard of ten panels"]
    run -->|"the log of the run"| script["examples/monitoring/alarm-follow.sh"]
    script -->|"a POST of JSON for every line tripwire touched"| receiver
```

The source: `internal/metrics` for the two reports and `internal/dashboard` for the terminal.
The stack and its addresses in `deploy/monitoring/`, the script in `examples/monitoring/`.

## The metrics

Twenty-one series on `/metrics`, six gauges of the moment and fifteen counters since the start
of the run. Every counter of a run begins at zero again. What a series with labels counts is
sent for each value of its labels that has counted — a series that has counted nothing is not
seen until it does.

| Series | Kind | Labels | What it counts |
|---|---|---|---|
| `succubus_build_info` | gauge | `version`, `revision` | The build of the tarpit: its version and the revision it was built from; always `1` |
| `succubus_scenarios_loaded` | gauge | — | The scenarios the run answers from |
| `succubus_streams_active` | gauge | — | The places among the streams taken by the answers being served — the limit `limits.max_concurrent_streams` |
| `succubus_bloat_budget_in_use_bytes` | gauge | — | The memory set aside under the generated bodies being served — the budget `limits.bloat_budget_mb` |
| `succubus_sessions_active` | gauge | — | The sessions the store keeps |
| `succubus_tracks_active` | gauge | `scenario` | The tracks the live sessions walk |
| `succubus_fallback_requests_total` | counter | — | The requests that no route of any scenario took |
| `succubus_sessions_total` | counter | — | The sessions made since the start |
| `succubus_sessions_expired_total` | counter | — | The sessions removed after their lifetime passed — `session.ttl` |
| `succubus_sessions_evicted_total` | counter | — | The sessions removed to make room for others — `session.max` |
| `succubus_excluded_requests_total` | counter | `reason`: `cidr`, `ua`, `path` | The requests the tarpit left alone, by the block of `exclude` that told it to |
| `succubus_rejected_requests_total` | counter | `reason`: `streams`, `budget` | The requests turned away the fast way, by the limit that did it |
| `succubus_config_reload_total` | counter | `result`: `ok`, `error` | The loads of the configuration and the scenarios, by their result |
| `succubus_hold_seconds_total` | counter | `scenario` | The time the answers held the clients |
| `succubus_client_aborts_total` | counter | `scenario` | The answers the client cut before their end |
| `succubus_tripwire_requests_total` | counter | `scenario` | The answers the doubles gave since the start — the series of the alarm `DoubleTouched` |
| `succubus_requests_total` | counter | `scenario`, `state`, `result`: `ok`, `aborted` | The answers of the states of the scenarios |
| `succubus_websocket_connections_total` | counter | `scenario`, `state` | The connections over WebSocket |
| `succubus_bytes_sent_total` | counter | `scenario`, `kind` | The bytes of the bodies written to the clients, by the sort of the content |
| `succubus_tokens_estimated_total` | counter | `scenario`, `kind` | The estimate of the tokens in those bytes |
| `succubus_depth_reached_total` | counter | `scenario`, `depth` | The tracks that reached a depth for the first time |

The label `kind` names the sort of the content: `text` and `json` for an inline body,
`users_json`, `app_log`, `sql_dump`, `csv`, `env_dump` and `actuator_env` for a generated
document. The label `depth` is a number. The estimate of the tokens and its calibration:
[docs/performance.md](performance.md#the-estimate-of-the-tokens-delivered).

## The stack out of the box

Three services on the network of the host, listening on the loopback alone: Prometheus on
`127.0.0.1:9090`, Alertmanager on `127.0.0.1:9093`, Grafana on `127.0.0.1:3000`. The three
ports must be free, and the tarpit must answer on `127.0.0.1:9091` of the same host — a tarpit
elsewhere changes the address in `deploy/monitoring/prometheus.yml`.

```bash
docker compose -f deploy/monitoring/docker-compose.yml up -d
curl -s 'http://127.0.0.1:9090/api/v1/targets?state=active' | jq '.data.activeTargets[] | {job: .labels.job, health}'
# {"job":"succubus","health":"up"}
```

- **Prometheus** reads `/metrics` every two seconds and judges the rules of
  `deploy/monitoring/alerts.yml` as often:
  - `DoubleTouched` — `succubus_tripwire_requests_total > 0`. The counter has no window: every
    answer of a double since the start of the run keeps the alarm on, and a run started again
    begins the counter at zero.
  - `SuccubusDown` — `up{job="succubus"} == 0`: Prometheus asks and gets no answer.
- **Alertmanager** takes every alarm, grouped by its name, and sends it to one receiver, a
  webhook. `deploy/monitoring/alertmanager.yml` carries a discard address of the loopback —
  Alertmanager takes no empty one: put the address of your own receiver there, a chat or a
  ticket system that takes a POST of JSON. Until then the alarms stand in the API of
  Alertmanager, `http://127.0.0.1:9093/api/v2/alerts`.
- **Grafana** comes provisioned: the data source of the Prometheus of the stack and a dashboard
  of ten panels — time held, tokens estimated, bytes sent, answers cut by the client, answers
  of the states, depth reached, sessions active, sessions since the start, the doubles touched,
  streams over WebSocket. The administrator and its password are set in
  `deploy/monitoring/grafana/grafana.ini`. The password is taken once, at the first start on an
  empty volume — change it there before the first start.

The alarms are read without a receiver:

```bash
curl -s http://127.0.0.1:8080/decoy      # the path of a double — a touch
curl -s http://127.0.0.1:9093/api/v2/alerts | jq '.[].labels.alertname'
# ["DoubleTouched"]
```

```bash
docker compose -f deploy/monitoring/docker-compose.yml down     # the data of Grafana stays in its volumes: down -v takes them too
```

## Your own Prometheus

Three files of `deploy/monitoring/` work without the composition:

1. **The job of the scrape** — from `deploy/monitoring/prometheus.yml`, into your own
   configuration:

   ```yaml
   - job_name: succubus
     static_configs:
       - targets: ["127.0.0.1:9091"]
   ```

   The address is the one your collector reaches the listener of the management by. The listener
   stands on the loopback (`management.listen` in the configuration): a collector on the same
   host reads it as it is, and a collector on another host does not reach it at all. Opening it
   on an address of the network is the operator's choice — `management.listen` in
   `config.yaml` — and `succubus check` names it in C11, a `fail` while the address is not the
   loopback: [docs/troubleshooting.md](troubleshooting.md).

2. **The rules** — `deploy/monitoring/alerts.yml` into your own rules, read by your own
   Prometheus or your own Alertmanager.

3. **The dashboard** — `deploy/monitoring/grafana/dashboards/succubus.json`, imported into your
   own Grafana. Every panel names its data source by the identifier `succubus`: a Prometheus data
   source of yours with that identifier serves the dashboard as it is, and otherwise the
   identifier is replaced in the file. Through the API the file is the `dashboard` field of the
   command:

   ```bash
   curl -s -u <user>:<password> -X POST -H 'Content-Type: application/json' \
       --data @<(jq '{dashboard: .}' deploy/monitoring/grafana/dashboards/succubus.json) \
       http://<your-grafana>/api/dashboards/db
   ```

   A Grafana that carries the dashboard by provisioning refuses both to save over it and to
   delete it through its API: the import is for a Grafana without that provisioning.

The files are checked by the tools of their product:

```bash
docker run --rm --entrypoint promtool -v "$PWD/deploy/monitoring:/etc/prometheus:ro" prom/prometheus:v3.17.0 check config /etc/prometheus/prometheus.yml
docker run --rm --entrypoint promtool -v "$PWD/deploy/monitoring:/etc/prometheus:ro" prom/prometheus:v3.17.0 check rules /etc/prometheus/alerts.yml
```

## The alarm without Prometheus

The tarpit writes one line of `WARN` — `tripwire touched` — at the first touch of a double by a
session, to the log of the run. A script follows the log and sends every such line where
the operator names, as a POST of JSON with the field `alert` holding the line: one line — the
first touch of a session — one POST. The log is read in both of its forms, `log.format: json`
and the console one.

```bash
WEBHOOK_URL=<the address that takes the POST> examples/monitoring/alarm-follow.sh docker          # the container succubus of compose
WEBHOOK_URL=<the address that takes the POST> examples/monitoring/alarm-follow.sh file <log>       # the output of the run, sent to a file
```

`WEBHOOK_URL` empty, a source not named or not readable — a message and the code 2. The log
that ends — the container stopped, the source broken — a message and the code 1: nothing is
followed anymore. The script needs `sh`, `grep`, `tail`, `sed` and `curl`, and `docker` for the
first source alone.

The scanners and monitors of your own belong in the allowlist, or every probe of uptime is an
alarm: [docs/integration.md](integration.md#a-double-and-its-alarm).

Measured on the stand of the samples with a double of the fixture of the tests of the server,
the tarpit on the loopback of the host and the pauses at their full length:

- the stack: `up -d` ended with 0 and the three services ran, four listeners on `127.0.0.1` and
  none on another address; the target stood `up`; a touch of the double — the body the double
  answers — raised `DoubleTouched` with the scenario of the double 1.48 seconds after the touch;
  with the tarpit stopped the alerts named `SuccubusDown`, and it ended four seconds after the
  tarpit stood again; the walk of the demo ended with 0 and the ten expressions of the dashboard,
  asked of Prometheus, returned series — none empty; `down` ended with 0 and the three ports were
  free; `promtool` found the configuration valid with one file of rules and the rules valid with
  two rules;
- the import: a Grafana of the image of the stack without the provisioning of dashboards took
  the file by the command of the API with the code 200, and each of its ten panels answered
  through that Grafana with series;
- the script: three sessions touching the double gave three POSTs by the source `file` and three
  by the source `docker`, the repeat of a session gave none, a container that is not there and a
  file that cannot be read were refused with the code 2, and the stop of the container ended the
  journal and the script with the code 1 and its message.
