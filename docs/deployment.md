# Deployment

For the integrator: where exactly Succubus stands in the infrastructure, configuration by
configuration — who reaches which listener, where the proxy sends what, where the reload comes
from, where the journal goes and where Prometheus scrapes. Every diagram is followed by the
place in the tree each of its elements comes from. How to install and what each way puts
where: [installation](install.md). The recipes themselves, with what to paste:
[integration](integration.md).

## The two ways

- **Behind the reverse proxy of the site** — the usual way. The site works as before, and the
  proxy hands the tarpit the routes of the set alone.
- **Alone on a port or a subdomain** — the tarpit plays a legacy application in its own right:
  a listener of its own, nothing in front.

In both ways the [listener of the management](glossary.md) — `/healthz`, `/metrics`,
`/stats.json` and the reload — stays on the loopback and is never opened to the world. A
[double](doubles.md#where-a-double-stands) never stands on a path of the real site: it gets an
address of its own, where everything goes to the tarpit.

## Which configuration

| The case | The configuration | The files | What it needs |
|---|---|---|---|
| A host, and the proxy of the site on it | **A.** The binary under systemd, behind nginx, Caddy, Traefik or Apache httpd | `deploy/systemd/succubus.service`, the recipe of the proxy under `deploy/` | The binary on the host |
| A host with Docker | **B.** The container with compose | `deploy/docker-compose.yml` | Docker; the proxy on the host |
| A cluster, manifests | **C.** Kubernetes with the manifests | `deploy/kubernetes/` | `kubectl` |
| A cluster, a chart | **D.** Kubernetes with the chart of Helm | `deploy/helm/` | Helm |
| A cluster behind an Ingress | **E.** ingress-nginx before C or D | `deploy/ingress-nginx.example.yaml` | The controller of ingress-nginx |
| No proxy, or a host of its own | **F.** Alone on a port or a subdomain | The configuration alone | — |
| A double of a service | **G.** The double on a port or a subdomain of its own | The server of the double, beside the recipe of the proxy | A or B |
| Watched | **H.** The stack of monitoring | `deploy/monitoring/` | Docker on the host the listener of the management is on |

### A. The binary under systemd, behind the reverse proxy

```mermaid
flowchart LR
    attacker["An LLM agent or a scanner"]
    subgraph host["The host"]
        proxy["The reverse proxy of the site"]
        site["The site"]
        unit["systemd: succubus.service"]
        tarpit["succubus serve, as the user succubus"]
        catch["The catch-all on :8080"]
        mgmt["The listener of the management on 127.0.0.1:9091"]
        files["/etc/succubus/config.yaml and /etc/succubus/scenarios"]
        journal["The journal: a file the user succubus can write"]
    end
    prometheus["Prometheus on the host"]

    attacker --> proxy
    proxy -->|the paths of the site| site
    proxy -->|the routes of the set| catch
    unit -->|ExecStart| tarpit
    files -->|read at the start and at every reload| tarpit
    tarpit --- catch
    tarpit --- mgmt
    tarpit -->|log.requests_file names it| journal
    prometheus -->|GET /metrics| mgmt
```

| Element | Where it stands in the tree |
|---|---|
| The start and the reload | `deploy/systemd/succubus.service`: `ExecStart=succubus serve --config /etc/succubus/config.yaml --scenarios /etc/succubus/scenarios`; `ExecReload=/bin/kill -HUP $MAINPID`; `Restart=on-failure` — `systemctl reload succubus` is the `SIGHUP` |
| The user of the run | `User=succubus`, made before the first start with `useradd --system --no-create-home --shell /usr/sbin/nologin succubus`. A service of the operator's own session takes the same lines with the paths of the home directory and without `User` |
| Where the proxy sends the set | nginx: `proxy_pass http://127.0.0.1:8080;` in the locations after the line `# succubus routes …`. Caddy: `reverse_proxy 127.0.0.1:8080` in the handles of the matchers `@succubus` and `@succubus-regex`. Traefik: the service `succubus` with `url: "http://127.0.0.1:8080"`. Apache httpd: `ProxyPassMatch` and `ProxyPass` to `http://127.0.0.1:8080` |
| The address of the client | nginx sets `X-Real-IP` and `X-Forwarded-For`, with the host, the scheme and the headers of the handshake of WebSocket; Apache httpd keeps the host by `ProxyPreserveHost On` and sets `X-Forwarded-Proto`; Caddy and Traefik set `X-Forwarded-For` themselves. The loopback is among the `trusted_proxies` by default, so a proxy on the same host needs nothing more |
| The timeout of the proxy | nginx: `proxy_read_timeout 120s;`. Apache httpd: `ProxyTimeout 120`. Caddy and Traefik set no limit on an answer. `limits.max_hold` is two minutes in the shipped configuration. A changed one is matched in the recipe of the proxy |
| The management | `127.0.0.1:9091` by default — the loopback of the host. `succubus reload`, `succubus check --management 127.0.0.1:9091` and a Prometheus on the same host reach it |

### B. The container with compose

```mermaid
flowchart LR
    attacker["An LLM agent or a scanner"]
    subgraph host["The host"]
        proxy["The reverse proxy of the site"]
        port8080["The port 8080, published"]
        port9091["The port 9091, published on 127.0.0.1 alone"]
        project["The directory of the project: config.yaml, scenarios/ and, when a journal is named, journal/"]
        subgraph container["The container succubus: a read-only root, no capabilities"]
            entry["/succubus serve --management :9091 --log-format json"]
            catch["The catch-all on :8080"]
            mgmt["The listener of the management on :9091, every interface of the container"]
        end
    end
    prometheus["Prometheus on the host"]

    attacker --> proxy
    proxy -->|the routes of the set| port8080
    port8080 --> catch
    entry --- catch
    entry --- mgmt
    mgmt --> port9091
    prometheus -->|GET /metrics| port9091
    project -->|/etc/succubus/config.yaml and /scenarios, read-only| entry
    project -->|/var/lib/succubus, when a journal is named| entry
```

| Element | Where it stands in the tree |
|---|---|
| The image and the command | `deploy/docker-compose.yml`: `image: ghcr.io/neurophant/succubus:0.2.0`; `command: ["serve", "--config", "/etc/succubus/config.yaml", "--scenarios", "/scenarios", "--management", ":9091", "--log-format", "json"]` |
| The ports | `8080:8080` and `127.0.0.1:9091:9091`: the management is published on the loopback of the host alone |
| Why `--management :9091` | A listener on the loopback of the container is out of the reach of a published port, so inside the container the listener is opened on every interface — and outside it is published on the loopback of the host alone |
| The files | `./scenarios:/scenarios:ro` and `./config.yaml:/etc/succubus/config.yaml:ro`; `./journal:/var/lib/succubus` when `log.requests_file` names a file under `/var/lib/succubus`, in a directory the user of the image, 65532, can write to |
| The reload | `docker exec succubus /succubus reload` — the container carries the name `succubus` |
| The hardening | `read_only: true`, `cap_drop: [ALL]`, `security_opt: ["no-new-privileges:true"]`, `restart: unless-stopped` |
| The proxy | On the host, outside the container: its recipe sends the routes of the set to `127.0.0.1:8080` |

### C. Kubernetes with the manifests

```mermaid
flowchart LR
    attacker["An LLM agent or a scanner"]
    subgraph cluster["The cluster: the namespace succubus"]
        svc["Service succubus: port 80 to the port http of the pod"]
        subgraph pod["The pod: user 65532, a read-only root, no capabilities"]
            catch["The catch-all on 8080"]
            mgmt["The listener of the management on the loopback of the pod"]
        end
        config["ConfigMap succubus-config"]
        scenarios["ConfigMap succubus-scenarios"]
        journal["emptyDir at /var/lib/succubus, gone with the pod"]
    end
    operator["The machine of the operator"]
    attacker --> svc
    svc --> catch
    config -->|/etc/succubus/config.yaml| catch
    scenarios -->|/scenarios| catch
    catch --- mgmt
    catch -->|log.requests_file names it| journal
    operator -->|"kubectl exec a pod: /succubus reload"| mgmt
    operator -->|"kubectl port-forward 8080 and 9091"| mgmt
```

| Element | Where it stands in the tree |
|---|---|
| The namespace | `deploy/kubernetes/00-namespace.yaml`: `succubus`, with the label that enforces the level `restricted` of the standard of security of pods |
| The configuration | `deploy/kubernetes/10-configmap.yaml`: the ConfigMap `succubus-config`, the file `config.yaml` |
| The set | `deploy/kubernetes/20-scenarios.yaml`: the ConfigMap `succubus-scenarios`, the samples of the release |
| The run | `deploy/kubernetes/30-deployment.yaml`: `args: ["serve", "--config", "/etc/succubus/config.yaml", "--scenarios", "/scenarios", "--log-format", "json"]`; the ports `http` 8080 and `management` 9091; the probes `tcpSocket` on `http` — the listener binds forty milliseconds after the start; the mounts `/etc/succubus` and `/scenarios` read-only and `/var/lib/succubus` an `emptyDir`; `runAsNonRoot`, `runAsUser: 65532`, `readOnlyRootFilesystem`, `capabilities.drop: [ALL]` |
| The Service | `deploy/kubernetes/40-service.yaml`: the port 80 to `targetPort: http` |
| The management | No `--management` in the arguments: it listens on the loopback of the pod, `127.0.0.1:9091`, where no probe of the kubelet reaches. A forwarded port reaches it from the machine of the operator |
| The reload | A labyrinth added to the ConfigMap of the set, or a key changed in the configuration, reaches the files in the pod within about a minute. Then `kubectl exec <pod> -- /succubus reload` |
| The journal | On the `emptyDir`, gone with the pod, without rotation. A changed `log.requests_file` needs `kubectl rollout restart deployment/succubus -n succubus` |
| The address of the client | Behind an Ingress, `trusted_proxies` names the network of the pods of the controller: `kubectl get node -o jsonpath='{.items[*].spec.podCIDR}'` gives it — `10.244.0.0/24` in kind |

### D. Kubernetes with the chart of Helm

The same objects as the manifests, parameterized.

```mermaid
flowchart LR
    values["values.yaml, or a file of values of the operator"]
    helm["helm upgrade --install succubus deploy/helm"]
    subgraph cluster["The cluster: the namespace of the release"]
        objects["A ConfigMap for the configuration, a ConfigMap for the set, a Deployment, a Service"]
        subgraph pod["The pod"]
            catch["The catch-all on 8080"]
            mgmt["The listener of the management on the loopback of the pod"]
        end
    end
    attacker["An LLM agent or a scanner"]
    operator["The machine of the operator"]

    values --> helm
    helm --> objects
    objects --> pod
    attacker -->|the Service on service.port| catch
    operator -->|"kubectl exec a pod: /succubus reload"| mgmt
```

| Element | Where it stands in the tree |
|---|---|
| The values | `deploy/helm/values.yaml`: `image.repository` and `image.tag` — empty takes `appVersion` of the chart; `service.port`, 80; `config`, the configuration as one block of text; `scenarios`, a file name to the labyrinth as a block of text |
| The objects | `deploy/helm/templates/`: `configmap.yaml`, `configmap-scenarios.yaml`, `deployment.yaml`, `service.yaml` — the ports, the mounts, the probes and the security context of the manifests |
| The chart | `deploy/helm/Chart.yaml`: `version` and `appVersion` |
| The namespace | the chart creates none: `--create-namespace` makes it, and the label of the level `restricted` is set by hand |
| The reload and the journal | As in the manifests: `kubectl exec <pod> -- /succubus reload`. A changed `log.requests_file` needs `kubectl rollout restart deployment/<release> -n <namespace>` |

### E. Behind ingress-nginx

```mermaid
flowchart LR
    attacker["An LLM agent or a scanner"]
    subgraph cluster["The cluster"]
        controller["The controller of ingress-nginx"]
        ingress["The Ingress succubus: the paths of the set, use-regex, the read timeout of 120"]
        ingressSite["The Ingress of the site, as it stands"]
        svc["The Service succubus: port 80"]
        pod["The pod: the catch-all on 8080, the management on the loopback of the pod"]
        site["The site"]
    end

    attacker --> controller
    controller -->|the paths of the set| ingress
    controller -->|the paths of the site| ingressSite
    ingress --> svc
    ingressSite --> site
    svc --> pod
```

| Element | Where it stands in the tree |
|---|---|
| The Ingress | `deploy/ingress-nginx.example.yaml`: in the namespace `succubus`, `ingressClassName: nginx`; the paths are the list under `http` after the line `# succubus routes --scenarios scenarios --format ingress` |
| The annotations | `use-regex: "true"` — the output carries paths of the type `ImplementationSpecific`, which the controller reads as regular expressions; `proxy-read-timeout: "120"` — without it the controller closes the connection at its default of sixty seconds |
| The host | The rule names no host, so it takes its paths on every host the controller hears. The host of the site goes under `host:` when the site goes by one, and the Ingress of the site stands beside this one |
| The backend | The Service `succubus` on the port the manifests give it, 80 |
| The address of the client | The controller puts it in `X-Real-IP` and `X-Forwarded-For`. Until `trusted_proxies` names the network the controller comes from, the tarpit takes the controller itself for the client |

### F. Alone on a port or a subdomain

```mermaid
flowchart LR
    attacker["An LLM agent or a scanner"]
    catch["The catch-all on listen: a port or a subdomain of its own, nothing in front"]
    tarpit["succubus serve"]
    mgmt["The listener of the management on the loopback"]

    attacker -->|HTTP, no proxy between| catch
    catch --- tarpit
    tarpit --- mgmt
```

| Element | Where it stands in the tree |
|---|---|
| The listener | `listen` of the [configuration](configuration.md): the address the attackers reach, with no proxy in front — the tarpit stands in for a legacy application |
| The management | `management.listen`, the loopback |
| A labyrinth that reflects raw | loads only here: `raw_reflection` is on for a tarpit on a host of its own, never behind the proxy of the site |
| The check | `succubus check --target <the address of the tarpit>` with the set named |

### G. A double on a port or a subdomain of its own

```mermaid
flowchart LR
    attacker["An LLM agent or a scanner"]
    subgraph proxy["The reverse proxy"]
        serverSite["The server of the site: the routes of the set alone go to the tarpit"]
        serverDouble["The server of the double: everything goes to the tarpit"]
    end
    site["The site"]
    catch["The catch-all on :8080: the set holds the double"]
    alarm["The alarm: a line of the log and succubus_tripwire_requests_total"]

    attacker --> serverSite
    attacker --> serverDouble
    serverSite -->|the paths of the site| site
    serverSite -->|the routes of the set, the doubles left out| catch
    serverDouble -->|every path| catch
    catch -->|the first touch of the double by a session| alarm
```

| Element | Where it stands in the tree |
|---|---|
| The rule | [doubles](doubles.md#where-a-double-stands): a double never stands on a path of the real site — the site answers its own paths |
| The server of the double | `deploy/nginx.conf.example`, the commented `server` block: a file of its own beside the recipe, `listen 127.0.0.1:8090;`, `location / { proxy_pass http://127.0.0.1:8080; }` — a server of the top level, for the proxy refuses a server inside a server |
| The recipe of the site | `succubus routes` prints no route of a double into it. `--doubles` prints them for a double of another host behind the same proxy |
| The check | Two runs: through the address of the site with the set named, and through the address of the double with `--touch` and no set |

### H. The stack of monitoring

```mermaid
flowchart LR
    mgmt["The listener of the management at 127.0.0.1:9091 of the host"]
    subgraph host["Three containers on the network of the host"]
        prometheus["Prometheus on 127.0.0.1:9090: a scrape and an evaluation every two seconds"]
        alertmanager["Alertmanager on 127.0.0.1:9093"]
        grafana["Grafana on 127.0.0.1:3000, the dashboard provisioned"]
    end
    receiver["The receiver of the operator: a webhook"]

    prometheus -->|"GET /metrics, the job succubus"| mgmt
    prometheus -->|DoubleTouched, SuccubusDown| alertmanager
    alertmanager -->|grouped by the name of the alarm| receiver
    grafana -->|asks Prometheus| prometheus
```

| Element | Where it stands in the tree |
|---|---|
| The three services | `deploy/monitoring/docker-compose.yml`: `network_mode: host`, for no container reaches the loopback of the host from a network of its own; Prometheus listens on `127.0.0.1:9090`, Alertmanager on `127.0.0.1:9093`, Grafana on `127.0.0.1:3000`; the three ports must be free on the host |
| The scrape | `deploy/monitoring/prometheus.yml`: the job `succubus`, `targets: ["127.0.0.1:9091"]`, every two seconds; where the listener of the management is not there — a pod with a forwarded port — the address is named in this file |
| The alarms | `deploy/monitoring/alerts.yml`: `DoubleTouched` — `succubus_tripwire_requests_total > 0`; `SuccubusDown` — `up{job="succubus"} == 0` |
| Where an alarm goes | `deploy/monitoring/alertmanager.yml`: the receiver `webhook`, every alarm grouped by its name; the address stands empty — `http://127.0.0.1:9/hook`, the discard port — until the operator names one, and without one the alarms stand in the API of Alertmanager |

## What every configuration shares

- **The management stays on the loopback.** The host, the container, the pod: wherever the run
  is, `management.listen` is `127.0.0.1:9091` unless the operator opens it — and the line `C11`
  of the check names an address open from the outside.
- **The timeout of the proxy matches `limits.max_hold`.** The tarpit holds an answer up to its
  limit. A proxy that closes earlier cuts the answer and the check says so in `C5`.
- **The address of the client comes from the proxy.** `trusted_proxies` names the networks
  whose `X-Real-IP` and `X-Forwarded-For` are believed; the loopback by default, the network of
  the pods of the controller behind an Ingress. The check says what the run sees in `C6`.
- **The journal is the one file a run writes**, where `log.requests_file` names it and the user
  of the run can write: a file on the host, a volume of the project with compose, the `emptyDir`
  of the pod. It has no rotation.
- **The reload is the same everywhere**: a `SIGHUP`, a `POST /reload` or the command
  `succubus reload` — from the host, by `docker exec`, by `kubectl exec`.
