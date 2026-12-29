# Calibrating the pauses

A labyrinth answers slowly on purpose: a pause before the first byte, a body in parts, a stream
that goes on. The run has two numbers over these pauses — `delay_scale` and `limits.max_hold` —
and the proxy in front has its own timeouts. An answer that takes longer than the proxy waits is
cut, and the attacker gets the error of the proxy instead of the answer of the labyrinth. The
calibration is the agreement between the two: the proxy waits past the longest hold of the run,
and `succubus check --deep` measures that it does.

## The two numbers of the run

- **`delay_scale`** multiplies every pause of the set — the pause before an answer, the pauses
  between the parts of a body and the messages of a stream. `1.0` in a run, `0.001` in a test.
  The flag `--delay-scale` of `serve` overrides the configuration. `succubus check` reads the
  scale from `delay_scale` of the file `--config` names: a run that scales its pauses by the
  flag alone stands with a scale the check cannot see, so where the check is to judge the run,
  the scale stands in the configuration.
- **`limits.max_hold`** is the ceiling the format enforces: a `delay_ms`, a `chunk_delay_ms` or
  a `message_delay_ms` above it is refused by `validate` (`E10`, `E19`), and a connection over
  WebSocket is closed when it passes. Two minutes in the shipped configuration.

The longest hold of the run is the longest `delay_ms` of the set, times the scale.

## The proxy waits past the longest hold

The recipes of `deploy/` set the timeouts to `limits.max_hold` of the shipped configuration:

| The proxy | What waits for the tarpit | In the recipe |
|---|---|---|
| nginx | `proxy_read_timeout` — the default of nginx is sixty seconds; the connection is closed when the tarpit sends nothing for that long | `proxy_read_timeout 120s;` |
| Apache httpd | `ProxyTimeout` | `ProxyTimeout 120` |
| ingress-nginx | the annotation `proxy-read-timeout`, in seconds | `nginx.ingress.kubernetes.io/proxy-read-timeout: "120"` |
| Caddy | nothing: Caddy waits for the next part of an answer without a limit of time | — |
| Traefik | nothing: `writeTimeout` of the entry point and `responseHeaderTimeout` of the transport stand at zero, which is no limit | — |

A `limits.max_hold` changed, or a scale that carries a pause past two minutes, is matched in
the directive of the proxy. A proxy of your own is set by its own documentation. The recipes:
[deploy/](../deploy/), and the way of each: [docs/integration.md](integration.md).

## Measure it: `succubus check --deep`

The walk of the check asks every state as its pause promises (`C2`). With `--deep` the state
with the longest pause among those the walk reached is asked once more (`C5`), and must answer
within the longest hold of the run, scaled. A proxy that cuts answers with a status of its own,
and the line names it and its mend:

```bash
succubus check --target http://127.0.0.1:8080 --scenarios scenarios --config config.yaml --proxy-ip 127.0.0.1 --deep
# C5 | fail | GET /slow: the proxy answered 504 | raise the timeouts of the proxy past the longest hold of the run
```

`--target` is the address the site answers, through the proxy. `--proxy-ip` names the address
the proxy comes from, so the check reads whether the run sees the client and not the proxy
(`C6`). Every line and its mend: [docs/troubleshooting.md](troubleshooting.md).

Measured on a stand: a labyrinth of one state with `delay_ms: [2000, 3000]`, `delay_scale: 5.0`
in the configuration, nginx 1.31.11 on the loopback of the host in front, the check through it
with `--deep`. With `proxy_read_timeout 3s` the check ended with the code 1 in 6 seconds — `C2`
failed with `GET /slow: 504, and the state slow of slow promises 200` and `C5` with `GET /slow:
the proxy answered 504`, both naming the timeouts of the proxy. With `proxy_read_timeout 120s`
`C2` and `C5` passed in 28 seconds, the first byte after 13.347 seconds. Behind ingress-nginx
with the pauses at their full length the deep check passed in 78 seconds, the first byte of the
answer that pauses after 3.7 seconds. On a set with a pause of 65 seconds and a stream the same
check passed with the first byte after 1 minute and 5.004 seconds —
[docs/integration.md](integration.md#behind-ingress-nginx).
