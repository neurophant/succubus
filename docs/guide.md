# The guide

Two ways to a protected site: an agent of yours sets the protection up from one instruction and
your answers, or you walk the same path by hand. Both end the same way — Succubus checks the
protection as it stands live, and what fails is changed until nothing fails.

```mermaid
flowchart LR
    I[Install] --> A[An agent sets it up]
    I --> H[By hand]
    A --> C{succubus check}
    H --> C
    C -->|a line fails| A
    C -->|a line fails| H
    C -->|nothing fails| D[The site is protected]
```

## With an agent

1. **Install** the binary — [docs/install.md](install.md). The agent runs the commands of the
   same binary on the same machine.
2. **Give the agent its instruction.** One command prints it:

   ```bash
   succubus prompt protect
   ```

   The instruction carries the questionnaires, the rules of generation and the way of the
   check. The agent needs nothing else. For an agent that takes a skill, the same text stands
   as [skills/succubus-operator/SKILL.md](../skills/succubus-operator/SKILL.md) — or by
   `succubus prompt protect --skill`. Or hand the agent the page it begins from —
   [docs/agent-start.md](agent-start.md): install, instruction and loop from one page.
3. **Answer the questionnaires.** The agent puts every question to you with its options: the
   service and what it looks like, where the trap stands and how it runs, where the labyrinths
   come from, what watches the run, the journal, the realism. What you leave unanswered is
   asked again. Nothing about your site is invented.
4. **Let the agent walk the loop** until the check passes:

   ```bash
   succubus validate --scenarios scenarios --config config.yaml   # the files load
   succubus serve --scenarios scenarios --config config.yaml      # the run stands
   succubus check --target http://127.0.0.1:8080 --scenarios scenarios --config config.yaml --json
   ```

   A line of the check that fails carries the fact and the fix. The agent changes what the
   line names, puts the change in place with `succubus reload`, and checks again. After a
   change to a double, the agent runs `succubus audit` on it —
   [docs/doubles.md](doubles.md).
5. **What you get:** a directory of scenarios with the labyrinths, `config.yaml`, the recipe of
   the proxy, the recipe of the monitoring, and the lines of the last check.

What the agent may never do stands in the instruction itself: it fetches nothing and invents
nothing about the site. It writes only the files you name.

## By hand, without an agent

1. **Install** the binary — [docs/install.md](install.md). Make a directory for the project of
   the operator: `config.yaml` and `scenarios/` in it.

2. **Write the labyrinths.** The format, every rule and every sort of document:
   [docs/scenario-schema.md](scenario-schema.md). Three ways to a file:

   ```bash
   # by hand — the file is one YAML document
   $EDITOR scenarios/orders-api.yaml
   # from a skeleton of the binary: the slots filled from a seed, the file written and checked
   succubus new --template rest-sqli --id orders-api --seed 42 --out scenarios/orders-api.yaml
   # with a model of yours: the instruction with the skeleton in it, for the model to fill
   succubus prompt new-labyrinth --template path-traversal > instruction.md
   succubus install labyrinth.yaml --scenarios scenarios   # checked with the set, then copied in
   ```

   A double of your service is made from a capture and checked by an audit —
   [docs/doubles.md](doubles.md). A weakness from the CVE List:
   [docs/cve.md](cve.md). A ring of labyrinths that walk on without end is closed by
   `succubus chain`: the bait of the deepest document of each names the entrance of the next,
   and the last names the first. The copies are written to the directory `--out` names, the
   files named stay as they are:

   ```bash
   succubus chain scenarios/api-sqli-maze.yaml scenarios/idor-api.yaml scenarios/spring-actuator.yaml --out ring
   # api-sqli-maze: the bait of s6_download names /api/orders, the entrance of idor-api
   # idor-api: the bait of o3_journal names /actuator/, the entrance of spring-actuator
   # spring-actuator: the bait of a2_env names /api/v2/internal/debug/config, the entrance of api-sqli-maze
   # the ring of 3 labyrinths is written to ring
   ```

   A labyrinth with no document to lead on from, or with no route that names a path, is left
   out of the ring and is named. The ring is checked as one set before anything is written.

3. **Write `config.yaml`.** Every key has its default and the file may be omitted. Every key and
   what it does: [docs/configuration.md](configuration.md). The whole file with its comments:
   [configs/config.example.yaml](../configs/config.example.yaml).

4. **Set the proxy.** The command prints every path of the set in the syntax of the proxy. The
   output stands in the recipe after the line of the marker, byte for byte:

   ```bash
   succubus routes --format nginx --scenarios scenarios
   ```

   The recipes — nginx, Caddy, Traefik, Apache httpd, ingress-nginx — stand in
   [deploy/](../deploy/), and the address of the client, the stream over WebSocket and the
   allowlist are explained in [docs/integration.md](integration.md). A double never stands on
   a path of the real site: it gets a server of its own in the configuration of the proxy, in
   a file of its own beside the recipe of the site, on a port or a subdomain, where everything
   goes to the tarpit, and `routes` prints none of its paths —
   [docs/doubles.md](doubles.md#where-a-double-stands).

5. **Stand the monitoring.** The stack out of the box, your own Prometheus, or the alarm
   without a collector: [docs/monitoring.md](monitoring.md).

6. **Check the files:**

   ```bash
   succubus validate --scenarios scenarios --config config.yaml
   ```

   Every error and every warning names its line in its file.

7. **Run the tarpit** — by hand, under systemd, by compose or in Kubernetes. Every way is in
   [docs/install.md](install.md#reload-under-every-way-of-running):

   ```bash
   succubus serve --scenarios scenarios --config config.yaml
   ```

8. **Check the protection live.** The command asks the site as an attacker does and walks
   every labyrinth to its last state:

   ```bash
   succubus check --target http://127.0.0.1:8080 --scenarios scenarios --config config.yaml
   ```

   The table stands `CHECK | RESULT | FACT | FIX`. A line that fails or warns names its cause
   and its mend: [docs/troubleshooting.md](troubleshooting.md). Behind a proxy, name its
   address with `--proxy-ip`. The longest pause passes with `--deep`. The pauses against the
   timeouts of the proxy: [docs/calibration.md](calibration.md). A double is left out of the
   walk. It is checked by a second run, on the address of its own and naming no set:

   ```bash
   succubus check --target http://127.0.0.1:8090 --touch /admin --config config.yaml
   ```

9. **After every change** — a labyrinth added, the configuration edited — the run takes it
   without a restart:

   ```bash
   succubus reload
   # {"reloaded":true,"scenarios":3}
   ```

   After a change to a double, run the audit on it first:
   `succubus audit --from capture.har scenarios/<double>.yaml`.

## Completion of the shell

The binary writes the completion of its commands for four shells. For one session:

```bash
source <(succubus completion bash)
source <(succubus completion zsh)
```

For every session, once — the way of each shell is named by its own help,
`succubus completion bash --help` and the rest:

```bash
succubus completion bash > /etc/bash_completion.d/succubus
succubus completion zsh > "${fpath[1]}/_succubus"
```
