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
