# SPDX-License-Identifier: MIT

"""The proxies of the map before the tarpit of a stand: nginx, Caddy, Traefik and Apache httpd as
containers on the network of the host, and ingress-nginx in the cluster. The configuration of a
proxy carries the header of its recipe of the repository — the lines before the mark — and after
the mark the paths of the set, as the command prints them for that proxy or as an agent of the
operator wrote them; beside them stand the two paths of the site, which go to the service, and
the rest of the site, which goes to the tarpit."""

import re
from collections.abc import Sequence
from dataclasses import dataclass
from pathlib import Path

from e2e import cluster, limits, places, run, services

# The images of the proxies at the tags the registries served as newest when they were pinned,
# and the recipes of the repository each stands on.
IMAGES = {
    "nginx": "nginx:1.31.11-alpine",
    "caddy": "caddy:2.11.9-alpine",
    "traefik": "traefik:v3.8.3",
    "apache": "httpd:2.4.72",
}
EXAMPLES = {
    "nginx": "nginx.conf.example",
    "caddy": "Caddyfile.example",
    "traefik": "traefik.example.yml",
    "apache": "apache.conf.example",
    "ingress-nginx": "ingress-nginx.example.yaml",
}
MARK = "# succubus routes"
HOST = ("nginx", "caddy", "traefik", "apache")
INGRESS = "ingress-nginx"
# The name of the format of a proxy as the command of the product prints it: the map names the
# controller of Kubernetes by its product, the command by what it writes for it.
FORMATS = {INGRESS: "ingress"}


def format_of(proxy: str) -> str:
    """The format of routes for a proxy of the map, by the name the command takes."""
    return FORMATS.get(proxy, proxy)


def settled(url: str) -> bool:
    """Whether a proxy of a stand answers as it stands configured: the home of the site through
    it, with the status of the site. A proxy answers before it has read its configuration —
    Traefik answered 404 to everything for a moment, and the check of the stand read the moment —
    and the answer of the site alone tells that the paths are in place."""
    try:
        return services.ask(url, "/")[0] == 200
    except OSError:
        return False


SITE_NAMESPACE = "site"

# The server of the stand, as the image of nginx takes it from its directory of conf: inside the
# http of its own file of configuration, with one worker and the log of access off.
NGINX = """
server {
    listen 127.0.0.1:%(port)s;
    access_log off;
%(header)s
    location = / {
        proxy_pass %(site)s;
        proxy_set_header Host $http_host;
    }
    location = /catalog {
        proxy_pass %(site)s;
        proxy_set_header Host $http_host;
    }
%(routes)s
    location / {
        proxy_pass http://127.0.0.1:%(catch)s;
        proxy_set_header Host $http_host;
    }
}
"""
# The port of a double: a server of its own that sends everything to the tarpit, with the
# directives of the recipe of the set — a double never stands on a path of the real site.
NGINX_DOUBLE = """
server {
    listen 127.0.0.1:%(double)s;
    access_log off;
%(header)s
    location / {
        proxy_pass http://127.0.0.1:%(catch)s;
        proxy_set_header Host $http_host;
    }
}
"""


def server_of_double(header: str, catch: int, double: int) -> str:
    """The server of a double as the instruction has it written: a block of the top level of
    the configuration of nginx, for a file of its own beside the recipe of the site — the lines
    of the example above the marker, the port of the double, and a location that sends
    everything to the tarpit. A double never stands on a path of the real site."""
    return NGINX_DOUBLE % {
        "catch": catch,
        "double": double,
        "header": indented(header, 4),
    }


def heard(conf: Path) -> list[int]:
    """The ports a file of nginx listens on, by its directives of listen."""
    found = []
    for line in conf.read_text(encoding="utf-8").splitlines():
        words = line.strip().split()
        if len(words) > 1 and words[0] == "listen":
            port = words[1].rstrip(";").rpartition(":")[2]
            if port.isdigit():
                found.append(int(port))
    return found


CADDY = """
{
    admin off
    auto_https off
}
http://127.0.0.1:%(port)s {
    route {
%(header)s
%(routes)s
        handle /catalog* {
            reverse_proxy %(site)s
        }
        handle / {
            reverse_proxy %(site)s
        }
        handle {
            reverse_proxy 127.0.0.1:%(catch)s
        }
    }
}
"""
TRAEFIK = """global:
  checkNewVersion: false
  sendAnonymousUsage: false
entryPoints:
  web:
    address: "127.0.0.1:%(port)s"
providers:
  file:
    directory: /etc/traefik/dynamic
api:
  insecure: false
"""
SITE_ROUTERS = """http:
  routers:
    site-catalog:
      rule: "PathPrefix(`/catalog`)"
      service: site
    site-home:
      rule: "Path(`/`)"
      service: site
    rest:
      rule: "PathPrefix(`/`)"
      priority: 1
      service: succubus
  services:
    site:
      loadBalancer:
        servers:
          - url: "%(site)s"
"""
# The two modules of the proxy, loaded once in the server, as the recipe of Apache names them.
APACHE_MODULES = (
    "proxy_module modules/mod_proxy.so",
    "proxy_http_module modules/mod_proxy_http.so",
)
APACHE_LISTEN = re.compile(r"^Listen .*$", re.MULTILINE)
# The two paths of the site as expressions over the path: the target carries no path, for httpd
# appends what an expression matched to the path of its target — a target of /catalog would reach
# the site as /catalog/catalog. The rest goes to the tarpit carrying the switching of the
# protocol: a rule without it to the same tarpit takes the switching off every rule of the set
# that shares the worker, and the handshake of the stream is answered 404 (measured on httpd
# 2.4.72: 101 with the parameter, 404 without it).
APACHE = """
<VirtualHost 127.0.0.1:%(port)s>
    ServerName localhost
%(header)s
%(routes)s
    ProxyPassMatch "^/catalog$" "%(site)s"
    ProxyPassMatch "^/$" "%(site)s"
    ProxyPass / "http://127.0.0.1:%(catch)s/" upgrade=websocket
</VirtualHost>
"""
NAMESPACE = """apiVersion: v1
kind: Namespace
metadata:
  name: %(namespace)s
"""
SITE_INGRESS = """apiVersion: v1
kind: Service
metadata:
  name: site
  namespace: %(namespace)s
spec:
  ports:
    - name: http
      port: 80
      targetPort: %(service_port)s
---
apiVersion: v1
kind: Endpoints
metadata:
  name: site
  namespace: %(namespace)s
subsets:
  - addresses:
      - ip: %(gateway)s
    ports:
      - name: http
        port: %(service_port)s
---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: site
  namespace: %(namespace)s
spec:
  ingressClassName: nginx
  rules:
    - http:
        paths:
          - path: /catalog
            pathType: Prefix
            backend:
              service:
                name: site
                port:
                  number: 80
          - path: "/$"
            pathType: ImplementationSpecific
            backend:
              service:
                name: site
                port:
                  number: 80
"""
# The rest of the site goes to the tarpit, as in the stand of a proxy of the host. The controller
# reads every path of a host that carries an Ingress with use-regex as an expression from its
# start, whatever its type and on every Ingress of the host: the root of the site is an
# expression that ends where the path ends — a prefix of the root would take every path — and
# the shortest path of all takes what no longer path takes.
REST_INGRESS = """apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: rest
  namespace: succubus
spec:
  ingressClassName: nginx
  rules:
    - http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: succubus
                port:
                  number: 80
"""
TARPIT_ENDPOINTS = """apiVersion: v1
kind: Service
metadata:
  name: succubus
  namespace: succubus
spec:
  ports:
    - name: http
      port: 80
      targetPort: %(catch)s
---
apiVersion: v1
kind: Endpoints
metadata:
  name: succubus
  namespace: succubus
subsets:
  - addresses:
      - ip: %(gateway)s
    ports:
      - name: http
        port: %(catch)s
"""
# The files a stand of the Ingress applies and deletes again, in the order of their deletion — the
# Service of the tarpit on the host before the Ingress that names it; the namespaces stay for
# the run, for the next stand takes them — a namespace being deleted cannot.
DELETED = ("site.yaml", "endpoints.yaml", "rest.yaml", "tarpit.yaml")
KEPT = ("site-namespace.yaml", "endpoints-namespace.yaml")


@dataclass(frozen=True)
class Front:
    """The proxy of a stand: the port of the loopback it answers on; on the host the name of its
    container; in the cluster the files it applied, whether the Service and the Endpoints of the
    tarpit on the host are among them, the cluster, and the forward of the controller."""

    proxy: str
    port: int
    container: str = ""
    files: Path | None = None
    endpoints: bool = False
    cluster_of: cluster.Cluster | None = None
    way: cluster.Forward | None = None

    @property
    def url(self) -> str:
        return f"http://127.0.0.1:{self.port}"

    def applied(self) -> list[str]:
        """The files the stand applied and deletes again, by name."""
        return [name for name in DELETED if name != "endpoints.yaml" or self.endpoints]


def header_of(proxy: str) -> str:
    """The header of the example of a proxy of the repository: the lines before its mark."""
    return (
        (places.REPO / "deploy" / EXAMPLES[proxy])
        .read_text(encoding="utf-8")
        .split(MARK)[0]
    )


def recipe(
    proxy: str,
    words: Sequence[str],
    config: str,
    scenarios: str,
    doubles: bool = False,
) -> str:
    """The recipe of a proxy for the set of a stand: the header of the example of the repository
    — the lines before the mark — the command of the product as it was run, with the paths as
    the tool of the channel reads them, and its output at the depth the mark stands at in the
    example: the Ingress carries its list of paths under the rule of HTTP. With doubles, the
    routes of the doubles are printed too — for a double behind the same proxy on paths the
    site does not answer."""
    header = header_of(proxy)
    command = [
        "--config",
        config,
        "--scenarios",
        scenarios,
        "--format",
        format_of(proxy),
    ]
    if doubles:
        command.append("--doubles")
    printed = indented(run.text([*words, "routes", *command]), depth(header))
    return f"{header}{MARK} {' '.join(command)}\n{printed}\n"


def depth(header: str) -> int:
    """The depth the mark of a recipe stands at: the spaces before it on its line."""
    return len(header.rpartition("\n")[2])


def book_of_no_set(proxy: str) -> str:
    """The recipe of a stand that carries no set yet: the header of the example of the repository
    — the lines before the mark — and the mark, for the command refuses an empty set."""
    return (
        (places.REPO / "deploy" / EXAMPLES[proxy])
        .read_text(encoding="utf-8")
        .split(MARK)[0]
        + MARK
        + "\n"
    )


def indented(text: str, spaces: int) -> str:
    """The lines of a text brought in by a number of spaces; empty lines stay empty."""
    blank = " " * spaces
    return "\n".join(
        f"{blank}{line}" if line else "" for line in text.rstrip("\n").splitlines()
    )


def on_host(
    proxy: str,
    *,
    port: int,
    site: str,
    catch: int,
    directory: Path,
    book: str,
    name: str,
    double: int = 0,
    servers: Path | None = None,
) -> Front:
    """A proxy of the host on the network of the host, so that the addresses of the loopback of
    the host are its addresses too. The book is the recipe for the set of the stand — as the
    command of the product prints it or as an agent of the operator wrote it: the header before
    the mark and the paths after it. With double, nginx hears a port of its own for the double
    of the stand and sends everything it hears there to the tarpit; with servers — the file of
    the server of the double, handed over in a file of its own — that file stands in its place.
    The container is named by the stand — its case — for stands stand at once in the live run. A
    proxy that does not come up is taken down, its log named."""
    header, mark, routes = book.partition(MARK)
    if not mark:
        raise run.Failed(f"the recipe of {proxy} carries no line of the mark {MARK}")
    routes = MARK + routes
    front = Front(proxy, port, f"e2e-{proxy}-{name}")
    conf = directory / proxy
    conf.mkdir(parents=True, exist_ok=True)
    parts = {"site": site, "catch": catch, "port": port}
    if proxy == "nginx":
        empty = conf / "default.conf"
        empty.write_text("", encoding="utf-8")
        front_of = NGINX % {
            **parts,
            "header": indented(header, 4),
            "routes": indented(routes, 4),
        }
        mounts = [
            f"{conf / 'front.conf'}:/etc/nginx/conf.d/front.conf:ro",
            f"{empty}:/etc/nginx/conf.d/default.conf:ro",
        ]
        if servers is not None:
            mounts.append(f"{servers}:/etc/nginx/conf.d/double.conf:ro")
        elif double:
            front_of += server_of_double(header, catch, double)
        (conf / "front.conf").write_text(front_of, encoding="utf-8")
    elif proxy == "caddy":
        (conf / "Caddyfile").write_text(
            CADDY
            % {**parts, "header": indented(header, 8), "routes": indented(routes, 8)},
            encoding="utf-8",
        )
        mounts = [f"{conf / 'Caddyfile'}:/etc/caddy/Caddyfile:ro"]
    elif proxy == "traefik":
        (conf / "traefik.yml").write_text(TRAEFIK % parts, encoding="utf-8")
        dynamic = conf / "dynamic"
        dynamic.mkdir(exist_ok=True)
        (dynamic / "succubus.yml").write_text(book, encoding="utf-8")
        (dynamic / "site.yml").write_text(SITE_ROUTERS % parts, encoding="utf-8")
        mounts = [
            f"{conf / 'traefik.yml'}:/etc/traefik/traefik.yml:ro",
            f"{dynamic}:/etc/traefik/dynamic:ro",
        ]
    elif proxy == "apache":
        shipped = run.text(
            [
                "docker",
                "run",
                "--rm",
                *limits.CONTAINER,
                IMAGES[proxy],
                "cat",
                "/usr/local/apache2/conf/httpd.conf",
            ]
        )
        text = APACHE_LISTEN.sub(f"Listen 127.0.0.1:{port}", shipped)
        for module in APACHE_MODULES:
            text = text.replace(f"#LoadModule {module}", f"LoadModule {module}")
        (conf / "httpd.conf").write_text(
            text
            + APACHE
            % {**parts, "header": indented(header, 4), "routes": indented(routes, 4)},
            encoding="utf-8",
        )
        mounts = [f"{conf / 'httpd.conf'}:/usr/local/apache2/conf/httpd.conf:ro"]
    else:
        raise run.Failed(f"{proxy} stands not on the host")
    run.run(
        [
            "docker",
            "run",
            "-d",
            "--name",
            front.container,
            "--network",
            "host",
            *limits.CONTAINER,
            *[part for mount in mounts for part in ("-v", mount)],
            IMAGES[proxy],
        ]
    )
    try:
        if not run.wait(lambda: settled(front.url)):
            said = run.docker("logs", "--tail", "12", front.container, check=False)
            raise run.Failed(
                f"{proxy} did not answer the home of the site with the status of the site "
                f"on the port {port}: {(said.stderr or said.stdout).strip()[-600:]}"
            )
    except BaseException:
        stop(front)
        raise
    return front


def in_cluster(
    cluster_of: cluster.Cluster,
    *,
    port: int,
    directory: Path,
    book: str,
    service_port: int,
    catch: int = 0,
) -> Front:
    """ingress-nginx in the cluster: the controller of it, the Ingress of the recipe for the set
    of the stand — the book — the site of the stand behind an Ingress of its own, the rest of the
    site to the tarpit and — when the tarpit runs on the host and catch names its port — a
    Service of the tarpit whose endpoints stand on the host; the port of the controller forwarded
    to the loopback. The namespaces are applied and stay; what else was applied is deleted again
    when the stand goes, or now, when the proxy does not come up."""
    cluster_of.controller()
    conf = directory / INGRESS
    conf.mkdir(parents=True, exist_ok=True)
    if MARK not in book:
        raise run.Failed(f"the recipe of {INGRESS} carries no line of the mark {MARK}")
    gateway = cluster_of.gateway()
    written: dict[str, str] = {
        "site-namespace.yaml": NAMESPACE % {"namespace": SITE_NAMESPACE},
        "endpoints-namespace.yaml": NAMESPACE % {"namespace": cluster.NAMESPACE},
        "tarpit.yaml": book,
        "rest.yaml": REST_INGRESS,
        "site.yaml": SITE_INGRESS
        % {
            "namespace": SITE_NAMESPACE,
            "gateway": gateway,
            "service_port": service_port,
        },
    }
    if catch:
        written["endpoints.yaml"] = TARPIT_ENDPOINTS % {
            "gateway": gateway,
            "catch": catch,
        }
    for name, text in written.items():
        (conf / name).write_text(text, encoding="utf-8")
    front = Front(INGRESS, port, "", conf, bool(catch), cluster_of, None)
    try:
        for name in (*KEPT, *front.applied()):
            cluster_of.apply_waiting_admission(conf / name)
        front = Front(
            INGRESS,
            port,
            "",
            conf,
            bool(catch),
            cluster_of,
            cluster_of.forward(
                cluster.INGRESS, "service/ingress-nginx-controller", [(port, 80)]
            ),
        )
        if not run.wait(lambda: settled(front.url), run.CLUSTER):
            raise run.Failed(f"{INGRESS} did not come up on the port {port}")
    except BaseException:
        stop(front)
        raise
    return front


def stop(front: Front) -> None:
    """The proxy of a stand gone, with its container, or with its forward and the objects it
    applied in the cluster; the namespaces stay."""
    if front.proxy != INGRESS:
        run.run(["docker", "rm", "-f", front.container], check=False)
        run.until(lambda: front.port not in run.listeners())
        return
    if front.way is not None:
        front.way.stop()
    if front.cluster_of is not None and front.files is not None:
        for name in front.applied():
            front.cluster_of.kubectl_run(
                "delete",
                "-f",
                front.files / name,
                "--ignore-not-found",
                "--wait=false",
                check=False,
            )
